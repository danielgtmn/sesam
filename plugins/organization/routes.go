package organization

import (
	"net/http"
	"strconv"

	"github.com/ownlabs-dev/sesam/v2"
)

// Routes registers the endpoints under Config.BasePath. All need a signed-in
// person. Where organization_id is left out, the session's active
// organization is used.
//
//	GET  /organization/list                                     -> {organizations}
//	POST /organization/create        {name, slug, logo?, metadata?, parent_id?} -> {organization, member}
//	GET  /organization?organization_id=|slug=                   -> {organization, roles}
//	GET  /organization/check-slug?slug=                         -> {available}
//	POST /organization/update        {organization_id?, name?, slug?, logo?, metadata?} -> {organization}
//	POST /organization/delete        {organization_id?}                     204
//	GET  /organization/children?organization_id=                -> {organizations}
//	GET  /organization/active                                   -> {organization, team, roles}
//	POST /organization/set-active    {organization_id, team_id?} -> {organization, team, roles}
//	POST /organization/has-permission {organization_id?, permissions} -> {allowed}
//	GET  /organization/members?organization_id=&limit=&offset=  -> {members}
//	POST /organization/members/add    {organization_id?, user_id, roles?}   -> {member}
//	POST /organization/members/update {organization_id?, user_id, roles}    -> {member}
//	POST /organization/members/remove {organization_id?, user_id}           204
//	POST /organization/leave          {organization_id?}                    204
//	POST /organization/invite         {organization_id?, email, roles?, team_id?} -> {invitation}
//	GET  /organization/invitations?organization_id=             -> {invitations}
//	POST /organization/invitations/cancel {invitation_id}                   204
//	GET  /organization/invitation?token=                        -> {invitation, organization}
//	GET  /organization/my-invitations                           -> {invitations}
//	POST /organization/invitations/accept {token | invitation_id} -> {member}
//	POST /organization/invitations/reject {token | invitation_id}           204
//	GET  /organization/teams?organization_id=                   -> {teams}
//	POST /organization/teams/create   {organization_id?, name}  -> {team}
//	POST /organization/teams/update   {team_id, name}           -> {team}
//	POST /organization/teams/delete   {team_id}                             204
//	GET  /organization/teams/members?team_id=                   -> {members}
//	POST /organization/teams/members/add    {team_id, user_id}  -> {member}
//	POST /organization/teams/members/remove {team_id, user_id}              204
func (p *Plugin) Routes(r *sesam.Router) {
	r.Handle("GET", "/organization/list", p.handleList)
	r.Handle("POST", "/organization/create", p.handleCreate)
	r.Handle("GET", "/organization", p.handleGet)
	r.Handle("GET", "/organization/check-slug", p.handleCheckSlug)
	r.Handle("POST", "/organization/update", p.handleUpdate)
	r.Handle("POST", "/organization/delete", p.handleDelete)
	r.Handle("GET", "/organization/children", p.handleChildren)
	r.Handle("GET", "/organization/active", p.handleActive)
	r.Handle("POST", "/organization/set-active", p.handleSetActive)
	r.Handle("POST", "/organization/has-permission", p.handleHasPermission)
	r.Handle("GET", "/organization/members", p.handleMembers)
	r.Handle("POST", "/organization/members/add", p.handleAddMember)
	r.Handle("POST", "/organization/members/update", p.handleUpdateMember)
	r.Handle("POST", "/organization/members/remove", p.handleRemoveMember)
	r.Handle("POST", "/organization/leave", p.handleLeave)
	r.Handle("POST", "/organization/invite", p.handleInvite)
	r.Handle("GET", "/organization/invitations", p.handleInvitations)
	r.Handle("POST", "/organization/invitations/cancel", p.handleCancelInvitation)
	r.Handle("GET", "/organization/invitation", p.handleInvitation)
	r.Handle("GET", "/organization/my-invitations", p.handleMyInvitations)
	r.Handle("POST", "/organization/invitations/accept", p.handleAccept)
	r.Handle("POST", "/organization/invitations/reject", p.handleReject)
	r.Handle("GET", "/organization/teams", p.handleTeams)
	r.Handle("POST", "/organization/teams/create", p.handleCreateTeam)
	r.Handle("POST", "/organization/teams/update", p.handleUpdateTeam)
	r.Handle("POST", "/organization/teams/delete", p.handleDeleteTeam)
	r.Handle("GET", "/organization/teams/members", p.handleTeamMembers)
	r.Handle("POST", "/organization/teams/members/add", p.handleAddTeamMember)
	r.Handle("POST", "/organization/teams/members/remove", p.handleRemoveTeamMember)
}

// req is a signed-in request.
type req struct {
	s sesam.Session
	u sesam.User
}

func (q req) actor() Actor { return As(q.u.ID) }

func (p *Plugin) session(r *http.Request) (req, error) {
	s, u, err := p.a.SessionFromRequest(r)
	return req{s, u}, err
}

// orgID returns id, or the session's active organization.
func (p *Plugin) orgID(r *http.Request, q req, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	act, err := p.Active(r.Context(), q.s)
	if err != nil {
		return "", err
	}
	if act.Organization == nil {
		return "", ErrNoActiveOrganization
	}
	return act.Organization.ID, nil
}

// read reads the session and the JSON body.
func (p *Plugin) read(r *http.Request, body any) (req, error) {
	q, err := p.session(r)
	if err != nil {
		return q, err
	}
	return q, sesam.ReadJSON(r, body)
}

type orgInput struct {
	OrganizationID string `json:"organization_id"`
}

func ok(w http.ResponseWriter, v any) error {
	sesam.WriteJSON(w, http.StatusOK, v)
	return nil
}

func noContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (p *Plugin) handleList(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	list, err := p.Organizations(r.Context(), q.u.ID)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"organizations": list})
}

func (p *Plugin) handleCreate(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name     string         `json:"name"`
		Slug     string         `json:"slug"`
		Logo     string         `json:"logo"`
		Metadata map[string]any `json:"metadata"`
		ParentID string         `json:"parent_id"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	o, m, err := p.CreateOrganization(r.Context(), q.actor(), NewOrganization{
		Name: in.Name, Slug: in.Slug, Logo: in.Logo, Metadata: in.Metadata, ParentID: in.ParentID})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"organization": o, "member": m})
}

func (p *Plugin) handleGet(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	var o Organization
	if slug := r.URL.Query().Get("slug"); slug != "" {
		o, err = p.OrganizationBySlug(r.Context(), q.actor(), slug)
	} else {
		var id string
		if id, err = p.orgID(r, q, r.URL.Query().Get("organization_id")); err != nil {
			return err
		}
		o, err = p.Organization(r.Context(), q.actor(), id)
	}
	if err != nil {
		return err
	}
	roles, err := p.Roles(r.Context(), q.u.ID, o.ID)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"organization": o, "roles": roles})
}

func (p *Plugin) handleCheckSlug(w http.ResponseWriter, r *http.Request) error {
	if _, err := p.session(r); err != nil {
		return err
	}
	free, err := p.SlugAvailable(r.Context(), r.URL.Query().Get("slug"))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"available": free})
}

func (p *Plugin) handleUpdate(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		orgInput
		Name     *string         `json:"name"`
		Slug     *string         `json:"slug"`
		Logo     *string         `json:"logo"`
		Metadata *map[string]any `json:"metadata"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	o, err := p.UpdateOrganization(r.Context(), q.actor(), id, OrganizationUpdate{
		Name: in.Name, Slug: in.Slug, Logo: in.Logo, Metadata: in.Metadata})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"organization": o})
}

func (p *Plugin) handleDelete(w http.ResponseWriter, r *http.Request) error {
	var in orgInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	if err := p.DeleteOrganization(r.Context(), q.actor(), id); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleChildren(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, r.URL.Query().Get("organization_id"))
	if err != nil {
		return err
	}
	list, err := p.Children(r.Context(), q.actor(), id)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"organizations": list})
}

func (p *Plugin) handleActive(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	act, err := p.Active(r.Context(), q.s)
	if err != nil {
		return err
	}
	return ok(w, act)
}

func (p *Plugin) handleSetActive(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		orgInput
		TeamID string `json:"team_id"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	act, err := p.SetActive(r.Context(), q.s, in.OrganizationID, in.TeamID)
	if err != nil {
		return err
	}
	return ok(w, act)
}

func (p *Plugin) handleHasPermission(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		orgInput
		Permissions Permissions `json:"permissions"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	if len(in.Permissions) == 0 {
		return sesam.InvalidInput("Name the permissions to check.")
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	allowed, err := p.HasPermission(r.Context(), q.u.ID, id, in.Permissions)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"allowed": allowed})
}

func (p *Plugin) handleMembers(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, r.URL.Query().Get("organization_id"))
	if err != nil {
		return err
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	list, err := p.Members(r.Context(), q.actor(), id, sesam.ListOptions{Limit: min(max(limit, 0), 500), Offset: max(offset, 0)})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"members": list})
}

type memberInput struct {
	orgInput
	UserID string   `json:"user_id"`
	Roles  []string `json:"roles"`
}

func (p *Plugin) handleAddMember(w http.ResponseWriter, r *http.Request) error {
	var in memberInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	m, err := p.AddMember(r.Context(), q.actor(), id, in.UserID, in.Roles)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"member": m})
}

func (p *Plugin) handleUpdateMember(w http.ResponseWriter, r *http.Request) error {
	var in memberInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	m, err := p.UpdateMemberRoles(r.Context(), q.actor(), id, in.UserID, in.Roles)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"member": m})
}

func (p *Plugin) handleRemoveMember(w http.ResponseWriter, r *http.Request) error {
	var in memberInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	if err := p.RemoveMember(r.Context(), q.actor(), id, in.UserID); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleLeave(w http.ResponseWriter, r *http.Request) error {
	var in orgInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	if err := p.Leave(r.Context(), q.u.ID, id); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleInvite(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		orgInput
		Email  string   `json:"email"`
		Roles  []string `json:"roles"`
		TeamID string   `json:"team_id"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	// The token goes only into the e-mail, never to the inviting person.
	inv, _, err := p.Invite(r.Context(), q.actor(), id, NewInvitation{Email: in.Email, Roles: in.Roles, TeamID: in.TeamID})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"invitation": inv})
}

func (p *Plugin) handleInvitations(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, r.URL.Query().Get("organization_id"))
	if err != nil {
		return err
	}
	list, err := p.Invitations(r.Context(), q.actor(), id)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"invitations": list})
}

func (p *Plugin) handleCancelInvitation(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		InvitationID string `json:"invitation_id"`
	}
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	if err := p.CancelInvitation(r.Context(), q.actor(), in.InvitationID); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleInvitation(w http.ResponseWriter, r *http.Request) error {
	if _, err := p.session(r); err != nil {
		return err
	}
	inv, o, err := p.InvitationByToken(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"invitation": inv, "organization": o})
}

func (p *Plugin) handleMyInvitations(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	list, err := p.UserInvitations(r.Context(), q.u)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"invitations": list})
}

type answerInput struct {
	Token        string `json:"token"`
	InvitationID string `json:"invitation_id"`
}

func (p *Plugin) handleAccept(w http.ResponseWriter, r *http.Request) error {
	var in answerInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	m, err := p.AcceptInvitation(r.Context(), q.u, InvitationRef{Token: in.Token, ID: in.InvitationID})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"member": m})
}

func (p *Plugin) handleReject(w http.ResponseWriter, r *http.Request) error {
	var in answerInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	if err := p.RejectInvitation(r.Context(), q.u, InvitationRef{Token: in.Token, ID: in.InvitationID}); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleTeams(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, r.URL.Query().Get("organization_id"))
	if err != nil {
		return err
	}
	list, err := p.Teams(r.Context(), q.actor(), id)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"teams": list})
}

type teamInput struct {
	orgInput
	TeamID string `json:"team_id"`
	Name   string `json:"name"`
	UserID string `json:"user_id"`
}

func (p *Plugin) handleCreateTeam(w http.ResponseWriter, r *http.Request) error {
	var in teamInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	id, err := p.orgID(r, q, in.OrganizationID)
	if err != nil {
		return err
	}
	t, err := p.CreateTeam(r.Context(), q.actor(), id, in.Name)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"team": t})
}

func (p *Plugin) handleUpdateTeam(w http.ResponseWriter, r *http.Request) error {
	var in teamInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	t, err := p.RenameTeam(r.Context(), q.actor(), in.TeamID, in.Name)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"team": t})
}

func (p *Plugin) handleDeleteTeam(w http.ResponseWriter, r *http.Request) error {
	var in teamInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	if err := p.DeleteTeam(r.Context(), q.actor(), in.TeamID); err != nil {
		return err
	}
	return noContent(w)
}

func (p *Plugin) handleTeamMembers(w http.ResponseWriter, r *http.Request) error {
	q, err := p.session(r)
	if err != nil {
		return err
	}
	list, err := p.TeamMembers(r.Context(), q.actor(), r.URL.Query().Get("team_id"))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"members": list})
}

func (p *Plugin) handleAddTeamMember(w http.ResponseWriter, r *http.Request) error {
	var in teamInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	m, err := p.AddTeamMember(r.Context(), q.actor(), in.TeamID, in.UserID)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"member": m})
}

func (p *Plugin) handleRemoveTeamMember(w http.ResponseWriter, r *http.Request) error {
	var in teamInput
	q, err := p.read(r, &in)
	if err != nil {
		return err
	}
	if err := p.RemoveTeamMember(r.Context(), q.actor(), in.TeamID, in.UserID); err != nil {
		return err
	}
	return noContent(w)
}
