package twofactor_test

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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/ablage/memstore"
	"github.com/ownlabs-dev/ablage/sqlstore"
	"github.com/ownlabs-dev/panzerschrank"

	"github.com/ownlabs-dev/sesam/v2"
	"github.com/ownlabs-dev/sesam/v2/plugins/password"
	"github.com/ownlabs-dev/sesam/v2/plugins/twofactor"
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

// clock is a settable time, safe to read from handlers.
type clock struct{ unix atomic.Int64 }

func (c *clock) now() time.Time         { return time.Unix(c.unix.Load(), 0) }
func (c *clock) add(d time.Duration)    { c.unix.Add(int64(d / time.Second)) }
func newClock() *clock                  { c := &clock{}; c.unix.Store(1_800_000_000); return c }
func (c *clock) code(secret string) any { return twofactor.Code(secret, c.now()) }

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
	req, _ := http.NewRequest(method, c.base+path, r)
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

type env struct {
	a   *sesam.Auth
	tf  *twofactor.Plugin
	clk *clock
	srv *httptest.Server
}

func setup(t *testing.T, db ablage.Store, box *panzerschrank.Box) *env {
	t.Helper()
	clk := newClock()
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	t.Cleanup(srv.Close)
	pw := password.New(password.Options{})
	tf := twofactor.New(twofactor.Options{Box: box, Issuer: "Test"})
	a, err := sesam.New(sesam.Config{Store: db, BaseURL: srv.URL, Now: clk.now, Plugins: []sesam.Plugin{pw, tf}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/auth/", a.Handler())
	mux.Handle("/app", a.Middleware(a.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur, _ := sesam.FromContext(r.Context())
		sesam.WriteJSON(w, 200, map[string]string{"hello": cur.User.Email})
	}))))
	srv.Config.Handler = mux
	return &env{a: a, tf: tf, clk: clk, srv: srv}
}

func newBox(t *testing.T) *panzerschrank.Box {
	box, err := panzerschrank.New(panzerschrank.GenerateKey())
	if err != nil {
		t.Fatal(err)
	}
	return box
}

var signIn = map[string]string{"email": "anna@example.com", "password": pass}

// TestHTTPFlow turns two-factor sign-in on and off and signs in with app
// and backup codes, with a real HTTP client and cookie jar, on every
// database.
func TestHTTPFlow(t *testing.T) {
	for name, open := range stores {
		t.Run(name, func(t *testing.T) { httpFlow(t, open(t)) })
	}
}

func httpFlow(t *testing.T, db ablage.Store) {
	e := setup(t, db, newBox(t))
	c := newClient(t, e.srv.URL)

	if code, body := c.do("POST", "/api/auth/sign-up", map[string]string{"email": "anna@example.com", "password": pass}); code != 201 {
		t.Fatalf("sign-up: %d %v", code, body)
	}
	if code, body := c.do("GET", "/api/auth/two-factor", nil); code != 200 || body["enabled"] != false {
		t.Fatalf("status before: %d %v", code, body)
	}
	if code, body := c.do("POST", "/api/auth/two-factor/enable", map[string]string{"code": "123456"}); code != 409 || body["code"] != "two_factor_not_set_up" {
		t.Fatalf("enable before setup: %d %v", code, body)
	}

	// Setting up: a first secret that is never confirmed is replaced.
	c.do("POST", "/api/auth/two-factor/setup", nil)
	code, body := c.do("POST", "/api/auth/two-factor/setup", nil)
	secret, _ := body["secret"].(string)
	if code != 200 || secret == "" || !strings.HasPrefix(body["uri"].(string), "otpauth://totp/Test:anna%40example.com?") && !strings.HasPrefix(body["uri"].(string), "otpauth://totp/Test:anna@example.com?") {
		t.Fatalf("setup: %d %v", code, body)
	}
	if code, body := c.do("POST", "/api/auth/two-factor/enable", map[string]string{"code": wrong(e.clk.code(secret))}); code != 401 || body["code"] != "invalid_code" {
		t.Fatalf("enable with wrong code: %d %v", code, body)
	}
	code, body = c.do("POST", "/api/auth/two-factor/enable", map[string]any{"code": e.clk.code(secret)})
	if code != 200 || len(body["backup_codes"].([]any)) != twofactor.BackupCodeCount {
		t.Fatalf("enable: %d %v", code, body)
	}
	backup := body["backup_codes"].([]any)
	if code, body := c.do("POST", "/api/auth/two-factor/setup", nil); code != 409 || body["code"] != "two_factor_on" {
		t.Fatalf("setup when on: %d %v", code, body)
	}
	// The secret is stored encrypted.
	rows, err := db.Find(ctx, twofactor.TableSecrets, ablage.Query{})
	if err != nil || len(rows) != 1 || strings.Contains(rows[0]["secret"].(string), secret) {
		t.Fatalf("stored secret: %v %v", rows, err)
	}

	// Signing in now stops before the session.
	c.do("POST", "/api/auth/sign-out", nil)
	code, body = c.do("POST", "/api/auth/sign-in", signIn)
	if code != 202 || body["code"] != "two_factor_required" {
		t.Fatalf("sign-in: %d %v", code, body)
	}
	if code, _ := c.do("GET", "/app", nil); code != 401 {
		t.Fatalf("app after first step: %d", code)
	}
	// The code used to turn it on does not work a second time.
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": e.clk.code(secret)}); code != 401 || body["code"] != "invalid_code" {
		t.Fatalf("verify with used code: %d %v", code, body)
	}
	e.clk.add(30 * time.Second)
	// Without the cookie of the first step, a code is no use.
	other := newClient(t, e.srv.URL)
	if code, body := other.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": e.clk.code(secret)}); code != 401 || body["code"] != "sign_in_expired" {
		t.Fatalf("verify without first step: %d %v", code, body)
	}
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": e.clk.code(secret)}); code != 200 || body["user"].(map[string]any)["email"] != "anna@example.com" {
		t.Fatalf("verify: %d %v", code, body)
	}
	if code, body := c.do("GET", "/app", nil); code != 200 || body["hello"] != "anna@example.com" {
		t.Fatalf("app after verify: %d %v", code, body)
	}

	// A backup code, typed in capitals, works once.
	c.do("POST", "/api/auth/sign-out", nil)
	c.do("POST", "/api/auth/sign-in", signIn)
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": strings.ToUpper(backup[0].(string))}); code != 200 {
		t.Fatalf("verify with backup code: %d %v", code, body)
	}
	c.do("POST", "/api/auth/sign-out", nil)
	c.do("POST", "/api/auth/sign-in", signIn)
	if code, _ := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": backup[0]}); code != 401 {
		t.Fatalf("backup code twice: %d", code)
	}
	// The waiting sign-in ends after 5 minutes.
	e.clk.add(6 * time.Minute)
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": backup[1]}); code != 401 || body["code"] != "sign_in_expired" {
		t.Fatalf("verify after 6 minutes: %d %v", code, body)
	}
	c.do("POST", "/api/auth/sign-in", signIn)
	c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": backup[1]})
	if code, body := c.do("GET", "/api/auth/two-factor", nil); code != 200 || body["enabled"] != true || body["backup_codes_left"] != float64(8) {
		t.Fatalf("status: %d %v", code, body)
	}

	// New backup codes replace the old ones.
	e.clk.add(30 * time.Second)
	code, body = c.do("POST", "/api/auth/two-factor/backup-codes", map[string]any{"code": e.clk.code(secret)})
	if code != 200 || len(body["backup_codes"].([]any)) != twofactor.BackupCodeCount {
		t.Fatalf("new backup codes: %d %v", code, body)
	}
	if err := e.tf.Verify(ctx, userID(t, e), backup[2].(string)); !errors.Is(err, twofactor.ErrInvalidCode) {
		t.Fatalf("old backup code: %v", err)
	}
	backup = body["backup_codes"].([]any)

	// Turning it off needs a code; then sign-in is one step again.
	if code, _ := c.do("POST", "/api/auth/two-factor/disable", map[string]any{"code": "abcd-efgh-ijkl-mnop"}); code != 401 {
		t.Fatalf("disable with wrong code: %d", code)
	}
	if code, body := c.do("POST", "/api/auth/two-factor/disable", map[string]any{"code": backup[0]}); code != 204 {
		t.Fatalf("disable: %d %v", code, body)
	}
	c.do("POST", "/api/auth/sign-out", nil)
	if code, body := c.do("POST", "/api/auth/sign-in", signIn); code != 200 {
		t.Fatalf("sign-in after disable: %d %v", code, body)
	}
	if n, _ := db.Count(ctx, twofactor.TableBackupCodes, ablage.Cond{}); n != 0 {
		t.Fatalf("backup codes left after disable: %d", n)
	}
}

func wrong(c any) string {
	if c.(string) == "000000" {
		return "000001"
	}
	return "000000"
}

func userID(t *testing.T, e *env) string {
	t.Helper()
	u, err := e.a.UserByEmail(ctx, "anna@example.com")
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// enabledUser creates anna with two-factor sign-in on and returns the
// secret and backup codes.
func enabledUser(t *testing.T, e *env) (string, []string) {
	t.Helper()
	pw, _ := e.a.Plugin("password")
	u, err := pw.(*password.Plugin).CreateUser(ctx, sesam.NewUser{Email: "anna@example.com"}, pass)
	if err != nil {
		t.Fatal(err)
	}
	info, err := e.tf.Setup(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	codes, err := e.tf.Enable(ctx, u.ID, twofactor.Code(info.Secret, e.clk.now()))
	if err != nil {
		t.Fatal(err)
	}
	e.clk.add(30 * time.Second)
	return info.Secret, codes
}

func TestAttemptLimit(t *testing.T) {
	e := setup(t, memstore.New(), newBox(t))
	secret, _ := enabledUser(t, e)
	c := newClient(t, e.srv.URL)
	c.do("POST", "/api/auth/sign-in", signIn)
	bad := wrong(e.clk.code(secret))
	for i := range 5 {
		if code, _ := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": bad}); code != 401 {
			t.Fatalf("attempt %d: %d", i+1, code)
		}
	}
	// Now even the right code is refused until the window ends.
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": e.clk.code(secret)}); code != 429 || body["code"] != "rate_limited" {
		t.Fatalf("after 5 wrong codes: %d %v", code, body)
	}
}

// With another key the secret cannot be read: the person gets a plain
// message, the details go to the log.
func TestWrongKey(t *testing.T) {
	db := memstore.New()
	e := setup(t, db, newBox(t))
	secret, _ := enabledUser(t, e)
	e2 := setup(t, db, newBox(t))
	e2.clk.unix.Store(e.clk.unix.Load())
	c := newClient(t, e2.srv.URL)
	c.do("POST", "/api/auth/sign-in", signIn)
	if code, body := c.do("POST", "/api/auth/two-factor/verify", map[string]any{"code": e2.clk.code(secret)}); code != 503 || body["code"] != "two_factor_unavailable" {
		t.Fatalf("verify with another key: %d %v", code, body)
	}
}

// Go callers get the waiting sign-in's token in the error.
func TestGoAPI(t *testing.T) {
	e := setup(t, memstore.New(), newBox(t))
	secret, codes := enabledUser(t, e)
	pw, _ := e.a.Plugin("password")
	_, _, _, err := pw.(*password.Plugin).SignIn(ctx, password.Credentials{Identifier: "anna@example.com", Password: pass}, sesam.SessionMeta{})
	var step *sesam.StepRequiredError
	if !errors.As(err, &step) || !errors.Is(err, twofactor.ErrCodeRequired) || step.Token == "" {
		t.Fatalf("sign-in: %v", err)
	}
	u, token, s, err := e.tf.VerifySignIn(ctx, step.Token, twofactor.Code(secret, e.clk.now()), sesam.SessionMeta{})
	if err != nil || token == "" || s.UserID != u.ID {
		t.Fatalf("verify: %v", err)
	}
	if _, _, _, err := e.tf.VerifySignIn(ctx, step.Token, codes[0], sesam.SessionMeta{}); !errors.Is(err, twofactor.ErrSignInExpired) {
		t.Fatalf("token twice: %v", err)
	}
	// Deleting the user removes the plugin's rows.
	if err := e.a.DeleteUser(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{twofactor.TableSecrets, twofactor.TableBackupCodes} {
		if n, _ := e.a.Store().Count(ctx, table, ablage.Cond{}); n != 0 {
			t.Errorf("%s: %d rows left", table, n)
		}
	}
}
