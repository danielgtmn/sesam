package oauthserver_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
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

	"github.com/ownlabs-dev/sesam/v2"
	"github.com/ownlabs-dev/sesam/v2/plugins/oauthserver"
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

type clock struct{ unix atomic.Int64 }

func (c *clock) now() time.Time      { return time.Unix(c.unix.Load(), 0) }
func (c *clock) add(d time.Duration) { c.unix.Add(int64(d / time.Second)) }

type env struct {
	t     *testing.T
	a     *sesam.Auth
	oa    *oauthserver.Plugin
	clk   *clock
	srv   *httptest.Server
	docs  *httptest.Server // serves client metadata documents over https
	doc   atomic.Value     // the document served at /client.json
	mcp   string           // the protected resource
	store ablage.Store
}

func setup(t *testing.T, db ablage.Store, mod func(*oauthserver.Options)) *env {
	t.Helper()
	e := &env{t: t, clk: &clock{}, store: db}
	e.clk.unix.Store(1_800_000_000)
	e.docs = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/client.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, e.doc.Load().(string))
	}))
	t.Cleanup(e.docs.Close)
	e.srv = httptest.NewUnstartedServer(nil)
	e.srv.Start()
	t.Cleanup(e.srv.Close)
	e.mcp = e.srv.URL + "/mcp"
	o := oauthserver.Options{
		LoginURL:   "/sign-in",
		ConsentURL: "/consent",
		Scopes:     map[string]string{"projects:read": "See your projects", "projects:write": "Change your projects"},
		Resources:  []string{e.mcp},
		HTTPClient: e.docs.Client(),
	}
	if mod != nil {
		mod(&o)
	}
	e.oa = oauthserver.New(o)
	a, err := sesam.New(sesam.Config{Store: db, BaseURL: e.srv.URL, Now: e.clk.now,
		Plugins: []sesam.Plugin{password.New(password.Options{}), e.oa}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	e.a = a
	mux := http.NewServeMux()
	mux.Handle("/api/auth/", a.Handler())
	mux.Handle("GET "+e.oa.MetadataPath(), e.oa.Metadata())
	mcp := oauthserver.ProtectOptions{Resource: e.mcp, Scopes: []string{"projects:read"}, Name: "Projects"}
	mux.Handle("GET "+e.oa.ResourceMetadataPath(e.mcp), e.oa.ResourceMetadata(mcp))
	mux.Handle("/mcp", e.oa.Protect(mcp)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := oauthserver.AccessFromContext(r.Context())
		sesam.WriteJSON(w, 200, map[string]any{"email": acc.User.Email, "client": acc.ClientID, "scopes": acc.Scopes})
	})))
	e.srv.Config.Handler = mux
	return e
}

// browser is a person's browser: cookies, same origin, redirects not
// followed so they can be checked.
type browser struct {
	t    *testing.T
	c    *http.Client
	base string
}

func (e *env) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: e.t, base: e.srv.URL, c: &http.Client{Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (b *browser) do(method, path string, body any) (int, map[string]any, http.Header) {
	b.t.Helper()
	var r io.Reader
	if body != nil {
		j, _ := json.Marshal(body)
		r = strings.NewReader(string(j))
	}
	req, _ := http.NewRequest(method, b.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", b.base)
	resp, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out, resp.Header
}

// post sends a form like a program does: no cookies, from another site.
func (e *env) post(path string, form url.Values, basic ...string) (int, map[string]any, http.Header) {
	e.t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://program.example")
	if len(basic) == 2 {
		req.SetBasicAuth(basic[0], basic[1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out, resp.Header
}

func (e *env) callMCP(token string) (int, map[string]any, http.Header) {
	e.t.Helper()
	req, _ := http.NewRequest("POST", e.mcp, strings.NewReader("{}"))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out, resp.Header
}

func pkce() (verifier, challenge string) {
	verifier = rand.Text() + rand.Text()
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func authorizeURL(clientID, redirect, challenge, scope, resource, state string) string {
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirect},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "state": {state}}
	if scope != "" {
		q.Set("scope", scope)
	}
	if resource != "" {
		q.Set("resource", resource)
	}
	return "/api/auth/oauth2/authorize?" + q.Encode()
}

func location(t *testing.T, code int, h http.Header) *url.URL {
	t.Helper()
	if code != http.StatusFound {
		t.Fatalf("expected a redirect, got %d", code)
	}
	u, err := url.Parse(h.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// authorize runs the browser part with consent and returns the code.
func (e *env) authorize(b *browser, clientID, redirect, challenge, scope string, expectConsent bool) string {
	e.t.Helper()
	code, _, h := b.do("GET", authorizeURL(clientID, redirect, challenge, scope, e.mcp, "xyz"), nil)
	loc := location(e.t, code, h)
	if expectConsent {
		if loc.Path != "/consent" {
			e.t.Fatalf("expected the consent page, got %s", loc)
		}
		c, body, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": loc.Query().Get("request"), "accept": true})
		if c != 200 {
			e.t.Fatalf("consent: %d %v", c, body)
		}
		loc, _ = url.Parse(body["redirect_to"].(string))
	}
	q := loc.Query()
	if q.Get("state") != "xyz" || q.Get("iss") != e.srv.URL || q.Get("code") == "" {
		e.t.Fatalf("answer to the program: %s", loc)
	}
	return q.Get("code")
}

func (e *env) exchange(clientID, code, verifier, redirect string, basic ...string) (int, map[string]any) {
	e.t.Helper()
	f := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier},
		"redirect_uri": {redirect}, "resource": {e.mcp}}
	if len(basic) == 0 {
		f.Set("client_id", clientID)
	}
	st, body, _ := e.post("/api/auth/oauth2/token", f, basic...)
	return st, body
}

func signUp(t *testing.T, b *browser) {
	t.Helper()
	if code, body, _ := b.do("POST", "/api/auth/sign-up", map[string]string{"email": "anna@example.com", "password": pass}); code != 201 {
		t.Fatalf("sign-up: %d %v", code, body)
	}
}

// TestFlow goes through the whole authorization code flow with a real
// browser, a program and a protected resource, on every database.
func TestFlow(t *testing.T) {
	for name, open := range stores {
		t.Run(name, func(t *testing.T) { flow(t, open(t)) })
	}
}

func flow(t *testing.T, db ablage.Store) {
	e := setup(t, db, nil)

	// Programs find the endpoints in the metadata.
	resp, err := http.Get(e.srv.URL + "/.well-known/oauth-authorization-server")
	if err != nil {
		t.Fatal(err)
	}
	var meta map[string]any
	json.NewDecoder(resp.Body).Decode(&meta)
	resp.Body.Close()
	if meta["issuer"] != e.srv.URL || meta["token_endpoint"] != e.srv.URL+"/api/auth/oauth2/token" ||
		meta["client_id_metadata_document_supported"] != true || meta["registration_endpoint"] != nil ||
		resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("metadata: %v", meta)
	}

	client, _, err := e.oa.RegisterClient(ctx, oauthserver.NewClient{Name: "Inspector", RedirectURIs: []string{"http://127.0.0.1/callback"}})
	if err != nil {
		t.Fatal(err)
	}
	redirect := "http://127.0.0.1:53682/callback" // any port on the own computer
	b := e.browser()
	verifier, challenge := pkce()

	// Not signed in: off to the sign-in page, which sends the person back.
	code, _, h := b.do("GET", authorizeURL(client.ID, redirect, challenge, "projects:read", e.mcp, "xyz"), nil)
	loc := location(t, code, h)
	returnTo := loc.Query().Get("return_to")
	if loc.Path != "/sign-in" || !strings.HasPrefix(returnTo, "/api/auth/oauth2/authorize?") {
		t.Fatalf("sign-in redirect: %s", loc)
	}
	signUp(t, b)

	// The consent page reads the request and answers it.
	code, _, h = b.do("GET", returnTo, nil)
	loc = location(t, code, h)
	if loc.Path != "/consent" {
		t.Fatalf("consent redirect: %s", loc)
	}
	reqID := loc.Query().Get("request")
	st, req, _ := b.do("GET", "/api/auth/oauth2/request?id="+url.QueryEscape(reqID), nil)
	if st != 200 || req["client"].(map[string]any)["client_name"] != "Inspector" ||
		req["scopes"].([]any)[0].(map[string]any)["description"] != "See your projects" || req["resource"] != e.mcp {
		t.Fatalf("request: %d %v", st, req)
	}
	if st, _, _ := e.browser().do("GET", "/api/auth/oauth2/request?id="+url.QueryEscape(reqID), nil); st != 401 {
		t.Fatalf("request without session: %d", st)
	}
	st, dec, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": reqID, "accept": true})
	if st != 200 {
		t.Fatalf("consent: %d %v", st, dec)
	}
	back, _ := url.Parse(dec["redirect_to"].(string))
	if back.Host != "127.0.0.1:53682" || back.Query().Get("state") != "xyz" || back.Query().Get("iss") != e.srv.URL {
		t.Fatalf("back to the program: %s", back)
	}
	authCode := back.Query().Get("code")
	if st, _, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": reqID, "accept": true}); st != 404 {
		t.Fatalf("consent twice: %d", st)
	}

	// The program exchanges the code, from another site, without cookies.
	if st, body := e.exchange(client.ID, authCode, "wrong-"+verifier, redirect); st != 400 || body["error"] != "invalid_grant" {
		t.Fatalf("wrong verifier: %d %v", st, body)
	}
	// The failed attempt used the code up.
	verifier, challenge = pkce()
	authCode = e.authorize(b, client.ID, redirect, challenge, "projects:read", false) // remembered: no consent page
	st, tok := e.exchange(client.ID, authCode, verifier, redirect)
	if st != 200 || tok["token_type"] != "Bearer" || tok["scope"] != "projects:read" || tok["expires_in"] != float64(3600) {
		t.Fatalf("token: %d %v", st, tok)
	}
	access, refresh := tok["access_token"].(string), tok["refresh_token"].(string)

	// The resource accepts the token, and only it.
	if st, body, _ := e.callMCP(access); st != 200 || body["email"] != "anna@example.com" || body["client"] != client.ID {
		t.Fatalf("mcp: %d %v", st, body)
	}
	st, _, h = e.callMCP("")
	if st != 401 || !strings.Contains(h.Get("WWW-Authenticate"), `resource_metadata="`+e.srv.URL+`/.well-known/oauth-protected-resource/mcp"`) {
		t.Fatalf("mcp without token: %d %v", st, h)
	}
	if acc, err := e.oa.Verify(ctx, access, ""); err == nil {
		t.Fatalf("token accepted for another resource: %v", acc)
	}
	if _, err := e.oa.Verify(ctx, access, strings.ToUpper(e.srv.URL[:8])+e.srv.URL[8:]+"/mcp"); err != nil {
		t.Fatalf("resource not compared canonically: %v", err)
	}

	// Using a code twice revokes what it gave.
	if st, body := e.exchange(client.ID, authCode, verifier, redirect); st != 400 || body["error"] != "invalid_grant" {
		t.Fatalf("code twice: %d %v", st, body)
	}
	if st, _, h := e.callMCP(access); st != 401 || !strings.Contains(h.Get("WWW-Authenticate"), `error="invalid_token"`) {
		t.Fatalf("token after code reuse: %d", st)
	}

	// Refresh tokens rotate; an old one ends the grant.
	verifier, challenge = pkce()
	_, tok = e.exchange(client.ID, e.authorize(b, client.ID, redirect, challenge, "projects:read", false), verifier, redirect)
	access, refresh = tok["access_token"].(string), tok["refresh_token"].(string)
	e.clk.add(2 * time.Hour)
	if st, _, _ := e.callMCP(access); st != 401 {
		t.Fatalf("expired access token: %d", st)
	}
	st, tok2, _ := e.post("/api/auth/oauth2/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {client.ID}})
	if st != 200 || tok2["refresh_token"] == refresh {
		t.Fatalf("refresh: %d %v", st, tok2)
	}
	if st, _, _ := e.callMCP(tok2["access_token"].(string)); st != 200 {
		t.Fatalf("mcp after refresh: %d", st)
	}
	st, body, _ := e.post("/api/auth/oauth2/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {client.ID}})
	if st != 400 || body["error"] != "invalid_grant" {
		t.Fatalf("old refresh token: %d %v", st, body)
	}
	if st, _, _ := e.callMCP(tok2["access_token"].(string)); st != 401 {
		t.Fatalf("grant after refresh token reuse: %d", st)
	}

	// Asking for more scopes asks the person again; then a missing scope
	// at the resource is 403.
	verifier, challenge = pkce()
	authCode = e.authorize(b, client.ID, redirect, challenge, "projects:write", true)
	_, tok = e.exchange(client.ID, authCode, verifier, redirect)
	st, _, h = e.callMCP(tok["access_token"].(string))
	if st != 403 || !strings.Contains(h.Get("WWW-Authenticate"), `error="insufficient_scope"`) || !strings.Contains(h.Get("WWW-Authenticate"), `scope="projects:read"`) {
		t.Fatalf("missing scope: %d %v", st, h)
	}

	// Revocation by the program.
	if st, _, _ := e.post("/api/auth/oauth2/revoke", url.Values{"token": {tok["refresh_token"].(string)}, "client_id": {client.ID}}); st != 200 {
		t.Fatalf("revoke: %d", st)
	}
	if _, err := e.oa.Verify(ctx, tok["access_token"].(string), e.mcp); err == nil {
		t.Fatal("access token works after its refresh token was revoked")
	}

	// The person sees and withdraws the access.
	verifier, challenge = pkce()
	_, tok = e.exchange(client.ID, e.authorize(b, client.ID, redirect, challenge, "projects:read", false), verifier, redirect)
	st, list, _ := b.do("GET", "/api/auth/oauth2/consents", nil)
	if st != 200 || len(list["consents"].([]any)) != 1 {
		t.Fatalf("consents: %d %v", st, list)
	}
	if got := list["consents"].([]any)[0].(map[string]any)["scopes"]; len(got.([]any)) != 2 {
		t.Fatalf("remembered scopes: %v", got)
	}
	if st, _, _ := b.do("POST", "/api/auth/oauth2/consents/revoke", map[string]string{"client_id": client.ID}); st != 204 {
		t.Fatalf("revoke consent: %d", st)
	}
	if st, _, _ := e.callMCP(tok["access_token"].(string)); st != 401 {
		t.Fatalf("token after withdrawing consent: %d", st)
	}
	code, _, h = b.do("GET", authorizeURL(client.ID, redirect, challenge, "projects:read", e.mcp, "xyz"), nil)
	if loc := location(t, code, h); loc.Path != "/consent" {
		t.Fatalf("asked again after withdrawing: %s", loc)
	}

	// Cleaning up removes expired rows.
	e.clk.add(31 * 24 * time.Hour)
	if err := e.a.DeleteExpired(ctx); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{oauthserver.TableTokens, oauthserver.TableCodes, oauthserver.TableRequests} {
		if n, _ := db.Count(ctx, table, ablage.Cond{}); n != 0 {
			t.Errorf("%s: %d rows after DeleteExpired", table, n)
		}
	}
}

// Errors before the program's address is known go to the consent page;
// after it, back to the program.
func TestAuthorizeErrors(t *testing.T) {
	e := setup(t, memstore.New(), nil)
	client, _, _ := e.oa.RegisterClient(ctx, oauthserver.NewClient{Name: "P", RedirectURIs: []string{"https://program.example/cb"}})
	b := e.browser()
	signUp(t, b)
	_, challenge := pkce()

	for name, tc := range map[string]struct {
		url      string
		consent  bool
		errorStr string
	}{
		"unknown client":       {authorizeURL("nope", "https://program.example/cb", challenge, "", "", "s"), true, "invalid_client"},
		"other redirect":       {authorizeURL(client.ID, "https://evil.example/cb", challenge, "", "", "s"), true, "invalid_request"},
		"no pkce":              {authorizeURL(client.ID, "https://program.example/cb", "", "", "", "s"), false, "invalid_request"},
		"unknown scope":        {authorizeURL(client.ID, "https://program.example/cb", challenge, "admin", "", "s"), false, "invalid_scope"},
		"unknown resource":     {authorizeURL(client.ID, "https://program.example/cb", challenge, "", "https://other.example/mcp", "s"), false, "invalid_target"},
		"token response type":  {strings.Replace(authorizeURL(client.ID, "https://program.example/cb", challenge, "", "", "s"), "response_type=code", "response_type=token", 1), false, "unsupported_response_type"},
		"prompt none, consent": {authorizeURL(client.ID, "https://program.example/cb", challenge, "", "", "s") + "&prompt=none", false, "consent_required"},
	} {
		code, _, h := b.do("GET", tc.url, nil)
		loc := location(t, code, h)
		if tc.consent != (loc.Path == "/consent") || loc.Query().Get("error") != tc.errorStr {
			t.Errorf("%s: %s", name, loc)
		}
		if !tc.consent && (loc.Host != "program.example" || loc.Query().Get("iss") != e.srv.URL || loc.Query().Get("state") != "s") {
			t.Errorf("%s: answer to the program: %s", name, loc)
		}
	}

	// Saying no.
	code, _, h := b.do("GET", authorizeURL(client.ID, "https://program.example/cb", challenge, "", "", "s"), nil)
	req := location(t, code, h).Query().Get("request")
	_, body, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": req, "accept": false})
	if u, _ := url.Parse(body["redirect_to"].(string)); u.Query().Get("error") != "access_denied" {
		t.Fatalf("denied: %v", body)
	}
	// Changing requests from other sites are refused, as everywhere.
	evil := &browser{t: t, c: b.c, base: e.srv.URL}
	reqEvil, _ := http.NewRequest("POST", e.srv.URL+"/api/auth/oauth2/consent", strings.NewReader(`{"request":"x","accept":true}`))
	reqEvil.Header.Set("Origin", "https://evil.example")
	reqEvil.Header.Set("Content-Type", "application/json")
	if resp, err := evil.c.Do(reqEvil); err != nil || resp.StatusCode != 403 {
		t.Fatalf("cross-site consent: %v %v", resp.StatusCode, err)
	}
}

// Confidential clients authenticate; introspection is for them only.
func TestConfidentialClient(t *testing.T) {
	e := setup(t, memstore.New(), nil)
	client, secret, err := e.oa.RegisterClient(ctx, oauthserver.NewClient{Name: "Server", RedirectURIs: []string{"https://server.example/cb"}, Confidential: true})
	if err != nil || secret == "" {
		t.Fatal(err)
	}
	b := e.browser()
	signUp(t, b)
	verifier, challenge := pkce()
	authCode := e.authorize(b, client.ID, "https://server.example/cb", challenge, "projects:read", true)
	if st, body := e.exchange(client.ID, authCode, verifier, "https://server.example/cb"); st != 401 || body["error"] != "invalid_client" {
		t.Fatalf("without secret: %d %v", st, body)
	}
	verifier, challenge = pkce()
	authCode = e.authorize(b, client.ID, "https://server.example/cb", challenge, "projects:read", false)
	st, tok := e.exchange(client.ID, authCode, verifier, "https://server.example/cb", client.ID, secret)
	if st != 200 {
		t.Fatalf("with secret: %d %v", st, tok)
	}
	st, info, _ := e.post("/api/auth/oauth2/introspect", url.Values{"token": {tok["access_token"].(string)}}, client.ID, secret)
	if st != 200 || info["active"] != true || info["aud"] != e.mcp || info["scope"] != "projects:read" {
		t.Fatalf("introspect: %d %v", st, info)
	}
	if st, info, _ := e.post("/api/auth/oauth2/introspect", url.Values{"token": {"nope"}}, client.ID, secret); st != 200 || info["active"] != false {
		t.Fatalf("introspect unknown: %d %v", st, info)
	}
	if st, _, _ := e.post("/api/auth/oauth2/introspect", url.Values{"token": {tok["access_token"].(string)}}, client.ID, "wrong"); st != 401 {
		t.Fatalf("introspect with wrong secret: %d", st)
	}
}

// A client identified by the address of its metadata document.
func TestClientMetadataDocument(t *testing.T) {
	e := setup(t, memstore.New(), nil)
	id := e.docs.URL + "/client.json"
	e.doc.Store(`{"client_id":"` + id + `","client_name":"Claude","redirect_uris":["http://localhost/callback"],"token_endpoint_auth_method":"none","grant_types":["authorization_code","refresh_token"],"response_types":["code"]}`)
	b := e.browser()
	signUp(t, b)
	verifier, challenge := pkce()
	code, _, h := b.do("GET", authorizeURL(id, "http://localhost:3000/callback", challenge, "projects:read", e.mcp, "xyz"), nil)
	loc := location(t, code, h)
	_, req, _ := b.do("GET", "/api/auth/oauth2/request?id="+url.QueryEscape(loc.Query().Get("request")), nil)
	if c := req["client"].(map[string]any); c["client_name"] != "Claude" || c["kind"] != "metadata" {
		t.Fatalf("request: %v", req)
	}
	_, dec, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": loc.Query().Get("request"), "accept": true})
	back, _ := url.Parse(dec["redirect_to"].(string))
	if st, tok := e.exchange(id, back.Query().Get("code"), verifier, "http://localhost:3000/callback"); st != 200 {
		t.Fatalf("token: %d %v", st, tok)
	}

	// A document naming another client, or carrying a secret, is refused.
	e.clk.add(2 * time.Hour) // past the cache
	e.doc.Store(`{"client_id":"https://other.example/client.json","redirect_uris":["http://localhost/callback"]}`)
	code, _, h = b.do("GET", authorizeURL(id, "http://localhost:3000/callback", challenge, "", "", "xyz"), nil)
	if loc := location(t, code, h); loc.Path != "/consent" || loc.Query().Get("error") != "invalid_client" {
		t.Fatalf("wrong client_id: %s", loc)
	}
	e.doc.Store(`{"client_id":"` + id + `","redirect_uris":["http://localhost/callback"],"token_endpoint_auth_method":"client_secret_basic"}`)
	code, _, h = b.do("GET", authorizeURL(id, "http://localhost:3000/callback", challenge, "", "", "xyz"), nil)
	if loc := location(t, code, h); loc.Query().Get("error") != "invalid_client" {
		t.Fatalf("secret method: %s", loc)
	}
}

// By default, documents are not fetched from private or local addresses.
func TestMetadataDocumentPrivateAddress(t *testing.T) {
	e := setup(t, memstore.New(), func(o *oauthserver.Options) { o.HTTPClient = nil })
	id := e.docs.URL + "/client.json" // https://127.0.0.1:…
	e.doc.Store(`{"client_id":"` + id + `","redirect_uris":["http://localhost/callback"]}`)
	b := e.browser()
	signUp(t, b)
	_, challenge := pkce()
	code, _, h := b.do("GET", authorizeURL(id, "http://localhost/callback", challenge, "", "", "s"), nil)
	if loc := location(t, code, h); loc.Query().Get("error") != "invalid_client" {
		t.Fatalf("local address: %s", loc)
	}
}

func TestDynamicRegistration(t *testing.T) {
	off := setup(t, memstore.New(), nil)
	if st, _, _ := off.postJSON("/api/auth/oauth2/register", `{"redirect_uris":["http://localhost/cb"]}`); st != 404 {
		t.Fatalf("registration when off: %d", st)
	}
	e := setup(t, memstore.New(), func(o *oauthserver.Options) { o.AllowRegistration = true })
	st, body, h := e.postJSON("/api/auth/oauth2/register", `{"redirect_uris":["http://localhost/cb"],"client_name":"Cursor","token_endpoint_auth_method":"none","software_id":"x"}`)
	if st != 201 || body["client_id"] == "" || body["client_secret"] != nil || h.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("register: %d %v", st, body)
	}
	if st, body, _ := e.postJSON("/api/auth/oauth2/register", `{"redirect_uris":["http://evil.example/cb"]}`); st != 400 || body["error"] != "invalid_redirect_uri" {
		t.Fatalf("http redirect: %d %v", st, body)
	}
	st, body, _ = e.postJSON("/api/auth/oauth2/register", `{"redirect_uris":["https://server.example/cb"],"client_name":"Server"}`)
	if st != 201 || body["client_secret"] == nil || body["token_endpoint_auth_method"] != "client_secret_basic" {
		t.Fatalf("confidential: %d %v", st, body)
	}
	// Preflight from a page of another origin.
	req, _ := http.NewRequest("OPTIONS", e.srv.URL+"/api/auth/oauth2/token", nil)
	req.Header.Set("Origin", "https://inspector.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 204 || resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("preflight: %v %v", resp.StatusCode, err)
	}
}

func (e *env) postJSON(path, body string) (int, map[string]any, http.Header) {
	e.t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://program.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out, resp.Header
}

// Deleting a user or a client removes the rows that belong to it.
func TestDeleteCascades(t *testing.T) {
	e := setup(t, memstore.New(), nil)
	client, _, _ := e.oa.RegisterClient(ctx, oauthserver.NewClient{Name: "P", RedirectURIs: []string{"https://program.example/cb"}})
	b := e.browser()
	signUp(t, b)
	verifier, challenge := pkce()
	e.exchange(client.ID, e.authorize(b, client.ID, "https://program.example/cb", challenge, "", true), verifier, "https://program.example/cb")
	if n, _ := e.store.Count(ctx, oauthserver.TableTokens, ablage.Cond{}); n != 2 {
		t.Fatalf("tokens: %d", n)
	}
	if err := e.oa.DeleteClient(ctx, client.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{oauthserver.TableTokens, oauthserver.TableConsents, oauthserver.TableCodes} {
		if n, _ := e.store.Count(ctx, table, ablage.Cond{}); n != 0 {
			t.Errorf("%s: %d rows after deleting the client", table, n)
		}
	}
}
