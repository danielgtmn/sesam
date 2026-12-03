package organization

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Member is a person's direct membership in an organization.
type Member struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	UserID         string    `json:"user_id"`
	Roles          []string  `json:"roles"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	// User is filled in by Members.
	User *sesam.User `json:"user,omitempty"`
}

func (r memberRow) member() Member {
	return Member{ID: r.ID, OrganizationID: r.OrganizationID, UserID: r.UserID, Roles: splitRoles(r.Roles),
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

// beforeAddMember runs the hook; callers run it before their transaction,
// so the hook may use the store.
func (p *Plugin) beforeAddMember(ctx context.Context, orgID, userID string, roles []string) error {
	if h := p.o.Hooks.BeforeAddMember; h != nil {
		return h(ctx, Member{OrganizationID: orgID, UserID: userID, Roles: roles})
	}
	return nil
}

func (p *Plugin) afterAddMember(ctx context.Context, m Member) {
	if h := p.o.Hooks.AfterAddMember; h != nil {
		h(ctx, m)
	}
}

// lock serializes changes to the members of an organization: the update
// holds the row until the transaction ends (Postgres), and SQLite runs one
// writing transaction at a time anyway.
func (p *Plugin) lock(ctx context.Context, tx ablage.Store, orgID string) error {
	err := p.orgs.With(tx).Patch(ctx, orgID, ablage.Row{"updated_at": p.now()})
	if errors.Is(err, ablage.ErrNotFound) {
		return ErrOrganizationNotFound
	}
	return err
}

func (p *Plugin) checkOrganizationLimit(ctx context.Context, tx ablage.Store, userID string) error {
	if p.o.MaxOrganizations <= 0 {
		return nil
	}
	n, err := p.members.With(tx).Count(ctx, ablage.Eq("user_id", userID))
	if err == nil && n >= int64(p.o.MaxOrganizations) {
		return ErrOrganizationLimit
	}
	return err
}

func (p *Plugin) checkMemberLimit(ctx context.Context, tx ablage.Store, orgID string) error {
	if p.o.MaxMembers < 0 {
		return nil
	}
	n, err := p.members.With(tx).Count(ctx, ablage.Eq("organization_id", orgID))
	if err == nil && n >= int64(p.o.MaxMembers) {
		return ErrMemberLimit
	}
	return err
}

// insertMember adds a membership inside a locked transaction.
func (p *Plugin) insertMember(ctx context.Context, tx ablage.Store, orgID, userID string, roles []string) (memberRow, error) {
	n, err := p.members.With(tx).Count(ctx, ablage.And(ablage.Eq("organization_id", orgID), ablage.Eq("user_id", userID)))
	if err != nil {
		return memberRow{}, err
	}
	if n > 0 {
		return memberRow{}, ErrAlreadyMember
	}
	if err := p.checkMemberLimit(ctx, tx, orgID); err != nil {
		return memberRow{}, err
	}
	if err := p.checkOrganizationLimit(ctx, tx, userID); err != nil {
		return memberRow{}, err
	}
	now := p.now()
	m := memberRow{OrganizationID: orgID, UserID: userID, Roles: joinRoles(roles), CreatedAt: now, UpdatedAt: now}
	err = p.members.With(tx).Create(ctx, &m)
	if errors.Is(err, ablage.ErrDuplicate) {
		return memberRow{}, ErrAlreadyMember
	}
	return m, err
}

// AddMember makes a person a member directly, without an invitation; the
// actor needs member:create and every permission of the roles given. No
// roles means Options.DefaultRole.
func (p *Plugin) AddMember(ctx context.Context, actor Actor, orgID, userID string, roles []string) (Member, error) {
	roles, err := p.normalizeRoles(roles, p.o.DefaultRole)
	if err != nil {
		return Member{}, err
	}
	if _, err := p.a.User(ctx, userID); err != nil {
		return Member{}, err
	}
	if err := p.beforeAddMember(ctx, orgID, userID, roles); err != nil {
		return Member{}, err
	}
	var m memberRow
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		ac, err := p.authorize(ctx, tx, actor, orgID, ResourceMember, ActionCreate)
		if err != nil {
			return err
		}
		if !ac.can(p, roles) {
			return ErrForbidden
		}
		if err := p.lock(ctx, tx, orgID); err != nil {
			return err
		}
		m, err = p.insertMember(ctx, tx, orgID, userID, roles)
		return err
	})
	if err != nil {
		return Member{}, err
	}
	mem := m.member()
	p.afterAddMember(ctx, mem)
	return mem, nil
}

func (p *Plugin) memberRow(ctx context.Context, tx ablage.Store, orgID, userID string) (memberRow, error) {
	m, err := p.members.With(tx).First(ctx, ablage.Query{Where: ablage.And(
		ablage.Eq("organization_id", orgID), ablage.Eq("user_id", userID))})
	if errors.Is(err, ablage.ErrNotFound) {
		return m, ErrMemberNotFound
	}
	return m, err
}

// checkCreatorLeft fails with ErrLastOwner unless a member other than
// except keeps Options.CreatorRole.
func (p *Plugin) checkCreatorLeft(ctx context.Context, tx ablage.Store, orgID, except string) error {
	rows, err := p.members.With(tx).Find(ctx, ablage.Query{Where: ablage.And(
		ablage.Eq("organization_id", orgID), ablage.Ne("id", except))})
	if err != nil {
		return err
	}
	for _, m := range rows {
		if slices.Contains(splitRoles(m.Roles), p.o.CreatorRole) {
			return nil
		}
	}
	return ErrLastOwner
}

// UpdateMemberRoles replaces a member's roles; the actor needs
// member:update and every permission of both the old and the new roles.
func (p *Plugin) UpdateMemberRoles(ctx context.Context, actor Actor, orgID, userID string, roles []string) (Member, error) {
	roles, err := p.normalizeRoles(roles, "")
	if err != nil {
		return Member{}, err
	}
	var m memberRow
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		ac, err := p.authorize(ctx, tx, actor, orgID, ResourceMember, ActionUpdate)
		if err != nil {
			return err
		}
		if err := p.lock(ctx, tx, orgID); err != nil {
			return err
		}
		if m, err = p.memberRow(ctx, tx, orgID, userID); err != nil {
			return err
		}
		old := splitRoles(m.Roles)
		if !ac.can(p, old) || !ac.can(p, roles) {
			return ErrForbidden
		}
		if slices.Contains(old, p.o.CreatorRole) && !slices.Contains(roles, p.o.CreatorRole) {
			if err := p.checkCreatorLeft(ctx, tx, orgID, m.ID); err != nil {
				return err
			}
		}
		m.Roles, m.UpdatedAt = joinRoles(roles), p.now()
		return p.members.With(tx).Patch(ctx, m.ID, ablage.Row{"roles": m.Roles, "updated_at": m.UpdatedAt})
	})
	if err != nil {
		return Member{}, err
	}
	mem := m.member()
	if h := p.o.Hooks.AfterUpdateMember; h != nil {
		h(ctx, mem)
	}
	return mem, nil
}

// RemoveMember ends a membership; the actor needs member:delete and every
// permission of the member's roles. People leave with Leave.
func (p *Plugin) RemoveMember(ctx context.Context, actor Actor, orgID, userID string) error {
	return p.removeMember(ctx, orgID, userID, func(tx ablage.Store) (access, error) {
		return p.authorize(ctx, tx, actor, orgID, ResourceMember, ActionDelete)
	})
}

// Leave ends the person's own membership. The last member with
// Options.CreatorRole cannot leave.
func (p *Plugin) Leave(ctx context.Context, userID, orgID string) error {
	err := p.removeMember(ctx, orgID, userID, func(ablage.Store) (access, error) { return access{system: true}, nil })
	if errors.Is(err, ErrMemberNotFound) {
		return ErrOrganizationNotFound
	}
	return err
}

// removeMember deletes a membership and the person's places in the
// organization's teams; auth decides whose roles the caller may touch.
func (p *Plugin) removeMember(ctx context.Context, orgID, userID string, auth func(ablage.Store) (access, error)) error {
	var m memberRow
	err := p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		ac, err := auth(tx)
		if err != nil {
			return err
		}
		if err := p.lock(ctx, tx, orgID); err != nil {
			return err
		}
		if m, err = p.memberRow(ctx, tx, orgID, userID); err != nil {
			return err
		}
		if !ac.can(p, splitRoles(m.Roles)) {
			return ErrForbidden
		}
		if slices.Contains(splitRoles(m.Roles), p.o.CreatorRole) {
			if err := p.checkCreatorLeft(ctx, tx, orgID, m.ID); err != nil {
				return err
			}
		}
		if err := p.members.With(tx).Delete(ctx, m.ID); err != nil {
			return err
		}
		teams, err := p.teams.With(tx).Find(ctx, ablage.Query{Where: ablage.Eq("organization_id", orgID)})
		if err != nil || len(teams) == 0 {
			return err
		}
		ids := make([]string, len(teams))
		for i, t := range teams {
			ids[i] = t.ID
		}
		_, err = p.teamMembers.With(tx).DeleteWhere(ctx, ablage.And(ablage.Eq("user_id", userID), ablage.In("team_id", ids...)))
		return err
	})
	if err != nil {
		return err
	}
	if h := p.o.Hooks.AfterRemoveMember; h != nil {
		h(ctx, m.member())
	}
	return nil
}

// Member returns a person's direct membership; the actor needs access to
// the organization.
func (p *Plugin) Member(ctx context.Context, actor Actor, orgID, userID string) (Member, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, "", ""); err != nil {
		return Member{}, err
	}
	m, err := p.memberRow(ctx, p.a.Store(), orgID, userID)
	if err != nil {
		return Member{}, err
	}
	return m.member(), nil
}

// Members lists the direct members of an organization with their users, in
// the order they joined; the actor needs access to the organization.
func (p *Plugin) Members(ctx context.Context, actor Actor, orgID string, o sesam.ListOptions) ([]Member, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, "", ""); err != nil {
		return nil, err
	}
	if o.Limit <= 0 {
		o.Limit = 100
	}
	rows, err := p.members.Find(ctx, ablage.Query{Where: ablage.Eq("organization_id", orgID),
		OrderBy: []ablage.Order{ablage.Asc("created_at")}, Limit: o.Limit, Offset: o.Offset})
	if err != nil {
		return nil, err
	}
	out := make([]Member, 0, len(rows))
	for _, r := range rows {
		m := r.member()
		u, err := p.a.User(ctx, r.UserID)
		if errors.Is(err, sesam.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		m.User = &u
		out = append(out, m)
	}
	return out, nil
}
