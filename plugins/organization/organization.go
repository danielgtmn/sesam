// Package organization groups people into organizations: members with
// roles, invitations by e-mail, teams, organizations inside organizations,
// and the organization a session currently works in.
//
//	org := organization.New(organization.Options{
//		InvitationURL: func(token string) string { return "https://app.example.com/invite?token=" + token },
//	})
//	auth, _ := sesam.New(sesam.Config{…, Plugins: []sesam.Plugin{pw, org}})
//
// Whoever creates an organization becomes a member with the creator role
// ("owner"). What members may do is decided by their roles: each role
// grants permissions, actions on resources such as "member": {"delete"}.
// The plugin checks the permissions of its own actions (see
// DefaultRoles); the app adds resources of its own to Options.Roles and
// asks HasPermission before its own actions.
//
// Organizations can have a parent. A member of an organization has the
// same roles in all organizations below it (tenants of tenants), without
// being listed as their member.
//
// Every method that changes something takes an Actor: As(userID) checks
// the permissions of that person, System is the app itself and checks
// nothing.
package organization

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Tables of the plugin.
const (
	TableOrganizations = "auth_organization_organizations"
	TableMembers       = "auth_organization_members"
	TableInvitations   = "auth_organization_invitations"
	TableTeams         = "auth_organization_teams"
	TableTeamMembers   = "auth_organization_team_members"
	TableActive        = "auth_organization_active"
)

// Errors of the plugin.
var (
	// ErrOrganizationNotFound is returned for organizations that do not
	// exist and for those the person is not a member of, so the two
	// cannot be told apart.
	ErrOrganizationNotFound = &sesam.Error{Status: http.StatusNotFound, Code: "organization_not_found",
		Message: "This organization does not exist or you are not a member."}
	ErrForbidden = &sesam.Error{Status: http.StatusForbidden, Code: "organization_forbidden",
		Message: "You are not allowed to do this in this organization."}
	ErrSlugTaken = &sesam.Error{Status: http.StatusConflict, Code: "slug_taken",
		Message: "This address is already used by another organization."}
	ErrHasChildren = &sesam.Error{Status: http.StatusConflict, Code: "organization_has_children",
		Message: "This organization still contains other organizations. Delete them first."}
	ErrLastOwner = &sesam.Error{Status: http.StatusConflict, Code: "last_owner",
		Message: "The organization would be left without an owner. Make someone else an owner first."}
	ErrAlreadyMember = &sesam.Error{Status: http.StatusConflict, Code: "already_member",
		Message: "This person is already a member of the organization."}
	ErrMemberLimit = &sesam.Error{Status: http.StatusConflict, Code: "member_limit",
		Message: "This organization cannot take more members."}
	ErrOrganizationLimit = &sesam.Error{Status: http.StatusConflict, Code: "organization_limit",
		Message: "You cannot join or create more organizations."}
	ErrMemberNotFound = &sesam.Error{Status: http.StatusNotFound, Code: "member_not_found",
		Message: "This person is not a member of the organization."}
	ErrTeamNotFound = &sesam.Error{Status: http.StatusNotFound, Code: "team_not_found",
		Message: "This team does not exist."}
	ErrNotTeamMember = &sesam.Error{Status: http.StatusForbidden, Code: "not_team_member",
		Message: "You are not a member of this team."}
	ErrNoActiveOrganization = &sesam.Error{Status: http.StatusBadRequest, Code: "no_active_organization",
		Message: "Choose an organization first."}
	ErrInvitationInvalid = &sesam.Error{Status: http.StatusBadRequest, Code: "invitation_invalid",
		Message: "This invitation is invalid, was already answered or has expired."}
	ErrInvitationOtherEmail = &sesam.Error{Status: http.StatusForbidden, Code: "invitation_other_email",
		Message: "This invitation is for another e-mail address. Sign in with that address to answer it."}
	ErrEmailNotVerified = &sesam.Error{Status: http.StatusForbidden, Code: "email_not_verified",
		Message: "Confirm your e-mail address first."}
)

// Options configure the plugin. All fields are optional.
type Options struct {
	// Roles are the roles members can have and what each may do. Default
	// DefaultRoles(). To add permissions for the app's own resources,
	// start from DefaultRoles() and extend it. Every role must grant the
	// plugin's actions it should be able to do; see the Resource… and
	// Action… constants.
	Roles map[string]Permissions
	// CreatorRole is given to whoever creates an organization. Every
	// organization keeps at least one member with it. Default "owner".
	CreatorRole string
	// DefaultRole is given to invited people when no role is named.
	// Default "member".
	DefaultRole string

	// MaxMembers is how many members an organization can have. Default
	// 100; negative means no limit.
	MaxMembers int
	// MaxOrganizations is how many organizations a person can be a direct
	// member of (created or joined). 0 means no limit.
	MaxOrganizations int
	// MaxDepth is how many levels organizations can be nested, the top
	// level included. Default 8.
	MaxDepth int

	// InvitationURL turns on invitation e-mails, together with
	// sesam.Config.SendEmail: it returns the link the e-mail contains,
	// where the invited person signs in and accepts with the token.
	// Without it, invitations are still created; people with a confirmed
	// e-mail address see and answer them through UserInvitations.
	InvitationURL func(token string) string
	// InvitationEmail writes the invitation e-mail (To is filled in).
	// Default DefaultInvitationEmail: English, plain text and HTML.
	InvitationEmail func(InvitationEmailData) sesam.Email
	// InvitationTTL is how long an invitation can be accepted. Default 7
	// days.
	InvitationTTL time.Duration

	Hooks Hooks
}

// Hooks let the app react to changes. Before-hooks can stop the action by
// returning an error, which is passed on as is: return a *sesam.Error to
// show the person a message.
type Hooks struct {
	// BeforeCreateOrganization may change the new organization or refuse
	// it, e.g. to let only some people create organizations. Owner is
	// filled in.
	BeforeCreateOrganization func(ctx context.Context, o *NewOrganization) error
	AfterCreateOrganization  func(ctx context.Context, o Organization)
	BeforeDeleteOrganization func(ctx context.Context, o Organization) error
	AfterDeleteOrganization  func(ctx context.Context, o Organization)
	// BeforeAddMember runs before someone becomes a member, also when an
	// invitation is accepted and when an organization is created.
	BeforeAddMember   func(ctx context.Context, m Member) error
	AfterAddMember    func(ctx context.Context, m Member)
	AfterUpdateMember func(ctx context.Context, m Member)
	AfterRemoveMember func(ctx context.Context, m Member)
	AfterCreateInvite func(ctx context.Context, inv Invitation)
	AfterAcceptInvite func(ctx context.Context, inv Invitation, m Member)
}

// Plugin is the organization plugin. Create it with New.
type Plugin struct {
	o           Options
	a           *sesam.Auth
	orgs        *ablage.Repository[orgRow]
	members     *ablage.Repository[memberRow]
	invitations *ablage.Repository[invitationRow]
	teams       *ablage.Repository[teamRow]
	teamMembers *ablage.Repository[teamMemberRow]
	active      *ablage.Repository[activeRow]
}

// orgRow is a row of auth_organization_organizations. Deleting an
// organization that has children fails (the reference restricts it).
type orgRow struct {
	ID        string
	Name      string
	Slug      string `db:",unique"`
	Logo      *string
	Metadata  map[string]any
	ParentID  *string `db:",ref=auth_organization_organizations,index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// memberRow is a direct membership. Roles holds the role names, sorted and
// separated by commas.
type memberRow struct {
	ID             string
	OrganizationID string `db:",ref=auth_organization_organizations,cascade,index"`
	UserID         string `db:",ref=auth_users,cascade,index"`
	Roles          string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// invitationRow is an invitation. TokenHash is the SHA-256 (hex) of the
// token in the e-mail link; the token itself is never stored.
type invitationRow struct {
	ID             string
	OrganizationID string `db:",ref=auth_organization_organizations,cascade,index"`
	Email          string `db:",index"`
	Roles          string
	TeamID         *string `db:",ref=auth_organization_teams,setnull"`
	InviterID      *string `db:",ref=auth_users,setnull"`
	Status         string
	TokenHash      string    `db:",unique"`
	ExpiresAt      time.Time `db:",index"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type teamRow struct {
	ID             string
	OrganizationID string `db:",ref=auth_organization_organizations,cascade,index"`
	Name           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type teamMemberRow struct {
	ID        string
	TeamID    string `db:",ref=auth_organization_teams,cascade,index"`
	UserID    string `db:",ref=auth_users,cascade,index"`
	CreatedAt time.Time
}

// activeRow is the organization (and team) a session works in. It goes
// with the session, the organization and the user.
type activeRow struct {
	ID             string
	SessionID      string  `db:",ref=auth_sessions,cascade,unique"`
	UserID         string  `db:",ref=auth_users,cascade,index"`
	OrganizationID string  `db:",ref=auth_organization_organizations,cascade,index"`
	TeamID         *string `db:",ref=auth_organization_teams,setnull"`
	UpdatedAt      time.Time
}

// New returns the plugin.
func New(o Options) *Plugin {
	if o.Roles == nil {
		o.Roles = DefaultRoles()
	}
	if o.CreatorRole == "" {
		o.CreatorRole = RoleOwner
	}
	if o.DefaultRole == "" {
		o.DefaultRole = RoleMember
	}
	if o.MaxMembers == 0 {
		o.MaxMembers = 100
	}
	if o.MaxDepth <= 0 {
		o.MaxDepth = 8
	}
	if o.InvitationTTL <= 0 {
		o.InvitationTTL = 7 * 24 * time.Hour
	}
	if o.InvitationEmail == nil {
		o.InvitationEmail = DefaultInvitationEmail
	}
	return &Plugin{o: o}
}

func (p *Plugin) ID() string { return "organization" }

func (p *Plugin) Init(a *sesam.Auth) (err error) {
	if _, ok := p.o.Roles[p.o.CreatorRole]; !ok {
		return errors.New("Options.CreatorRole must be one of Options.Roles")
	}
	if _, ok := p.o.Roles[p.o.DefaultRole]; !ok {
		return errors.New("Options.DefaultRole must be one of Options.Roles")
	}
	for name := range p.o.Roles {
		if !validRoleName(name) {
			return errors.New("role names may contain only letters a-z, digits, '_' and '-': " + name)
		}
	}
	if p.o.InvitationURL != nil && !a.CanSendEmail() {
		return errors.New("InvitationURL needs sesam.Config.SendEmail to deliver the e-mail")
	}
	p.a = a
	s := a.Store()
	if p.orgs, err = ablage.NewRepository[orgRow](s, TableOrganizations); err != nil {
		return err
	}
	if p.members, err = ablage.NewRepository[memberRow](s, TableMembers,
		ablage.WithUniqueIndex("organization_id", "user_id")); err != nil {
		return err
	}
	if p.teams, err = ablage.NewRepository[teamRow](s, TableTeams); err != nil {
		return err
	}
	if p.invitations, err = ablage.NewRepository[invitationRow](s, TableInvitations); err != nil {
		return err
	}
	if p.teamMembers, err = ablage.NewRepository[teamMemberRow](s, TableTeamMembers,
		ablage.WithUniqueIndex("team_id", "user_id")); err != nil {
		return err
	}
	if p.active, err = ablage.NewRepository[activeRow](s, TableActive); err != nil {
		return err
	}
	return nil
}

// DeleteExpired removes invitations whose time is over, answered or not.
func (p *Plugin) DeleteExpired(ctx context.Context) error {
	_, err := p.invitations.DeleteWhere(ctx, ablage.Lt("expires_at", ablage.NormalizeTime(p.a.Now())))
	return err
}

// Actor is who does something: a person, whose permissions are checked, or
// the app itself.
type Actor struct {
	userID string
	system bool
}

// As returns the actor for a signed-in person.
func As(userID string) Actor { return Actor{userID: userID} }

// System is the app acting itself, e.g. from a script or an admin page that
// checked who asks. No permissions are checked.
var System = Actor{system: true}

func (a Actor) valid() error {
	if !a.system && a.userID == "" {
		return sesam.ErrUnauthenticated
	}
	return nil
}

func (p *Plugin) now() time.Time { return ablage.NormalizeTime(p.a.Now()) }
