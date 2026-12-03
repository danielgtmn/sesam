package organization

import (
	"context"
	"errors"
	"time"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Invitation states.
const (
	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusRejected = "rejected"
	StatusCanceled = "canceled"
)

// Invitation asks someone, by e-mail address, to join an organization.
type Invitation struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Email          string    `json:"email"`
	Roles          []string  `json:"roles"`
	TeamID         string    `json:"team_id,omitempty"`
	InviterID      string    `json:"inviter_id,omitempty"`
	Status         string    `json:"status"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

func (r invitationRow) invitation() Invitation {
	inv := Invitation{ID: r.ID, OrganizationID: r.OrganizationID, Email: r.Email, Roles: splitRoles(r.Roles),
		Status: r.Status, ExpiresAt: r.ExpiresAt, CreatedAt: r.CreatedAt}
	if r.TeamID != nil {
		inv.TeamID = *r.TeamID
	}
	if r.InviterID != nil {
		inv.InviterID = *r.InviterID
	}
	return inv
}

// NewInvitation is the input for Invite.
type NewInvitation struct {
	Email string
	// Roles the person gets; none means Options.DefaultRole.
	Roles []string
	// TeamID, if set, also adds the person to this team of the
	// organization.
	TeamID string
}

// Invite invites someone by e-mail address; the actor needs
// invitation:create and every permission of the roles. An earlier pending
// invitation of the same address to the organization is replaced. If
// Options.InvitationURL is set, the e-mail is sent. The token is returned
// for apps that deliver it themselves; it is shown only here.
func (p *Plugin) Invite(ctx context.Context, actor Actor, orgID string, n NewInvitation) (Invitation, string, error) {
	fail := func(err error) (Invitation, string, error) { return Invitation{}, "", err }
	email, err := sesam.NormalizeEmail(n.Email)
	if err != nil {
		return fail(err)
	}
	roles, err := p.normalizeRoles(n.Roles, p.o.DefaultRole)
	if err != nil {
		return fail(err)
	}
	token := sesam.NewToken()
	now := p.now()
	row := invitationRow{OrganizationID: orgID, Email: email, Roles: joinRoles(roles), Status: StatusPending,
		TokenHash: sesam.HashToken(token), ExpiresAt: now.Add(p.o.InvitationTTL), CreatedAt: now, UpdatedAt: now}
	if !actor.system {
		row.InviterID = &actor.userID
	}
	var existing string // id of a user with the address, if any
	if u, err := p.a.UserByEmail(ctx, email); err == nil {
		existing = u.ID
	} else if !errors.Is(err, sesam.ErrNotFound) {
		return fail(err)
	}
	var org orgRow
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		ac, err := p.authorize(ctx, tx, actor, orgID, ResourceInvitation, ActionCreate)
		if err != nil {
			return err
		}
		if !ac.can(p, roles) {
			return ErrForbidden
		}
		if n.TeamID != "" {
			t, err := p.teams.With(tx).Get(ctx, n.TeamID)
			if errors.Is(err, ablage.ErrNotFound) || (err == nil && t.OrganizationID != orgID) {
				return ErrTeamNotFound
			}
			if err != nil {
				return err
			}
			row.TeamID = &n.TeamID
		}
		if err := p.lock(ctx, tx, orgID); err != nil {
			return err
		}
		if existing != "" {
			if _, err := p.memberRow(ctx, tx, orgID, existing); err == nil {
				return ErrAlreadyMember
			} else if !errors.Is(err, ErrMemberNotFound) {
				return err
			}
		}
		if err := p.checkMemberLimit(ctx, tx, orgID); err != nil {
			return err
		}
		if _, err := tx.Update(ctx, TableInvitations, ablage.Row{"status": StatusCanceled, "updated_at": now},
			ablage.And(ablage.Eq("organization_id", orgID), ablage.Eq("email", email), ablage.Eq("status", StatusPending))); err != nil {
			return err
		}
		if err := p.invitations.With(tx).Create(ctx, &row); err != nil {
			return err
		}
		org, err = p.orgs.With(tx).Get(ctx, orgID)
		return err
	})
	if err != nil {
		return fail(err)
	}
	inv := row.invitation()
	if p.o.InvitationURL != nil {
		var inviter *sesam.User
		if row.InviterID != nil {
			if u, err := p.a.User(ctx, *row.InviterID); err == nil {
				inviter = &u
			}
		}
		e := p.o.InvitationEmail(InvitationEmailData{Organization: org.org(), Inviter: inviter, Roles: roles,
			Link: p.o.InvitationURL(token), ValidFor: p.o.InvitationTTL})
		e.To = email
		if err := p.a.SendEmail(ctx, e); err != nil {
			return fail(err)
		}
	}
	if h := p.o.Hooks.AfterCreateInvite; h != nil {
		h(ctx, inv)
	}
	return inv, token, nil
}

// Invitations lists the pending invitations of an organization, newest
// first; the actor needs invitation:create.
func (p *Plugin) Invitations(ctx context.Context, actor Actor, orgID string) ([]Invitation, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, ResourceInvitation, ActionCreate); err != nil {
		return nil, err
	}
	return p.findInvitations(ctx, ablage.Eq("organization_id", orgID))
}

func (p *Plugin) findInvitations(ctx context.Context, where ablage.Cond) ([]Invitation, error) {
	rows, err := p.invitations.Find(ctx, ablage.Query{
		Where:   ablage.And(where, ablage.Eq("status", StatusPending), ablage.Gt("expires_at", p.now())),
		OrderBy: []ablage.Order{ablage.Desc("created_at")}})
	out := make([]Invitation, len(rows))
	for i, r := range rows {
		out[i] = r.invitation()
	}
	return out, err
}

// CancelInvitation withdraws a pending invitation; the actor needs
// invitation:cancel.
func (p *Plugin) CancelInvitation(ctx context.Context, actor Actor, invitationID string) error {
	return p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		r, err := p.invitations.With(tx).Get(ctx, invitationID)
		if errors.Is(err, ablage.ErrNotFound) {
			return ErrInvitationInvalid
		}
		if err != nil {
			return err
		}
		if _, err := p.authorize(ctx, tx, actor, r.OrganizationID, ResourceInvitation, ActionCancel); err != nil {
			return err
		}
		if r.Status != StatusPending {
			return ErrInvitationInvalid
		}
		return p.invitations.With(tx).Patch(ctx, r.ID, ablage.Row{"status": StatusCanceled, "updated_at": p.now()})
	})
}

// UserInvitations lists the pending invitations to a person's e-mail
// address. Only a confirmed address shows them; otherwise the list is
// empty.
func (p *Plugin) UserInvitations(ctx context.Context, u sesam.User) ([]Invitation, error) {
	if u.Email == "" || !u.EmailVerified {
		return []Invitation{}, nil
	}
	return p.findInvitations(ctx, ablage.Eq("email", u.Email))
}

// InvitationRef names an invitation to answer: by Token from the e-mail
// link, or by ID from UserInvitations, which needs a confirmed e-mail
// address.
type InvitationRef struct {
	Token string
	ID    string
}

// pending finds a pending invitation that u may answer.
func (p *Plugin) pending(ctx context.Context, tx ablage.Store, u sesam.User, ref InvitationRef) (invitationRow, error) {
	var r invitationRow
	var err error
	switch {
	case ref.Token != "":
		r, err = p.invitations.With(tx).First(ctx, ablage.Query{Where: ablage.Eq("token_hash", sesam.HashToken(ref.Token))})
	case ref.ID != "":
		if !u.EmailVerified {
			return r, ErrEmailNotVerified
		}
		r, err = p.invitations.With(tx).Get(ctx, ref.ID)
	default:
		return r, ErrInvitationInvalid
	}
	if errors.Is(err, ablage.ErrNotFound) {
		return r, ErrInvitationInvalid
	}
	if err != nil {
		return r, err
	}
	if r.Status != StatusPending || !p.now().Before(r.ExpiresAt) {
		return r, ErrInvitationInvalid
	}
	if r.Email != u.Email {
		if ref.ID != "" {
			return r, ErrInvitationInvalid
		}
		return r, ErrInvitationOtherEmail
	}
	return r, nil
}

// InvitationByToken returns a pending invitation and its organization, so
// the page of the link can show what the person is invited to.
func (p *Plugin) InvitationByToken(ctx context.Context, token string) (Invitation, Organization, error) {
	if token == "" {
		return Invitation{}, Organization{}, ErrInvitationInvalid
	}
	r, err := p.invitations.First(ctx, ablage.Query{Where: ablage.Eq("token_hash", sesam.HashToken(token))})
	if errors.Is(err, ablage.ErrNotFound) || (err == nil && (r.Status != StatusPending || !p.now().Before(r.ExpiresAt))) {
		return Invitation{}, Organization{}, ErrInvitationInvalid
	}
	if err != nil {
		return Invitation{}, Organization{}, err
	}
	o, err := p.orgs.Get(ctx, r.OrganizationID)
	if err != nil {
		return Invitation{}, Organization{}, err
	}
	return r.invitation(), o.org(), nil
}

// AcceptInvitation makes u a member with the invited roles (and team).
// The invitation must be to u's e-mail address.
func (p *Plugin) AcceptInvitation(ctx context.Context, u sesam.User, ref InvitationRef) (Member, error) {
	inv, err := p.pending(ctx, p.a.Store(), u, ref)
	if err != nil {
		return Member{}, err
	}
	if err := p.beforeAddMember(ctx, inv.OrganizationID, u.ID, splitRoles(inv.Roles)); err != nil {
		return Member{}, err
	}
	var m memberRow
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		var err error
		if inv, err = p.pending(ctx, tx, u, ref); err != nil {
			return err
		}
		if err := p.lock(ctx, tx, inv.OrganizationID); err != nil {
			return err
		}
		if m, err = p.insertMember(ctx, tx, inv.OrganizationID, u.ID, splitRoles(inv.Roles)); err != nil {
			return err
		}
		if inv.TeamID != nil {
			tm := teamMemberRow{TeamID: *inv.TeamID, UserID: u.ID, CreatedAt: p.now()}
			if err := p.teamMembers.With(tx).Create(ctx, &tm); err != nil {
				return err
			}
		}
		// Only the request that changes the status accepts.
		n, err := tx.Update(ctx, TableInvitations, ablage.Row{"status": StatusAccepted, "updated_at": p.now()},
			ablage.And(ablage.Eq("id", inv.ID), ablage.Eq("status", StatusPending)))
		if err == nil && n != 1 {
			return ErrInvitationInvalid
		}
		return err
	})
	if err != nil {
		return Member{}, err
	}
	mem := m.member()
	p.afterAddMember(ctx, mem)
	if h := p.o.Hooks.AfterAcceptInvite; h != nil {
		i := inv.invitation()
		i.Status = StatusAccepted
		h(ctx, i, mem)
	}
	return mem, nil
}

// RejectInvitation declines an invitation to u's e-mail address.
func (p *Plugin) RejectInvitation(ctx context.Context, u sesam.User, ref InvitationRef) error {
	return p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		inv, err := p.pending(ctx, tx, u, ref)
		if err != nil {
			return err
		}
		return p.invitations.With(tx).Patch(ctx, inv.ID, ablage.Row{"status": StatusRejected, "updated_at": p.now()})
	})
}
