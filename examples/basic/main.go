// Command basic is a minimal app with sesam: SQLite, e-mail and password,
// two-factor sign-in, organizations, one page that needs a signed-in user,
// and an API that other programs reach with OAuth.
//
//	go run ./examples/basic                       # http://localhost:8080
//	curl -c jar -H 'Content-Type: application/json' \
//	  -d '{"email":"anna@example.com","password":"a long password"}' \
//	  localhost:8080/api/auth/sign-up
//	curl -b jar localhost:8080/me
//
// Two-factor sign-in (add the "uri" to an authenticator app, then send its
// code):
//
//	curl -b jar -X POST -H 'Content-Type: application/json' localhost:8080/api/auth/two-factor/setup
//	curl -b jar -H 'Content-Type: application/json' -d '{"code":"123456"}' localhost:8080/api/auth/two-factor/enable
//
// From then on /sign-in answers 202 "two_factor_required"; send the code to
// /api/auth/two-factor/verify with the same cookie jar (-b jar -c jar).
//
// Organizations: create one, invite someone (the link is printed in the
// log), and create a project in the active organization, which needs the
// role owner or admin:
//
//	curl -b jar -H 'Content-Type: application/json' -d '{"name":"Acme","slug":"acme"}' localhost:8080/api/auth/organization/create
//	curl -b jar -H 'Content-Type: application/json' -d '{"organization_id":"…"}' localhost:8080/api/auth/organization/set-active
//	curl -b jar -H 'Content-Type: application/json' -d '{"email":"ben@example.com","roles":["admin"]}' localhost:8080/api/auth/organization/invite
//	curl -b jar -X POST localhost:8080/projects
//
// OAuth: a program registers itself, sends the person to
// /api/auth/oauth2/authorize, gets a code back and exchanges it for an
// access token to GET /api/projects. The example has no pages, so the
// person's part is done with curl too: the authorize request answers with
// a redirect to /consent?request=…, whose id is posted to
// /api/auth/oauth2/consent. See wiki/OAuth-Server.md.
package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"

	"github.com/ownlabs-dev/ablage/sqlstore"
	"github.com/ownlabs-dev/panzerschrank"

	"github.com/ownlabs-dev/sesam/v2"
	"github.com/ownlabs-dev/sesam/v2/plugins/oauthserver"
	"github.com/ownlabs-dev/sesam/v2/plugins/organization"
	"github.com/ownlabs-dev/sesam/v2/plugins/password"
	"github.com/ownlabs-dev/sesam/v2/plugins/twofactor"
)

// logEmail prints mails instead of sending them. A real app delivers them
// with whatever it already uses for mail.
func logEmail(_ context.Context, e sesam.Email) error {
	log.Printf("e-mail to %s: %s\n%s", e.To, e.Subject, e.Text)
	return nil
}

func main() {
	addr := flag.String("addr", "localhost:8080", "listen address")
	file := flag.String("db", "basic.db", "SQLite file")
	keyFile := flag.String("key", "basic.key", "key that encrypts two-factor secrets (created if missing); back it up apart from the database")
	flag.Parse()

	db, err := sql.Open("sqlite", *file+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate")
	if err != nil {
		log.Fatal(err)
	}
	store, err := sqlstore.New(db, sqlstore.SQLite)
	if err != nil {
		log.Fatal(err)
	}
	base := "http://" + *addr
	pw := password.New(password.Options{
		ResetURL: func(token string) string { return base + "/reset?token=" + token },
	})
	box, err := panzerschrank.OpenKeyFile(*keyFile)
	if err != nil {
		log.Fatal(err)
	}
	tf := twofactor.New(twofactor.Options{Box: box, Issuer: "sesam example"})
	api := base + "/api"
	oa := oauthserver.New(oauthserver.Options{
		LoginURL:          "/sign-in", // the app's pages (not part of this example)
		ConsentURL:        "/consent",
		Scopes:            map[string]string{"projects:read": "See your projects"},
		Resources:         []string{api},
		AllowRegistration: true,
	})
	// The app's own permission: owners and admins may create projects.
	roles := organization.DefaultRoles()
	roles[organization.RoleOwner]["project"] = []string{"create"}
	roles[organization.RoleAdmin]["project"] = []string{"create"}
	org := organization.New(organization.Options{
		Roles:         roles,
		InvitationURL: func(token string) string { return base + "/invite?token=" + token },
	})
	auth, err := sesam.New(sesam.Config{Store: store, BaseURL: base, SendEmail: logEmail, Plugins: []sesam.Plugin{pw, tf, oa, org}})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := auth.Migrate(ctx); err != nil {
		log.Fatal(err)
	}
	go func() {
		for range time.Tick(time.Hour) {
			if err := auth.DeleteExpired(ctx); err != nil {
				log.Print(err)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/api/auth/", auth.Handler())
	mux.Handle("GET /me", auth.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur, _ := sesam.FromContext(r.Context())
		sesam.WriteJSON(w, http.StatusOK, cur.User)
	})))
	mux.Handle("POST /projects", auth.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur, _ := sesam.FromContext(r.Context())
		act, err := org.Active(r.Context(), cur.Session)
		switch {
		case err != nil:
			auth.WriteError(w, r, err)
		case act.Organization == nil:
			auth.WriteError(w, r, organization.ErrNoActiveOrganization)
		case !org.RolesHave(act.Roles, organization.Permissions{"project": {"create"}}):
			auth.WriteError(w, r, organization.ErrForbidden)
		default:
			sesam.WriteJSON(w, http.StatusCreated, map[string]string{"organization": act.Organization.Name, "project": "new project"})
		}
	})))
	mux.Handle("GET "+oa.MetadataPath(), oa.Metadata())
	apiRes := oauthserver.ProtectOptions{Resource: api, Scopes: []string{"projects:read"}, Name: "Example API"}
	mux.Handle("GET "+oa.ResourceMetadataPath(api), oa.ResourceMetadata(apiRes))
	protect := oa.Protect(apiRes)
	mux.Handle("GET /api/projects", protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := oauthserver.AccessFromContext(r.Context())
		sesam.WriteJSON(w, http.StatusOK, map[string]any{"owner": acc.User.Email, "projects": []string{"website", "shop"}})
	})))
	log.Printf("listening on %s", base)
	log.Fatal(http.ListenAndServe(*addr, auth.Middleware(mux)))
}
