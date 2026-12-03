package organization

import (
	"context"
	"errors"
	"time"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Team is a group of members inside an organization.
type Team struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (r teamRow) team() Team {
	return Team{ID: r.ID, OrganizationID: r.OrganizationID, Name: r.Name, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

// TeamMember is a person in a team.
type TeamMember struct {
	TeamID    string      `json:"team_id"`
	UserID    string      `json:"user_id"`
	CreatedAt time.Time   `json:"created_at"`
	User      *sesam.User `json:"user,omitempty"`
}

// teamFor returns a team and checks the actor's permission in its
// organization. Teams of organizations the actor has no access to are not
// found.
func (p *Plugin) teamFor(ctx context.Context, tx ablage.Store, actor Actor, teamID, action string) (teamRow, error) {
	t, err := p.teams.With(tx).Get(ctx, teamID)
	if errors.Is(err, ablage.ErrNotFound) {
		return t, ErrTeamNotFound
	}
	if err != nil {
		return t, err
	}
	_, err = p.authorize(ctx, tx, actor, t.OrganizationID, ResourceTeam, action)
	if errors.Is(err, ErrOrganizationNotFound) {
		return t, ErrTeamNotFound
	}
	return t, err
}

// CreateTeam creates a team; the actor needs team:create.
func (p *Plugin) CreateTeam(ctx context.Context, actor Actor, orgID, name string) (Team, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Team{}, err
	}
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, ResourceTeam, ActionCreate); err != nil {
		return Team{}, err
	}
	now := p.now()
	t := teamRow{OrganizationID: orgID, Name: name, CreatedAt: now, UpdatedAt: now}
	if err := p.teams.Create(ctx, &t); err != nil {
		return Team{}, err
	}
	return t.team(), nil
}

// RenameTeam renames a team; the actor needs team:update.
func (p *Plugin) RenameTeam(ctx context.Context, actor Actor, teamID, name string) (Team, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Team{}, err
	}
	t, err := p.teamFor(ctx, p.a.Store(), actor, teamID, ActionUpdate)
	if err != nil {
		return Team{}, err
	}
	t.Name, t.UpdatedAt = name, p.now()
	if err := p.teams.Patch(ctx, t.ID, ablage.Row{"name": t.Name, "updated_at": t.UpdatedAt}); err != nil {
		return Team{}, err
	}
	return t.team(), nil
}

// DeleteTeam deletes a team; the actor needs team:delete. Its members stay
// members of the organization.
func (p *Plugin) DeleteTeam(ctx context.Context, actor Actor, teamID string) error {
	if _, err := p.teamFor(ctx, p.a.Store(), actor, teamID, ActionDelete); err != nil {
		return err
	}
	return p.teams.Delete(ctx, teamID)
}

// Teams lists the teams of an organization by name; the actor needs access
// to the organization.
func (p *Plugin) Teams(ctx context.Context, actor Actor, orgID string) ([]Team, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, "", ""); err != nil {
		return nil, err
	}
	return p.findTeams(ctx, ablage.Eq("organization_id", orgID))
}

func (p *Plugin) findTeams(ctx context.Context, where ablage.Cond) ([]Team, error) {
	rows, err := p.teams.Find(ctx, ablage.Query{Where: where, OrderBy: []ablage.Order{ablage.Asc("name")}})
	out := make([]Team, len(rows))
	for i, r := range rows {
		out[i] = r.team()
	}
	return out, err
}

// UserTeams lists the teams a person is in within an organization.
func (p *Plugin) UserTeams(ctx context.Context, userID, orgID string) ([]Team, error) {
	tms, err := p.teamMembers.Find(ctx, ablage.Query{Where: ablage.Eq("user_id", userID)})
	if err != nil || len(tms) == 0 {
		return []Team{}, err
	}
	ids := make([]string, len(tms))
	for i, tm := range tms {
		ids[i] = tm.TeamID
	}
	return p.findTeams(ctx, ablage.And(ablage.In("id", ids...), ablage.Eq("organization_id", orgID)))
}

// AddTeamMember puts a person in a team; the actor needs team:update. The
// person must have access to the team's organization.
func (p *Plugin) AddTeamMember(ctx context.Context, actor Actor, teamID, userID string) (TeamMember, error) {
	var tm teamMemberRow
	err := p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		t, err := p.teamFor(ctx, tx, actor, teamID, ActionUpdate)
		if err != nil {
			return err
		}
		roles, err := p.effectiveRoles(ctx, tx, userID, t.OrganizationID)
		if err != nil {
			return err
		}
		if len(roles) == 0 {
			return ErrMemberNotFound
		}
		tm = teamMemberRow{TeamID: teamID, UserID: userID, CreatedAt: p.now()}
		err = p.teamMembers.With(tx).Create(ctx, &tm)
		if errors.Is(err, ablage.ErrDuplicate) {
			return ErrAlreadyMember
		}
		return err
	})
	if err != nil {
		return TeamMember{}, err
	}
	return TeamMember{TeamID: tm.TeamID, UserID: tm.UserID, CreatedAt: tm.CreatedAt}, nil
}

// RemoveTeamMember takes a person out of a team; the actor needs
// team:update, or is that person.
func (p *Plugin) RemoveTeamMember(ctx context.Context, actor Actor, teamID, userID string) error {
	action := ActionUpdate
	if !actor.system && actor.userID == userID {
		action = ""
	}
	if _, err := p.teamFor(ctx, p.a.Store(), actor, teamID, action); err != nil {
		return err
	}
	n, err := p.teamMembers.DeleteWhere(ctx, ablage.And(ablage.Eq("team_id", teamID), ablage.Eq("user_id", userID)))
	if err == nil && n == 0 {
		return ErrMemberNotFound
	}
	return err
}

// TeamMembers lists the people in a team; the actor needs access to the
// organization.
func (p *Plugin) TeamMembers(ctx context.Context, actor Actor, teamID string) ([]TeamMember, error) {
	if _, err := p.teamFor(ctx, p.a.Store(), actor, teamID, ""); err != nil {
		return nil, err
	}
	rows, err := p.teamMembers.Find(ctx, ablage.Query{Where: ablage.Eq("team_id", teamID),
		OrderBy: []ablage.Order{ablage.Asc("created_at")}})
	if err != nil {
		return nil, err
	}
	out := make([]TeamMember, 0, len(rows))
	for _, r := range rows {
		u, err := p.a.User(ctx, r.UserID)
		if errors.Is(err, sesam.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, TeamMember{TeamID: r.TeamID, UserID: r.UserID, CreatedAt: r.CreatedAt, User: &u})
	}
	return out, nil
}
