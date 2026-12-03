package oauthserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/ownlabs-dev/ablage"

	"github.com/ownlabs-dev/sesam/v2"
)

// Kinds of clients.
const (
	// KindRegistered: registered by the app with RegisterClient.
	KindRegistered = "registered"
	// KindDynamic: registered itself through POST /oauth2/register.
	KindDynamic = "dynamic"
	// KindMetadata: the client id is the address of its metadata document.
	KindMetadata = "metadata"
)

// Client is a program that may ask for access.
type Client struct {
	ID           string    `json:"client_id"`
	Name         string    `json:"client_name"`
	URI          string    `json:"client_uri,omitempty"`
	LogoURI      string    `json:"logo_uri,omitempty"`
	RedirectURIs []string  `json:"redirect_uris"`
	Confidential bool      `json:"confidential"`
	Kind         string    `json:"kind"`
	SkipConsent  bool      `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

func (r clientRow) client() Client {
	return Client{
		ID: r.ID, Name: r.Name, URI: r.URI, LogoURI: r.LogoURI, RedirectURIs: r.RedirectURIs,
		Confidential: r.SecretHash != nil, Kind: r.Kind, SkipConsent: r.SkipConsent, CreatedAt: r.CreatedAt,
	}
}

// NewClient is the input for RegisterClient.
type NewClient struct {
	Name         string
	URI          string
	LogoURI      string
	RedirectURIs []string
	// Confidential clients get a secret and must send it to the token
	// endpoint; programs that cannot keep a secret (apps on a device,
	// pages) are public.
	Confidential bool
	// SkipConsent issues codes without asking the person, for the app's
	// own programs.
	SkipConsent bool
}

// RegisterClient adds a client. For confidential clients it returns the
// secret, shown only here.
func (p *Plugin) RegisterClient(ctx context.Context, nc NewClient) (Client, string, error) {
	return p.register(ctx, nc, KindRegistered)
}

func (p *Plugin) register(ctx context.Context, nc NewClient, kind string) (Client, string, error) {
	name := strings.TrimSpace(nc.Name)
	if name == "" || len(name) > 200 {
		return Client{}, "", sesam.InvalidInput("A program needs a name of at most 200 characters.")
	}
	if err := checkRedirectURIs(nc.RedirectURIs); err != nil {
		return Client{}, "", err
	}
	if err := checkOptionalURL(nc.URI); err != nil {
		return Client{}, "", err
	}
	if err := checkOptionalURL(nc.LogoURI); err != nil {
		return Client{}, "", err
	}
	t := now(p)
	r := clientRow{
		ID: sesam.NewID(), Name: name, URI: nc.URI, LogoURI: nc.LogoURI, RedirectURIs: nc.RedirectURIs,
		SkipConsent: nc.SkipConsent, Kind: kind, CreatedAt: t, UpdatedAt: t,
	}
	secret := ""
	if nc.Confidential {
		secret = sesam.NewToken()
		h := sesam.HashToken(secret)
		r.SecretHash = &h
	}
	if err := p.clients.Create(ctx, &r); err != nil {
		return Client{}, "", err
	}
	return r.client(), secret, nil
}

// Client returns a client registered by the app or by itself, or a
// metadata-document client fetched before.
func (p *Plugin) Client(ctx context.Context, id string) (Client, error) {
	r, err := p.clients.Get(ctx, id)
	if errors.Is(err, ablage.ErrNotFound) {
		return Client{}, sesam.ErrNotFound
	}
	return r.client(), err
}

// Clients lists the clients, newest first.
func (p *Plugin) Clients(ctx context.Context) ([]Client, error) {
	rows, err := p.clients.Find(ctx, ablage.Query{OrderBy: []ablage.Order{ablage.Desc("created_at")}})
	if err != nil {
		return nil, err
	}
	out := make([]Client, len(rows))
	for i, r := range rows {
		out[i] = r.client()
	}
	return out, nil
}

// DeleteClient removes a client with its codes, tokens and consents.
func (p *Plugin) DeleteClient(ctx context.Context, id string) error {
	err := p.clients.Delete(ctx, id)
	if errors.Is(err, ablage.ErrNotFound) {
		return sesam.ErrNotFound
	}
	return err
}

// lookupClient finds the client of a client_id, fetching its metadata
// document if the id is one.
func (p *Plugin) lookupClient(ctx context.Context, id string) (clientRow, error) {
	if id == "" || len(id) > 2048 {
		return clientRow{}, errInvalidClient("The program is not known.")
	}
	if strings.HasPrefix(id, "https://") {
		if p.o.DisableClientMetadataDocuments {
			return clientRow{}, errInvalidClient("Programs identified by an address are not accepted here.")
		}
		return p.metadataClient(ctx, id)
	}
	r, err := p.clients.Get(ctx, id)
	if errors.Is(err, ablage.ErrNotFound) {
		return clientRow{}, errInvalidClient("The program is not known.")
	}
	return r, err
}

// authenticateClient finds the client of a token, revocation or
// introspection request and checks its secret (HTTP Basic or form
// fields). Public clients send only their id.
func (p *Plugin) authenticateClient(r *http.Request) (clientRow, error) {
	id, secret, basic := r.BasicAuth()
	if basic {
		// RFC 6749, 2.3.1: both are form-encoded inside Basic.
		id, _ = url.QueryUnescape(id)
		secret, _ = url.QueryUnescape(secret)
	} else {
		id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}
	c, err := p.lookupClient(r.Context(), id)
	if err != nil {
		return clientRow{}, err
	}
	if c.SecretHash == nil {
		return c, nil
	}
	if secret == "" {
		return clientRow{}, errInvalidClient("The program did not authenticate.")
	}
	key := "oauth:secret:" + c.ID
	if err := p.a.Limit(r.Context(), key, 10, 15*time.Minute); err != nil {
		return clientRow{}, err
	}
	if subtle.ConstantTimeCompare([]byte(sesam.HashToken(secret)), []byte(*c.SecretHash)) != 1 {
		return clientRow{}, errInvalidClient("The program did not authenticate.")
	}
	return c, p.a.ResetLimit(r.Context(), key)
}

// Client ID Metadata Documents
// (draft-ietf-oauth-client-id-metadata-document): the client id is an
// https address; the document there describes the client.

const maxMetadataDocument = 5 << 10

func (p *Plugin) metadataClient(ctx context.Context, id string) (clientRow, error) {
	if err := checkMetadataURL(id); err != nil {
		return clientRow{}, err
	}
	cached, err := p.clients.Get(ctx, id)
	if err == nil && cached.Kind == KindMetadata && p.a.Now().Before(cached.UpdatedAt.Add(p.o.MetadataDocumentTTL)) {
		return cached, nil
	}
	if err != nil && !errors.Is(err, ablage.ErrNotFound) {
		return clientRow{}, err
	}
	doc, err := p.fetchMetadata(ctx, id)
	if err != nil {
		return clientRow{}, err
	}
	t := now(p)
	r := clientRow{
		ID: id, Name: doc.ClientName, URI: doc.ClientURI, LogoURI: doc.LogoURI, RedirectURIs: doc.RedirectURIs,
		Kind: KindMetadata, CreatedAt: t, UpdatedAt: t,
	}
	if cached.ID != "" {
		r.CreatedAt = cached.CreatedAt
	}
	if r.Name == "" {
		u, _ := url.Parse(id)
		r.Name = u.Host
	}
	return r, p.clients.Upsert(ctx, &r)
}

type metadataDocument struct {
	ClientID                string   `json:"client_id"`
	ClientName              string   `json:"client_name"`
	ClientURI               string   `json:"client_uri"`
	LogoURI                 string   `json:"logo_uri"`
	RedirectURIs            []string `json:"redirect_uris"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	ClientSecret            string   `json:"client_secret"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
}

func (p *Plugin) fetchMetadata(ctx context.Context, id string) (metadataDocument, error) {
	fail := errInvalidClient("The program's description could not be loaded.")
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, id, nil)
	if err != nil {
		return metadataDocument{}, fail
	}
	req.Header.Set("Accept", "application/json")
	resp, err := p.fetch.Do(req)
	if err != nil {
		return metadataDocument{}, fail
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return metadataDocument{}, fail
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataDocument+1))
	if err != nil || len(body) > maxMetadataDocument {
		return metadataDocument{}, fail
	}
	var doc metadataDocument
	if json.Unmarshal(body, &doc) != nil || doc.ClientID != id {
		return metadataDocument{}, fail
	}
	// Anyone can publish a document, so it cannot hold a secret.
	if doc.ClientSecret != "" || (doc.TokenEndpointAuthMethod != "" && doc.TokenEndpointAuthMethod != "none") {
		return metadataDocument{}, fail
	}
	if !grantTypesOK(doc.GrantTypes) || !responseTypesOK(doc.ResponseTypes) {
		return metadataDocument{}, fail
	}
	if len(doc.ClientName) > 200 || checkRedirectURIs(doc.RedirectURIs) != nil ||
		checkOptionalURL(doc.ClientURI) != nil || checkOptionalURL(doc.LogoURI) != nil {
		return metadataDocument{}, fail
	}
	return doc, nil
}

// checkMetadataURL: https, a path, no fragment, query, credentials or dot
// segments.
func checkMetadataURL(id string) error {
	u, err := url.Parse(id)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" ||
		u.Path == "" || u.Path == "/" {
		return errInvalidClient("The program's address is not valid.")
	}
	for _, seg := range strings.Split(u.Path, "/") {
		if seg == "." || seg == ".." {
			return errInvalidClient("The program's address is not valid.")
		}
	}
	return nil
}

// safeHTTPClient fetches documents from public addresses only, so a
// client id cannot make the server reach into the app's own network.
func safeHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip == nil || !publicIP(ip) {
				return fmt.Errorf("oauthserver: refusing to fetch from %s", host)
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			Proxy:                  nil,
			DialContext:            dialer.DialContext,
			TLSHandshakeTimeout:    5 * time.Second,
			ResponseHeaderTimeout:  5 * time.Second,
			MaxResponseHeaderBytes: 16 << 10,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var sharedAddressSpace = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

func publicIP(ip net.IP) bool {
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || sharedAddressSpace.Contains(ip))
}

// Redirect addresses.

// checkRedirectURIs accepts https addresses, http on the own computer
// (programs on a device listen there, RFC 8252), and private schemes like
// com.example.app:/callback.
func checkRedirectURIs(uris []string) error {
	if len(uris) == 0 || len(uris) > 20 {
		return sesam.InvalidInput("A program needs between 1 and 20 return addresses.")
	}
	for _, s := range uris {
		if !validRedirectURI(s) {
			return sesam.InvalidInput("The return address %q cannot be used.", s)
		}
	}
	return nil
}

func validRedirectURI(s string) bool {
	if len(s) > 2048 {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Fragment != "" || u.User != nil || !u.IsAbs() {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Host != ""
	case "http":
		return isLoopback(u.Hostname())
	}
	// Private-use schemes are reverse domain names (RFC 8252, 7.1).
	return strings.Contains(u.Scheme, ".")
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// matchRedirect compares exactly, except that for http on the own
// computer any port is accepted (RFC 8252, 7.3): programs pick a free one.
func matchRedirect(registered []string, given string) bool {
	if contains(registered, given) {
		return true
	}
	g, err := url.Parse(given)
	if err != nil || g.Scheme != "http" || !isLoopback(g.Hostname()) {
		return false
	}
	for _, s := range registered {
		r, err := url.Parse(s)
		if err == nil && r.Scheme == "http" && r.Hostname() == g.Hostname() && r.Path == g.Path && r.RawQuery == g.RawQuery {
			return true
		}
	}
	return false
}

func checkOptionalURL(s string) error {
	if s == "" {
		return nil
	}
	u, err := url.Parse(s)
	if err != nil || len(s) > 2048 || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return sesam.InvalidInput("The address %q cannot be used.", s)
	}
	return nil
}

func grantTypesOK(gs []string) bool {
	for _, g := range gs {
		if g != "authorization_code" && g != "refresh_token" {
			return false
		}
	}
	return true
}

func responseTypesOK(rs []string) bool {
	for _, r := range rs {
		if r != "code" {
			return false
		}
	}
	return true
}

// Dynamic Client Registration (RFC 7591).

type registration struct {
	RedirectURIs            []string `json:"redirect_uris"`
	ClientName              string   `json:"client_name"`
	ClientURI               string   `json:"client_uri"`
	LogoURI                 string   `json:"logo_uri"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	Scope                   string   `json:"scope"`
}

func (p *Plugin) handleRegister(w http.ResponseWriter, r *http.Request) error {
	if !p.o.AllowRegistration {
		return sesam.ErrNotFound
	}
	if ip := p.a.Meta(r).IP; ip != "" {
		if err := p.a.Limit(r.Context(), "oauth:register:"+ip, 20, time.Hour); err != nil {
			return err
		}
	}
	var in registration
	// Clients send many more fields than are used here; RFC 7591 says to
	// ignore them, so unknown fields are not refused.
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
		return writeRegistrationError(w, "invalid_client_metadata", "The request could not be read.")
	}
	method := in.TokenEndpointAuthMethod
	if method == "" {
		method = "client_secret_basic" // RFC 7591's default
	}
	if method != "none" && method != "client_secret_basic" && method != "client_secret_post" {
		return writeRegistrationError(w, "invalid_client_metadata", "Only none, client_secret_basic and client_secret_post are supported.")
	}
	if !grantTypesOK(in.GrantTypes) || !responseTypesOK(in.ResponseTypes) {
		return writeRegistrationError(w, "invalid_client_metadata", "Only the authorization code and refresh token grants are supported.")
	}
	if _, ok := p.parseScopes(in.Scope); !ok {
		return writeRegistrationError(w, "invalid_client_metadata", "A scope is not offered here.")
	}
	name := in.ClientName
	if name == "" {
		name = "Unnamed program"
	}
	c, secret, err := p.register(r.Context(), NewClient{
		Name: name, URI: in.ClientURI, LogoURI: in.LogoURI, RedirectURIs: in.RedirectURIs, Confidential: method != "none",
	}, KindDynamic)
	var se *sesam.Error
	if errors.As(err, &se) && se.Code == sesam.ErrInvalidInput.Code {
		code := "invalid_client_metadata"
		if strings.Contains(se.Message, "return address") {
			code = "invalid_redirect_uri"
		}
		return writeRegistrationError(w, code, se.Message)
	}
	if err != nil {
		return err
	}
	out := map[string]any{
		"client_id":                  c.ID,
		"client_id_issued_at":        c.CreatedAt.Unix(),
		"client_name":                c.Name,
		"redirect_uris":              c.RedirectURIs,
		"token_endpoint_auth_method": method,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
	}
	if c.URI != "" {
		out["client_uri"] = c.URI
	}
	if c.LogoURI != "" {
		out["logo_uri"] = c.LogoURI
	}
	if secret != "" {
		out["client_secret"] = secret
		out["client_secret_expires_at"] = 0
	}
	sesam.WriteJSON(w, http.StatusCreated, out)
	return nil
}

func writeRegistrationError(w http.ResponseWriter, code, desc string) error {
	sesam.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": code, "error_description": desc})
	return nil
}
