package organization

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Permissions are actions on resources, e.g.
//
//	organization.Permissions{"project": {"create", "delete"}}
//
// A role grants Permissions; HasPermission asks whether a person has all of
// the given ones in an organization.
type Permissions map[string][]string

// Resources and actions the plugin checks itself. Apps add resources of
// their own; their names must not start with these.
const (
	ResourceOrganization = "organization"
	ResourceMember       = "member"
	ResourceInvitation   = "invitation"
	ResourceTeam         = "team"

	ActionCreate = "create" // organization: create organizations inside it
	ActionUpdate = "update" // member: change roles; team: rename, add and remove members
	ActionDelete = "delete"
	ActionCancel = "cancel" // invitation
)

// The default roles.
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// DefaultRoles returns the roles used unless Options.Roles is set: owner
// may do everything; admin everything except deleting the organization;
// member sees the organization, its members and teams but changes nothing.
// The map is new on every call, so it can be extended.
func DefaultRoles() map[string]Permissions {
	return map[string]Permissions{
		RoleOwner: {
			ResourceOrganization: {ActionCreate, ActionUpdate, ActionDelete},
			ResourceMember:       {ActionCreate, ActionUpdate, ActionDelete},
			ResourceInvitation:   {ActionCreate, ActionCancel},
			ResourceTeam:         {ActionCreate, ActionUpdate, ActionDelete},
		},
		RoleAdmin: {
			ResourceOrganization: {ActionCreate, ActionUpdate},
			ResourceMember:       {ActionCreate, ActionUpdate, ActionDelete},
			ResourceInvitation:   {ActionCreate, ActionCancel},
			ResourceTeam:         {ActionCreate, ActionUpdate, ActionDelete},
		},
		RoleMember: {},
	}
}

var roleNameRe = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)

func validRoleName(s string) bool { return roleNameRe.MatchString(s) }

// grants is a set of "resource:action".
type grants map[string]bool

func (g grants) add(p Permissions) {
	for res, actions := range p {
		for _, act := range actions {
			g[res+":"+act] = true
		}
	}
}

func (g grants) has(p Permissions) bool {
	for res, actions := range p {
		for _, act := range actions {
			if !g[res+":"+act] {
				return false
			}
		}
	}
	return true
}

func (p *Plugin) grantsOf(roles []string) grants {
	g := grants{}
	for _, r := range roles {
		g.add(p.o.Roles[r])
	}
	return g
}

// RolesHave reports whether the roles together grant all of need.
func (p *Plugin) RolesHave(roles []string, need Permissions) bool {
	return p.grantsOf(roles).has(need)
}

// normalizeRoles checks role names, drops duplicates and sorts them. An
// empty list gives def, if set.
func (p *Plugin) normalizeRoles(roles []string, def string) ([]string, error) {
	var out []string
	for _, r := range roles {
		r = strings.ToLower(strings.TrimSpace(r))
		if _, ok := p.o.Roles[r]; !ok {
			return nil, sesam.InvalidInput("There is no role %q.", r)
		}
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		if def == "" {
			return nil, sesam.InvalidInput("Choose at least one role.")
		}
		out = []string{def}
	}
	slices.Sort(out)
	return out, nil
}

func joinRoles(r []string) string { return strings.Join(r, ",") }

func splitRoles(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

// chain returns the ids of an organization and its ancestors, nearest
// first. A missing organization gives ErrOrganizationNotFound.
func (p *Plugin) chain(ctx context.Context, s ablage.Store, orgID string) ([]orgRow, error) {
	var out []orgRow
	id := orgID
	for range p.o.MaxDepth + 1 {
		r, err := p.orgs.With(s).Get(ctx, id)
		if errors.Is(err, ablage.ErrNotFound) {
			return nil, ErrOrganizationNotFound
		}
		if err != nil {
			return nil, err
		}
		out = append(out, r)
		if r.ParentID == nil {
			return out, nil
		}
		id = *r.ParentID
	}
	return out, nil
}

// effectiveRoles returns the roles of a person in an organization: those
// of the direct membership and of memberships in organizations above it.
// None means no access.
func (p *Plugin) effectiveRoles(ctx context.Context, s ablage.Store, userID, orgID string) ([]string, error) {
	chain, err := p.chain(ctx, s, orgID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(chain))
	for i, o := range chain {
		ids[i] = o.ID
	}
	rows, err := p.members.With(s).Find(ctx, ablage.Query{Where: ablage.And(
		ablage.Eq("user_id", userID), ablage.In("organization_id", ids...))})
	if err != nil {
		return nil, err
	}
	var roles []string
	for _, m := range rows {
		for _, r := range splitRoles(m.Roles) {
			if !slices.Contains(roles, r) {
				roles = append(roles, r)
			}
		}
	}
	slices.Sort(roles)
	return roles, nil
}

// Roles returns the roles a person has in an organization, including
// those from organizations above it. Without access it returns
// ErrOrganizationNotFound.
func (p *Plugin) Roles(ctx context.Context, userID, orgID string) ([]string, error) {
	roles, err := p.effectiveRoles(ctx, p.a.Store(), userID, orgID)
	if err == nil && len(roles) == 0 {
		return nil, ErrOrganizationNotFound
	}
	return roles, err
}

// HasPermission reports whether a person's roles in an organization grant
// all of need. Without access to the organization it is false.
func (p *Plugin) HasPermission(ctx context.Context, userID, orgID string, need Permissions) (bool, error) {
	roles, err := p.Roles(ctx, userID, orgID)
	if errors.Is(err, ErrOrganizationNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return p.RolesHave(roles, need), nil
}

// access is what an actor may do in an organization; nil grants for the
// app itself.
type access struct {
	system bool
	g      grants
}

// can reports whether every permission of roles is granted, so the actor
// may give, take or change these roles.
func (ac access) can(p *Plugin, roles []string) bool {
	if ac.system {
		return true
	}
	for _, r := range roles {
		if !ac.g.has(p.o.Roles[r]) {
			return false
		}
	}
	return true
}

// authorize checks that the actor may do action on resource in the
// organization. An empty action only checks access. Non-members get
// ErrOrganizationNotFound, members without the permission ErrForbidden.
func (p *Plugin) authorize(ctx context.Context, s ablage.Store, actor Actor, orgID, resource, action string) (access, error) {
	if err := actor.valid(); err != nil {
		return access{}, err
	}
	if actor.system {
		if _, err := p.chain(ctx, s, orgID); err != nil {
			return access{}, err
		}
		return access{system: true}, nil
	}
	roles, err := p.effectiveRoles(ctx, s, actor.userID, orgID)
	if err != nil {
		return access{}, err
	}
	if len(roles) == 0 {
		return access{}, ErrOrganizationNotFound
	}
	g := p.grantsOf(roles)
	if action != "" && !g.has(Permissions{resource: {action}}) {
		return access{}, ErrForbidden
	}
	return access{g: g}, nil
}
