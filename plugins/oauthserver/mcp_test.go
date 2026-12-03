package oauthserver_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/ownlabs-dev/ablage/memstore"
)

func getJSON(t *testing.T, u string) (map[string]any, http.Header) {
	t.Helper()
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s: %d", u, resp.StatusCode)
	}
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.Header
}

// TestMCPDiscovery is what an MCP client does (MCP authorization,
// 2026-07-28), knowing nothing but the server's address: 401 →
// resource metadata → authorization server metadata → authorize with its
// client id metadata document, PKCE and resource → token → MCP request.
func TestMCPDiscovery(t *testing.T) {
	e := setup(t, memstore.New(), nil)

	// 1. A request without a token names the resource metadata.
	st, _, h := e.callMCP("")
	m := regexp.MustCompile(`resource_metadata="([^"]+)"`).FindStringSubmatch(h.Get("WWW-Authenticate"))
	if st != 401 || m == nil {
		t.Fatalf("challenge: %d %q", st, h.Get("WWW-Authenticate"))
	}
	if !regexp.MustCompile(`scope="projects:read"`).MatchString(h.Get("WWW-Authenticate")) {
		t.Errorf("challenge without scope: %q", h.Get("WWW-Authenticate"))
	}

	// 2. The resource metadata names the authorization server.
	prm, ph := getJSON(t, m[1])
	if prm["resource"] != e.mcp || prm["resource_name"] != "Projects" || ph.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("resource metadata: %v", prm)
	}
	issuer := prm["authorization_servers"].([]any)[0].(string)
	if sc := prm["scopes_supported"].([]any); len(sc) != 1 || sc[0] != "projects:read" {
		t.Fatalf("scopes_supported: %v", sc)
	}

	// 3. Its metadata, at the address RFC 8414 derives from the issuer.
	iu, _ := url.Parse(issuer)
	as, _ := getJSON(t, iu.Scheme+"://"+iu.Host+"/.well-known/oauth-authorization-server"+iu.Path)
	if as["issuer"] != issuer || as["client_id_metadata_document_supported"] != true ||
		as["authorization_response_iss_parameter_supported"] != true {
		t.Fatalf("authorization server metadata: %v", as)
	}
	cms := as["code_challenge_methods_supported"].([]any)
	if len(cms) != 1 || cms[0] != "S256" {
		t.Fatalf("PKCE methods: %v", cms)
	}

	// 4. The client identifies itself by its metadata document.
	clientID := e.docs.URL + "/client.json"
	e.doc.Store(`{"client_id":"` + clientID + `","client_name":"MCP client","redirect_uris":["http://127.0.0.1/callback"],"token_endpoint_auth_method":"none"}`)
	b := e.browser()
	signUp(t, b)
	verifier, challenge := pkce()
	authURL, _ := url.Parse(as["authorization_endpoint"].(string))
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {"http://127.0.0.1:8123/callback"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "scope": {"projects:read"},
		"resource": {prm["resource"].(string)}, "state": {"st"}}
	code, _, h := b.do("GET", authURL.Path+"?"+q.Encode(), nil)
	loc := location(t, code, h)
	_, dec, _ := b.do("POST", "/api/auth/oauth2/consent", map[string]any{"request": loc.Query().Get("request"), "accept": true})
	back, _ := url.Parse(dec["redirect_to"].(string))
	// RFC 9207: the client compares iss with the issuer it recorded.
	if back.Query().Get("iss") != issuer {
		t.Fatalf("iss %q, issuer %q", back.Query().Get("iss"), issuer)
	}

	// 5. Token at the advertised endpoint, with the same resource.
	tu, _ := url.Parse(as["token_endpoint"].(string))
	st, tok, _ := e.post(tu.Path, url.Values{"grant_type": {"authorization_code"}, "code": {back.Query().Get("code")},
		"code_verifier": {verifier}, "client_id": {clientID}, "redirect_uri": {"http://127.0.0.1:8123/callback"},
		"resource": {prm["resource"].(string)}})
	if st != 200 {
		t.Fatalf("token: %d %v", st, tok)
	}

	// 6. The MCP request goes through.
	if st, body, _ := e.callMCP(tok["access_token"].(string)); st != 200 || body["email"] != "anna@example.com" {
		t.Fatalf("mcp: %d %v", st, body)
	}
}

func TestResourceMetadataPath(t *testing.T) {
	e := setup(t, memstore.New(), nil)
	for in, want := range map[string]string{
		"https://app.example.com/mcp":        "/.well-known/oauth-protected-resource/mcp",
		"https://app.example.com":            "/.well-known/oauth-protected-resource",
		"https://app.example.com/":           "/.well-known/oauth-protected-resource",
		"https://app.example.com/server/mcp": "/.well-known/oauth-protected-resource/server/mcp",
	} {
		if got := e.oa.ResourceMetadataPath(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
