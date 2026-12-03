package organization_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/ablage/memstore"
	"github.com/ownlabs-dev/ablage/sqlstore"

	"github.com/ownlabs-dev/sesam/v2"
	"github.com/ownlabs-dev/sesam/v2/plugins/organization"
	"github.com/ownlabs-dev/sesam/v2/plugins/password"
)

var ctx = context.Background()

const pass = "correct horse battery"

func openSQLite(t *testing.T) ablage.Store {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := sqlstore.New(db, sqlstore.SQLite)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func openPostgres(t *testing.T) ablage.Store {
	dsn := os.Getenv("SESAM_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("SESAM_TEST_POSTGRES not set")
	}
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	name := "sesam_test_" + strings.ToLower(rand.Text()[:10])
	if _, err := admin.Exec("CREATE SCHEMA " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + name + " CASCADE") })
	u, _ := url.Parse(dsn)
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := sqlstore.New(db, sqlstore.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var stores = map[string]func(*testing.T) ablage.Store{
	"memory":   func(*testing.T) ablage.Store { return memstore.New() },
	"sqlite":   openSQLite,
	"postgres": openPostgres,
}

type client struct {
	t    *testing.T
	c    *http.Client
	base string
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, c: &http.Client{Jar: jar}, base: base}
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = strings.NewReader(string(b))
	}
	req, _ := http.NewRequest(method, c.base+"/api/auth"+path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.base)
	resp, err := c.c.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// must fails the test unless the request answers want.
func (c *client) must(want int, method, path string, body any) map[string]any {
	c.t.Helper()
	code, out := c.do(method, path, body)
	if code != want {
		c.t.Fatalf("%s %s: got %d %v, want %d", method, path, code, out, want)
	}
	return out
}

// refused fails the test unless the request answers status with code.
func (c *client) refused(status int, errCode, method, path string, body any) {
	c.t.Helper()
	code, out := c.do(method, path, body)
	if code != status || out["code"] != errCode {
		c.t.Fatalf("%s %s: got %d %v, want %d %s", method, path, code, out, status, errCode)
	}
}

type mailbox struct {
	mu   sync.Mutex
	sent []sesam.Email
}

func (m *mailbox) send(_ context.Context, e sesam.Email) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, e)
	return nil
}

var tokenRe = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

// token returns the invitation token from the last e-mail to addr.
func (m *mailbox) token(t *testing.T, addr string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.sent) - 1; i >= 0; i-- {
		if m.sent[i].To == addr {
			if g := tokenRe.FindStringSubmatch(m.sent[i].Text); g != nil {
				return g[1]
			}
		}
	}
	t.Fatalf("no invitation to %s", addr)
	return ""
}

type env struct {
	a    *sesam.Auth
	org  *organization.Plugin
	mail *mailbox
	srv  *httptest.Server
}

func setup(t *testing.T, db ablage.Store) *env {
	t.Helper()
	srv := httptest.NewServer(nil)
	t.Cleanup(srv.Close)
	mail := &mailbox{}
	roles := organization.DefaultRoles()
	roles[organization.RoleAdmin]["project"] = []string{"create"}
	roles[organization.RoleOwner]["project"] = []string{"create", "delete"}
	org := organization.New(organization.Options{
		Roles:         roles,
		InvitationURL: func(token string) string { return srv.URL + "/invite?token=" + token },
	})
	a, err := sesam.New(sesam.Config{Store: db, BaseURL: srv.URL, SendEmail: mail.send,
		Plugins: []sesam.Plugin{password.New(password.Options{}), org}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/auth/", a.Handler())
	srv.Config.Handler = mux
	return &env{a: a, org: org, mail: mail, srv: srv}
}

// person signs up a new person and returns their client and user id.
func (e *env) person(t *testing.T, email string) (*client, string) {
	c := newClient(t, e.srv.URL)
	out := c.must(201, "POST", "/sign-up", map[string]string{"email": email, "password": pass})
	return c, out["user"].(map[string]any)["id"].(string)
}

func id(m map[string]any, key string) string { return m[key].(map[string]any)["id"].(string) }

func roles(m map[string]any) []any {
	if r, ok := m["roles"].([]any); ok {
		return r
	}
	return nil
}

// TestHTTPFlow goes through organizations, invitations, roles, nesting,
// teams and the active organization with real HTTP clients, on every
// database.
func TestHTTPFlow(t *testing.T) {
	for name, open := range stores {
		t.Run(name, func(t *testing.T) { httpFlow(t, open(t)) })
	}
}

func httpFlow(t *testing.T, db ablage.Store) {
	e := setup(t, db)
	anna, annaID := e.person(t, "anna@example.com")
	ben, benID := e.person(t, "ben@example.com")
	carl, carlID := e.person(t, "carl@example.com")
	dave, _ := e.person(t, "dave@example.com")

	// Creating: the creator becomes owner; the slug is taken afterwards.
	if out := anna.must(200, "GET", "/organization/check-slug?slug=Acme", nil); out["available"] != true {
		t.Fatalf("slug free: %v", out)
	}
	out := anna.must(200, "POST", "/organization/create", map[string]any{"name": " Acme ", "slug": "Acme", "metadata": map[string]any{"plan": "pro"}})
	acme := id(out, "organization")
	if o := out["organization"].(map[string]any); o["name"] != "Acme" || o["slug"] != "acme" || o["metadata"].(map[string]any)["plan"] != "pro" {
		t.Fatalf("created: %v", out)
	}
	if r := out["member"].(map[string]any)["roles"].([]any); len(r) != 1 || r[0] != "owner" {
		t.Fatalf("creator roles: %v", out)
	}
	ben.refused(409, "slug_taken", "POST", "/organization/create", map[string]any{"name": "Other", "slug": "acme"})
	ben.refused(400, "invalid_input", "POST", "/organization/create", map[string]any{"name": "Other", "slug": "-no-"})
	if out := anna.must(200, "GET", "/organization/list", nil); len(out["organizations"].([]any)) != 1 {
		t.Fatalf("list: %v", out)
	}
	// Strangers cannot tell an organization from one that does not exist.
	dave.refused(404, "organization_not_found", "GET", "/organization?organization_id="+acme, nil)
	dave.refused(404, "organization_not_found", "GET", "/organization?slug=acme", nil)
	dave.refused(404, "organization_not_found", "GET", "/organization/members?organization_id="+acme, nil)
	dave.refused(400, "no_active_organization", "GET", "/organization/members", nil)

	// Inviting Ben as admin: the e-mail carries the link; the inviter never
	// sees the token.
	out = anna.must(200, "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "Ben@Example.com", "roles": []string{"admin"}})
	if _, has := out["token"]; has || out["invitation"].(map[string]any)["email"] != "ben@example.com" {
		t.Fatalf("invite: %v", out)
	}
	benToken := e.mail.token(t, "ben@example.com")
	if out := ben.must(200, "GET", "/organization/invitation?token="+benToken, nil); out["organization"].(map[string]any)["name"] != "Acme" {
		t.Fatalf("invitation by token: %v", out)
	}
	// Only the invited address can answer, and the list needs a confirmed
	// address.
	carl.refused(403, "invitation_other_email", "POST", "/organization/invitations/accept", map[string]string{"token": benToken})
	if out := ben.must(200, "GET", "/organization/my-invitations", nil); len(out["invitations"].([]any)) != 0 {
		t.Fatalf("unconfirmed address lists invitations: %v", out)
	}
	ben.must(200, "POST", "/organization/invitations/accept", map[string]string{"token": benToken})
	ben.refused(400, "invitation_invalid", "POST", "/organization/invitations/accept", map[string]string{"token": benToken})
	anna.refused(409, "already_member", "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "ben@example.com"})

	// Carl gets the default role; a replaced invitation stops working.
	anna.must(200, "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "carl@example.com"})
	oldCarl := e.mail.token(t, "carl@example.com")
	anna.must(200, "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "carl@example.com"})
	carl.refused(400, "invitation_invalid", "POST", "/organization/invitations/accept", map[string]string{"token": oldCarl})
	if out := anna.must(200, "GET", "/organization/invitations?organization_id="+acme, nil); len(out["invitations"].([]any)) != 1 {
		t.Fatalf("pending invitations: %v", out)
	}
	out = carl.must(200, "POST", "/organization/invitations/accept", map[string]string{"token": e.mail.token(t, "carl@example.com")})
	if r := out["member"].(map[string]any)["roles"].([]any); len(r) != 1 || r[0] != "member" {
		t.Fatalf("carl roles: %v", out)
	}
	// Dave rejects his invitation.
	anna.must(200, "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "dave@example.com"})
	dave.must(204, "POST", "/organization/invitations/reject", map[string]string{"token": e.mail.token(t, "dave@example.com")})
	dave.refused(400, "invitation_invalid", "POST", "/organization/invitations/accept", map[string]string{"token": e.mail.token(t, "dave@example.com")})

	if out := carl.must(200, "GET", "/organization/members?organization_id="+acme, nil); len(out["members"].([]any)) != 3 {
		t.Fatalf("members: %v", out)
	}

	// Permissions: members change nothing, admins cannot touch owners or
	// hand out what they do not have.
	carl.refused(403, "organization_forbidden", "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "x@example.com"})
	carl.refused(403, "organization_forbidden", "POST", "/organization/update", map[string]any{"organization_id": acme, "name": "Mine"})
	ben.refused(403, "organization_forbidden", "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": annaID, "roles": []string{"member"}})
	ben.refused(403, "organization_forbidden", "POST", "/organization/members/remove", map[string]any{"organization_id": acme, "user_id": annaID})
	ben.refused(403, "organization_forbidden", "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": carlID, "roles": []string{"owner"}})
	ben.refused(403, "organization_forbidden", "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "x@example.com", "roles": []string{"owner"}})
	ben.refused(403, "organization_forbidden", "POST", "/organization/delete", map[string]any{"organization_id": acme})
	ben.refused(400, "invalid_input", "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": carlID, "roles": []string{"boss"}})
	ben.must(200, "POST", "/organization/update", map[string]any{"organization_id": acme, "name": "Acme Inc."})

	// The app's own permissions.
	check := func(c *client, org string, want bool) {
		t.Helper()
		out := c.must(200, "POST", "/organization/has-permission", map[string]any{"organization_id": org, "permissions": map[string][]string{"project": {"create"}}})
		if out["allowed"] != want {
			t.Fatalf("has-permission: %v, want %v", out, want)
		}
	}
	check(ben, acme, true)
	check(carl, acme, false)
	check(dave, acme, false)
	if ok, err := e.org.HasPermission(ctx, annaID, acme, organization.Permissions{"project": {"create", "delete"}}); err != nil || !ok {
		t.Fatalf("owner project:delete: %v %v", ok, err)
	}

	// The last owner stays.
	anna.refused(409, "last_owner", "POST", "/organization/leave", map[string]any{"organization_id": acme})
	anna.refused(409, "last_owner", "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": annaID, "roles": []string{"admin"}})
	anna.must(200, "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": benID, "roles": []string{"owner"}})
	anna.must(200, "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": annaID, "roles": []string{"admin", "owner"}})
	anna.must(200, "POST", "/organization/members/update", map[string]any{"organization_id": acme, "user_id": benID, "roles": []string{"admin"}})

	// Nesting: Ben (admin of Acme) creates a tenant and has his roles there
	// without being listed; Carl only sees it.
	out = ben.must(200, "POST", "/organization/create", map[string]any{"name": "Acme EU", "slug": "acme-eu", "parent_id": acme})
	eu := id(out, "organization")
	out = ben.must(200, "POST", "/organization/create", map[string]any{"name": "Acme Berlin", "slug": "acme-berlin", "parent_id": eu})
	berlin := id(out, "organization")
	carl.refused(403, "organization_forbidden", "POST", "/organization/create", map[string]any{"name": "X", "slug": "x", "parent_id": acme})
	dave.refused(404, "organization_not_found", "POST", "/organization/create", map[string]any{"name": "X", "slug": "x", "parent_id": acme})
	if out := anna.must(200, "GET", "/organization?organization_id="+berlin, nil); len(roles(out)) != 2 {
		t.Fatalf("inherited roles of anna: %v", out)
	}
	if out := carl.must(200, "GET", "/organization?organization_id="+berlin, nil); len(roles(out)) != 1 || roles(out)[0] != "member" {
		t.Fatalf("inherited roles of carl: %v", out)
	}
	check(carl, berlin, false)
	check(ben, berlin, true)
	if out := carl.must(200, "GET", "/organization/children?organization_id="+acme, nil); len(out["organizations"].([]any)) != 1 {
		t.Fatalf("children: %v", out)
	}
	anna.refused(409, "organization_has_children", "POST", "/organization/delete", map[string]any{"organization_id": eu})

	// Teams and the active organization.
	out = anna.must(200, "POST", "/organization/teams/create", map[string]any{"organization_id": acme, "name": "Dev"})
	dev := id(out, "team")
	carl.refused(403, "organization_forbidden", "POST", "/organization/teams/create", map[string]any{"organization_id": acme, "name": "Mine"})
	carl.refused(403, "not_team_member", "POST", "/organization/set-active", map[string]any{"organization_id": acme, "team_id": dev})
	ben.must(200, "POST", "/organization/teams/members/add", map[string]any{"team_id": dev, "user_id": carlID})
	anna.refused(404, "member_not_found", "POST", "/organization/teams/members/add", map[string]any{"team_id": dev, "user_id": "nobody"})
	dave.refused(404, "team_not_found", "GET", "/organization/teams/members?team_id="+dev, nil)
	if out := carl.must(200, "GET", "/organization/teams/members?team_id="+dev, nil); len(out["members"].([]any)) != 1 {
		t.Fatalf("team members: %v", out)
	}
	if out := carl.must(200, "GET", "/organization/active", nil); out["organization"] != nil {
		t.Fatalf("active before: %v", out)
	}
	out = carl.must(200, "POST", "/organization/set-active", map[string]any{"organization_id": acme, "team_id": dev})
	if id(out, "organization") != acme || id(out, "team") != dev {
		t.Fatalf("set-active: %v", out)
	}
	// Without organization_id, the active one is used.
	if out := carl.must(200, "GET", "/organization/members", nil); len(out["members"].([]any)) != 3 {
		t.Fatalf("members of active: %v", out)
	}
	dave.refused(404, "organization_not_found", "POST", "/organization/set-active", map[string]any{"organization_id": acme})

	// Removing Carl takes him out of the team and ends his active choice.
	ben.must(204, "POST", "/organization/members/remove", map[string]any{"organization_id": acme, "user_id": carlID})
	if out := carl.must(200, "GET", "/organization/active", nil); out["organization"] != nil || out["team"] != nil {
		t.Fatalf("active after removal: %v", out)
	}
	if out := anna.must(200, "GET", "/organization/teams/members?team_id="+dev, nil); len(out["members"].([]any)) != 0 {
		t.Fatalf("team after removal: %v", out)
	}
	carl.refused(404, "organization_not_found", "GET", "/organization?organization_id="+berlin, nil)

	// Deleting a person removes their memberships.
	if err := e.a.DeleteUser(ctx, benID); err != nil {
		t.Fatal(err)
	}
	if out := anna.must(200, "GET", "/organization/members?organization_id="+acme, nil); len(out["members"].([]any)) != 1 {
		t.Fatalf("members after deleting ben: %v", out)
	}

	// Deleting from the bottom up.
	anna.must(204, "POST", "/organization/delete", map[string]any{"organization_id": berlin})
	anna.must(204, "POST", "/organization/delete", map[string]any{"organization_id": eu})
	anna.must(204, "POST", "/organization/delete", map[string]any{"organization_id": acme})
	if out := anna.must(200, "GET", "/organization/list", nil); len(out["organizations"].([]any)) != 0 {
		t.Fatalf("list after delete: %v", out)
	}
}

// TestConfirmedEmail lists and accepts invitations by id once the address
// is confirmed, without the link.
func TestConfirmedEmail(t *testing.T) {
	e := setup(t, memstore.New())
	anna, _ := e.person(t, "anna@example.com")
	ben, benID := e.person(t, "ben@example.com")
	out := anna.must(200, "POST", "/organization/create", map[string]any{"name": "Acme", "slug": "acme"})
	acme := id(out, "organization")
	out = anna.must(200, "POST", "/organization/invite", map[string]any{"organization_id": acme, "email": "ben@example.com"})
	inv := id(out, "invitation")
	ben.refused(403, "email_not_verified", "POST", "/organization/invitations/accept", map[string]string{"invitation_id": inv})
	yes := true
	if _, err := e.a.UpdateUser(ctx, benID, sesam.UserUpdate{EmailVerified: &yes}); err != nil {
		t.Fatal(err)
	}
	if out := ben.must(200, "GET", "/organization/my-invitations", nil); len(out["invitations"].([]any)) != 1 {
		t.Fatalf("my invitations: %v", out)
	}
	ben.must(200, "POST", "/organization/invitations/accept", map[string]string{"invitation_id": inv})
	if out := ben.must(200, "GET", "/organization/list", nil); len(out["organizations"].([]any)) != 1 {
		t.Fatalf("list: %v", out)
	}
}

// TestSystemAndLimits uses the Go API as the app itself and checks the
// limits.
func TestSystemAndLimits(t *testing.T) {
	db := memstore.New()
	org := organization.New(organization.Options{MaxMembers: 2, MaxOrganizations: 1, MaxDepth: 2})
	a, err := sesam.New(sesam.Config{Store: db, BaseURL: "http://localhost", Plugins: []sesam.Plugin{org}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	user := func(email string) string {
		u, err := a.CreateUser(ctx, sesam.NewUser{Email: email})
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	anna, ben, carl := user("anna@example.com"), user("ben@example.com"), user("carl@example.com")
	if _, _, err := org.CreateOrganization(ctx, organization.System, organization.NewOrganization{Name: "A", Slug: "a"}); err == nil {
		t.Fatal("System without owner was accepted")
	}
	o, _, err := org.CreateOrganization(ctx, organization.System, organization.NewOrganization{Name: "A", Slug: "a", Owner: anna})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := org.CreateOrganization(ctx, organization.As(anna), organization.NewOrganization{Name: "B", Slug: "b"}); !errors.Is(err, organization.ErrOrganizationLimit) {
		t.Fatalf("organization limit: %v", err)
	}
	if _, err := org.AddMember(ctx, organization.System, o.ID, ben, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := org.AddMember(ctx, organization.System, o.ID, carl, nil); !errors.Is(err, organization.ErrMemberLimit) {
		t.Fatalf("member limit: %v", err)
	}
	if _, _, err := org.Invite(ctx, organization.As(anna), o.ID, organization.NewInvitation{Email: "carl@example.com"}); !errors.Is(err, organization.ErrMemberLimit) {
		t.Fatalf("member limit on invite: %v", err)
	}
	if _, err := org.AddMember(ctx, organization.As(ben), o.ID, carl, nil); !errors.Is(err, organization.ErrForbidden) {
		t.Fatalf("member adds member: %v", err)
	}
	child, _, err := org.CreateOrganization(ctx, organization.System, organization.NewOrganization{Name: "C", Slug: "c", ParentID: o.ID, Owner: carl})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := org.CreateOrganization(ctx, organization.System, organization.NewOrganization{Name: "D", Slug: "d", ParentID: child.ID, Owner: carl}); !errors.Is(err, sesam.ErrInvalidInput) {
		t.Fatalf("depth: %v", err)
	}
	if err := org.DeleteOrganization(ctx, organization.As(ben), o.ID); !errors.Is(err, organization.ErrForbidden) {
		t.Fatalf("member deletes: %v", err)
	}
	if err := org.DeleteOrganization(ctx, organization.System, o.ID); !errors.Is(err, organization.ErrHasChildren) {
		t.Fatalf("delete with children: %v", err)
	}
}
