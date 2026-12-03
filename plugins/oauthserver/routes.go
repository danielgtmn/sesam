package oauthserver

import (
	"net/http"
	"net/url"
	"slices"

	"github.com/ownlabs-dev/sesam/v2"
)

// Routes registers the endpoints under Config.BasePath:
//
//	GET  /oauth2/authorize          start of the flow (browser)
//	POST /oauth2/token              codes and refresh tokens for tokens     public
//	POST /oauth2/revoke             RFC 7009                                public
//	POST /oauth2/introspect         RFC 7662, confidential clients           public
//	POST /oauth2/register           RFC 7591, if Options.AllowRegistration   public
//	GET  /oauth2/request?id=        the consent page's request               signed in
//	POST /oauth2/consent            {request, accept} -> {redirect_to}        signed in
//	GET  /oauth2/consents           programs the person gave access          signed in
//	POST /oauth2/consents/revoke    {client_id}                        204   signed in
//
// Public endpoints take no cookie and may be called from any site. The
// metadata document lives outside BasePath; see Metadata.
func (p *Plugin) Routes(r *sesam.Router) {
	r.Handle("GET", "/oauth2/authorize", p.handleAuthorize)
	r.HandlePublic("POST", "/oauth2/token", p.handleToken)
	r.HandlePublic("POST", "/oauth2/revoke", p.handleRevoke)
	r.HandlePublic("POST", "/oauth2/introspect", p.handleIntrospect)
	r.HandlePublic("POST", "/oauth2/register", p.handleRegister)
	r.Handle("GET", "/oauth2/request", p.handleRequest)
	r.Handle("POST", "/oauth2/consent", p.handleConsent)
	r.Handle("GET", "/oauth2/consents", p.handleConsents)
	r.Handle("POST", "/oauth2/consents/revoke", p.handleRevokeConsent)
}

func (p *Plugin) endpoint(path string) string {
	cfg := p.a.Config()
	u, _ := url.Parse(cfg.BaseURL)
	u.Path = cfg.BasePath + path
	return u.String()
}

// MetadataPath is where Metadata must be mounted, from the root of the
// site: "/.well-known/oauth-authorization-server" followed by the path of
// the issuer, if it has one (RFC 8414, 3.1).
func (p *Plugin) MetadataPath() string {
	u, _ := url.Parse(p.o.Issuer)
	return "/.well-known/oauth-authorization-server" + u.Path
}

// Metadata serves the authorization server metadata (RFC 8414), which
// programs read to find the endpoints. Mount it at MetadataPath:
//
//	mux.Handle("GET "+oa.MetadataPath(), oa.Metadata())
func (p *Plugin) Metadata() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sesam.AllowAnyOrigin(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		sesam.WriteJSON(w, http.StatusOK, p.MetadataDocument())
	})
}

// MetadataDocument returns the authorization server metadata.
func (p *Plugin) MetadataDocument() map[string]any {
	scopes := []string{}
	for s := range p.o.Scopes {
		scopes = append(scopes, s)
	}
	slices.Sort(scopes)
	scopes = append(scopes, OfflineAccess)
	auth := []string{"none", "client_secret_basic", "client_secret_post"}
	m := map[string]any{
		"issuer":                                         p.o.Issuer,
		"authorization_endpoint":                         p.endpoint("/oauth2/authorize"),
		"token_endpoint":                                 p.endpoint("/oauth2/token"),
		"revocation_endpoint":                            p.endpoint("/oauth2/revoke"),
		"introspection_endpoint":                         p.endpoint("/oauth2/introspect"),
		"scopes_supported":                               scopes,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          auth,
		"revocation_endpoint_auth_methods_supported":     auth,
		"introspection_endpoint_auth_methods_supported":  []string{"client_secret_basic", "client_secret_post"},
		"authorization_response_iss_parameter_supported": true,
		"client_id_metadata_document_supported":          !p.o.DisableClientMetadataDocuments,
	}
	if p.o.AllowRegistration {
		m["registration_endpoint"] = p.endpoint("/oauth2/register")
	}
	return m
}

func (p *Plugin) handleRequest(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	req, err := p.PendingRequest(r.Context(), u.ID, r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, req)
	return nil
}

func (p *Plugin) handleConsent(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	var in struct {
		Request string `json:"request"`
		Accept  bool   `json:"accept"`
	}
	if err := sesam.ReadJSON(r, &in); err != nil {
		return err
	}
	to, err := p.Decide(r.Context(), u.ID, in.Request, in.Accept)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, map[string]string{"redirect_to": to})
	return nil
}

func (p *Plugin) handleConsents(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	list, err := p.Consents(r.Context(), u.ID)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, map[string]any{"consents": list})
	return nil
}

func (p *Plugin) handleRevokeConsent(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	var in struct {
		ClientID string `json:"client_id"`
	}
	if err := sesam.ReadJSON(r, &in); err != nil {
		return err
	}
	if err := p.RevokeConsent(r.Context(), u.ID, in.ClientID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
