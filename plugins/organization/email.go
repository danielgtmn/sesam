package organization

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/ownlabs-dev/sesam/v2"
)

// InvitationEmailData is what an invitation e-mail is built from.
type InvitationEmailData struct {
	Organization Organization
	// Inviter is who sent the invitation; nil when the app did.
	Inviter  *sesam.User
	Roles    []string
	Link     string        // built with Options.InvitationURL
	ValidFor time.Duration // Options.InvitationTTL
}

var inviteHTML = template.Must(template.New("invite").Parse(`<!doctype html>
<html><body style="font-family: sans-serif; line-height: 1.5">
<p>Hello,</p>
<p>{{.Who}} invited you to join <strong>{{.Org}}</strong>. To accept, open this link and sign in with this e-mail address:</p>
<p><a href="{{.Link}}">Join {{.Org}}</a></p>
<p>The invitation is valid for {{.Valid}}. If you do not want to join, you can ignore this e-mail.</p>
</body></html>`))

// DefaultInvitationEmail is the invitation e-mail used unless
// Options.InvitationEmail is set: English, plain text and HTML.
func DefaultInvitationEmail(d InvitationEmailData) sesam.Email {
	who := "Someone"
	if d.Inviter != nil {
		switch {
		case d.Inviter.Name != "":
			who = d.Inviter.Name
		case d.Inviter.Email != "":
			who = d.Inviter.Email
		}
	}
	valid := days(d.ValidFor)
	text := fmt.Sprintf("Hello,\n\n%s invited you to join %s. To accept, open this link and sign in with this e-mail address:\n\n%s\n\nThe invitation is valid for %s. If you do not want to join, you can ignore this e-mail.\n",
		who, d.Organization.Name, d.Link, valid)
	var html bytes.Buffer
	_ = inviteHTML.Execute(&html, struct{ Who, Org, Link, Valid string }{who, d.Organization.Name, d.Link, valid})
	return sesam.Email{Subject: "Join " + d.Organization.Name, Text: text, HTML: html.String()}
}

func days(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%d days", d/(24*time.Hour))
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d hours", d/time.Hour)
	}
	return fmt.Sprintf("%d minutes", max(d/time.Minute, 1))
}
