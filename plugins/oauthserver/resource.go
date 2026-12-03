package oauthserver

import (
	"net/http"
	"net/url"

	"github.com/ownlabs-dev/sesam/v2"
)

// Protected resources (RFC 9728), as MCP servers need them: a program that
// gets 401 from the resource reads the address of the resource's metadata
// document from WWW-Authenticate, finds this server there, and signs in.
//
//	mcp := oauthserver.ProtectOptions{Resource: "https://app.example.com/mcp", Scopes: []string{"tools"}}
//	mux.Handle("GET "+oa.ResourceMetadataPath(mcp.Resource), oa.ResourceMetadata(mcp))
//	mux.Handle("/mcp", oa.Protect(mcp)(mcpHandler))

const resourceWellKnown = "/.well-known/oauth-protected-resource"

// ResourceMetadataPath is where ResourceMetadata for resource must be
// mounted, from the root of the site: "/.well-known/oauth-protected-resource"
// followed by the resource's path (RFC 9728, 3.1), e.g.
// "/.well-known/oauth-protected-resource/mcp" for "https://app.example.com/mcp".
// Programs that do not find it there try "/.well-known/oauth-protected-resource"
// itself; with a single resource, mount it there too.
func (p *Plugin) ResourceMetadataPath(resource string) string {
	u, err := url.Parse(resource)
	if err != nil || u.Path == "/" {
		return resourceWellKnown
	}
	return resourceWellKnown + u.Path
}

// resourceMetadataURL is the full address of the resource's metadata.
func resourceMetadataURL(resource string) string {
	c, ok := canonicalResource(resource)
	if !ok {
		return ""
	}
	u, _ := url.Parse(c)
	u.Path = resourceWellKnown + u.Path
	return u.String()
}

// ResourceMetadata serves the protected resource metadata (RFC 9728) of
// o.Resource: the resource, this server as its authorization server, and
// o.Scopes as the scopes it needs. Mount it at ResourceMetadataPath.
func (p *Plugin) ResourceMetadata(o ProtectOptions) http.Handler {
	res, _ := canonicalResource(o.Resource)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sesam.AllowAnyOrigin(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		sesam.WriteJSON(w, http.StatusOK, p.ResourceMetadataDocument(o, res))
	})
}

// ResourceMetadataDocument returns the protected resource metadata of
// o.Resource.
func (p *Plugin) ResourceMetadataDocument(o ProtectOptions, resource string) map[string]any {
	scopes := o.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	m := map[string]any{
		"resource":                 resource,
		"authorization_servers":    []string{p.o.Issuer},
		"scopes_supported":         scopes,
		"bearer_methods_supported": []string{"header"},
	}
	if o.Name != "" {
		m["resource_name"] = o.Name
	}
	if o.DocumentationURL != "" {
		m["resource_documentation"] = o.DocumentationURL
	}
	return m
}
