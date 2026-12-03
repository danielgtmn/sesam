package organization

import (
	"context"
	"errors"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Active is what a session currently works in. Both are nil when nothing
// is chosen, or when the person lost access since.
type Active struct {
	Organization *Organization `json:"organization"`
	Team         *Team         `json:"team"`
	// Roles are the person's roles in the organization.
	Roles []string `json:"roles"`
}

// SetActive chooses the organization (and optionally a team of it) a
// session works in. The person needs access to the organization and must
// be in the team. An empty orgID clears the choice.
func (p *Plugin) SetActive(ctx context.Context, s sesam.Session, orgID, teamID string) (Active, error) {
	if orgID == "" {
		_, err := p.active.DeleteWhere(ctx, ablage.Eq("session_id", s.ID))
		return Active{Roles: []string{}}, err
	}
	if _, err := p.Roles(ctx, s.UserID, orgID); err != nil {
		return Active{}, err
	}
	var team *string
	if teamID != "" {
		t, err := p.teams.Get(ctx, teamID)
		if errors.Is(err, ablage.ErrNotFound) || (err == nil && t.OrganizationID != orgID) {
			return Active{}, ErrTeamNotFound
		}
		if err != nil {
			return Active{}, err
		}
		n, err := p.teamMembers.Count(ctx, ablage.And(ablage.Eq("team_id", teamID), ablage.Eq("user_id", s.UserID)))
		if err != nil {
			return Active{}, err
		}
		if n == 0 {
			return Active{}, ErrNotTeamMember
		}
		team = &teamID
	}
	row := activeRow{ID: s.ID, SessionID: s.ID, UserID: s.UserID, OrganizationID: orgID, TeamID: team, UpdatedAt: p.now()}
	if err := p.active.Upsert(ctx, &row); err != nil {
		return Active{}, err
	}
	return p.Active(ctx, s)
}

// Active returns what a session works in.
func (p *Plugin) Active(ctx context.Context, s sesam.Session) (Active, error) {
	none := Active{Roles: []string{}}
	r, err := p.active.Get(ctx, s.ID)
	if errors.Is(err, ablage.ErrNotFound) || (err == nil && r.UserID != s.UserID) {
		return none, nil
	}
	if err != nil {
		return none, err
	}
	roles, err := p.Roles(ctx, s.UserID, r.OrganizationID)
	if errors.Is(err, ErrOrganizationNotFound) {
		return none, nil
	}
	if err != nil {
		return none, err
	}
	o, err := p.orgs.Get(ctx, r.OrganizationID)
	if err != nil {
		return none, err
	}
	org := o.org()
	out := Active{Organization: &org, Roles: roles}
	if r.TeamID != nil {
		n, err := p.teamMembers.Count(ctx, ablage.And(ablage.Eq("team_id", *r.TeamID), ablage.Eq("user_id", s.UserID)))
		if err != nil {
			return none, err
		}
		if n > 0 {
			t, err := p.teams.Get(ctx, *r.TeamID)
			if err == nil {
				team := t.team()
				out.Team = &team
			} else if !errors.Is(err, ablage.ErrNotFound) {
				return none, err
			}
		}
	}
	return out, nil
}
