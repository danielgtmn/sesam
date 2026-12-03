package organization

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Organization is a group of people, e.g. a company or a customer.
type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Slug is unique and meant for addresses, e.g. "acme".
	Slug     string         `json:"slug"`
	Logo     string         `json:"logo,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
	// ParentID is the organization this one belongs to, if any.
	ParentID  string    `json:"parent_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r orgRow) org() Organization {
	o := Organization{ID: r.ID, Name: r.Name, Slug: r.Slug, Metadata: r.Metadata, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
	if r.Logo != nil {
		o.Logo = *r.Logo
	}
	if r.ParentID != nil {
		o.ParentID = *r.ParentID
	}
	return o
}

// NewOrganization is the input for CreateOrganization.
type NewOrganization struct {
	Name     string
	Slug     string
	Logo     string
	Metadata map[string]any
	// ParentID creates the organization inside another one; the actor
	// needs the permission organization:create there.
	ParentID string
	// Owner becomes the first member, with Options.CreatorRole. It is the
	// acting person; with System it must be set.
	Owner string
}

// OrganizationUpdate changes the fields that are not nil. An empty Logo
// removes it.
type OrganizationUpdate struct {
	Name     *string
	Slug     *string
	Logo     *string
	Metadata *map[string]any
}

var slugRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$`)

// NormalizeSlug trims and lower-cases a slug and checks it: 1 to 64
// characters, letters a-z, digits and "-", not at the start or end.
func NormalizeSlug(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if !slugRe.MatchString(s) {
		return "", sesam.InvalidInput("The address must be 1 to 64 characters long and may contain only letters, digits and dashes.")
	}
	return s, nil
}

func normalizeName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > 200 || strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return "", sesam.InvalidInput("Enter a name of at most 200 characters.")
	}
	return s, nil
}

func checkLogo(s string) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if len(s) > 2048 || strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return nil, sesam.InvalidInput("The logo address is too long or contains invalid characters.")
	}
	return &s, nil
}

func checkMetadata(m map[string]any) error {
	if m == nil {
		return nil
	}
	b, err := json.Marshal(m)
	if err != nil || len(b) > 16<<10 {
		return sesam.InvalidInput("The additional data is too large.")
	}
	return nil
}

// slugErr turns a duplicate slug into ErrSlugTaken.
func slugErr(err error) error {
	if errors.Is(err, ablage.ErrDuplicate) {
		return ErrSlugTaken
	}
	return err
}

// CreateOrganization creates an organization with its owner as first
// member and returns both.
func (p *Plugin) CreateOrganization(ctx context.Context, actor Actor, n NewOrganization) (Organization, Member, error) {
	fail := func(err error) (Organization, Member, error) { return Organization{}, Member{}, err }
	if err := actor.valid(); err != nil {
		return fail(err)
	}
	if !actor.system {
		n.Owner = actor.userID
	}
	if n.Owner == "" {
		return fail(errors.New("organization: NewOrganization.Owner is required when acting as System"))
	}
	if _, err := p.a.User(ctx, n.Owner); err != nil {
		return fail(err)
	}
	var err error
	if n.Name, err = normalizeName(n.Name); err != nil {
		return fail(err)
	}
	if n.Slug, err = NormalizeSlug(n.Slug); err != nil {
		return fail(err)
	}
	if err := checkMetadata(n.Metadata); err != nil {
		return fail(err)
	}
	logo, err := checkLogo(n.Logo)
	if err != nil {
		return fail(err)
	}
	if h := p.o.Hooks.BeforeCreateOrganization; h != nil {
		if err := h(ctx, &n); err != nil {
			return fail(err)
		}
	}
	now := p.now()
	row := orgRow{ID: ablage.NewID(), Name: n.Name, Slug: n.Slug, Logo: logo, Metadata: n.Metadata, CreatedAt: now, UpdatedAt: now}
	if err := p.beforeAddMember(ctx, row.ID, n.Owner, []string{p.o.CreatorRole}); err != nil {
		return fail(err)
	}
	var m memberRow
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		if n.ParentID != "" {
			if _, err := p.authorize(ctx, tx, actor, n.ParentID, ResourceOrganization, ActionCreate); err != nil {
				return err
			}
			chain, err := p.chain(ctx, tx, n.ParentID)
			if err != nil {
				return err
			}
			if len(chain) >= p.o.MaxDepth {
				return sesam.InvalidInput("Organizations cannot be nested deeper than %d levels.", p.o.MaxDepth)
			}
			row.ParentID = &n.ParentID
		}
		if err := p.checkOrganizationLimit(ctx, tx, n.Owner); err != nil {
			return err
		}
		if err := p.orgs.With(tx).Create(ctx, &row); err != nil {
			return slugErr(err)
		}
		m = memberRow{OrganizationID: row.ID, UserID: n.Owner, Roles: p.o.CreatorRole, CreatedAt: now, UpdatedAt: now}
		return p.members.With(tx).Create(ctx, &m)
	})
	if err != nil {
		return fail(err)
	}
	o, mem := row.org(), m.member()
	if h := p.o.Hooks.AfterCreateOrganization; h != nil {
		h(ctx, o)
	}
	p.afterAddMember(ctx, mem)
	return o, mem, nil
}

// Organization returns an organization the actor has access to.
func (p *Plugin) Organization(ctx context.Context, actor Actor, id string) (Organization, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, id, "", ""); err != nil {
		return Organization{}, err
	}
	r, err := p.orgs.Get(ctx, id)
	if errors.Is(err, ablage.ErrNotFound) {
		return Organization{}, ErrOrganizationNotFound
	}
	return r.org(), err
}

// OrganizationBySlug returns an organization the actor has access to.
func (p *Plugin) OrganizationBySlug(ctx context.Context, actor Actor, slug string) (Organization, error) {
	slug, err := NormalizeSlug(slug)
	if err != nil {
		return Organization{}, ErrOrganizationNotFound
	}
	r, err := p.orgs.First(ctx, ablage.Query{Where: ablage.Eq("slug", slug)})
	if errors.Is(err, ablage.ErrNotFound) {
		return Organization{}, ErrOrganizationNotFound
	}
	if err != nil {
		return Organization{}, err
	}
	return p.Organization(ctx, actor, r.ID)
}

// SlugAvailable reports whether no organization uses slug yet.
func (p *Plugin) SlugAvailable(ctx context.Context, slug string) (bool, error) {
	slug, err := NormalizeSlug(slug)
	if err != nil {
		return false, err
	}
	n, err := p.orgs.Count(ctx, ablage.Eq("slug", slug))
	return n == 0, err
}

// Organizations returns the organizations a person is a direct member of,
// by name. Organizations inside them are listed with Children.
func (p *Plugin) Organizations(ctx context.Context, userID string) ([]Organization, error) {
	ms, err := p.members.Find(ctx, ablage.Query{Where: ablage.Eq("user_id", userID)})
	if err != nil || len(ms) == 0 {
		return []Organization{}, err
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.OrganizationID
	}
	return p.findOrgs(ctx, ablage.In("id", ids...))
}

// Children returns the organizations directly inside one, by name.
func (p *Plugin) Children(ctx context.Context, actor Actor, orgID string) ([]Organization, error) {
	if _, err := p.authorize(ctx, p.a.Store(), actor, orgID, "", ""); err != nil {
		return nil, err
	}
	return p.findOrgs(ctx, ablage.Eq("parent_id", orgID))
}

func (p *Plugin) findOrgs(ctx context.Context, where ablage.Cond) ([]Organization, error) {
	rows, err := p.orgs.Find(ctx, ablage.Query{Where: where, OrderBy: []ablage.Order{ablage.Asc("name")}})
	out := make([]Organization, len(rows))
	for i, r := range rows {
		out[i] = r.org()
	}
	return out, err
}

// UpdateOrganization changes an organization; the actor needs
// organization:update.
func (p *Plugin) UpdateOrganization(ctx context.Context, actor Actor, id string, u OrganizationUpdate) (Organization, error) {
	set := ablage.Row{"updated_at": p.now()}
	if u.Name != nil {
		n, err := normalizeName(*u.Name)
		if err != nil {
			return Organization{}, err
		}
		set["name"] = n
	}
	if u.Slug != nil {
		s, err := NormalizeSlug(*u.Slug)
		if err != nil {
			return Organization{}, err
		}
		set["slug"] = s
	}
	if u.Logo != nil {
		l, err := checkLogo(*u.Logo)
		if err != nil {
			return Organization{}, err
		}
		if l == nil {
			set["logo"] = nil
		} else {
			set["logo"] = *l
		}
	}
	if u.Metadata != nil {
		if err := checkMetadata(*u.Metadata); err != nil {
			return Organization{}, err
		}
		set["metadata"] = *u.Metadata
	}
	var r orgRow
	err := p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		if _, err := p.authorize(ctx, tx, actor, id, ResourceOrganization, ActionUpdate); err != nil {
			return err
		}
		if err := p.orgs.With(tx).Patch(ctx, id, set); err != nil {
			return slugErr(err)
		}
		var err error
		r, err = p.orgs.With(tx).Get(ctx, id)
		return err
	})
	if err != nil {
		return Organization{}, err
	}
	return r.org(), nil
}

// DeleteOrganization deletes an organization with its members, teams and
// invitations; the actor needs organization:delete. Organizations inside
// it must be deleted first (ErrHasChildren).
func (p *Plugin) DeleteOrganization(ctx context.Context, actor Actor, id string) error {
	if _, err := p.authorize(ctx, p.a.Store(), actor, id, ResourceOrganization, ActionDelete); err != nil {
		return err
	}
	r, err := p.orgs.Get(ctx, id)
	if err != nil {
		return err
	}
	o := r.org()
	if h := p.o.Hooks.BeforeDeleteOrganization; h != nil {
		if err := h(ctx, o); err != nil {
			return err
		}
	}
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		n, err := p.orgs.With(tx).Count(ctx, ablage.Eq("parent_id", id))
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrHasChildren
		}
		// Team memberships go with the teams, invitations, members and
		// active choices with the organization (cascade).
		err = p.orgs.With(tx).Delete(ctx, id)
		if errors.Is(err, ablage.ErrReference) {
			return ErrHasChildren
		}
		return err
	})
	if err != nil {
		return err
	}
	if h := p.o.Hooks.AfterDeleteOrganization; h != nil {
		h(ctx, o)
	}
	return nil
}
