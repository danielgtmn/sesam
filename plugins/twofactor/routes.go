package twofactor

import (
	"net/http"

	"github.com/ownlabs-dev/sesam/v2"
)

// Routes registers the endpoints under Config.BasePath:
//
//	GET  /two-factor               {enabled, backup_codes_left}  signed in
//	POST /two-factor/setup         {secret, uri}                 signed in
//	POST /two-factor/enable        {code}  -> {backup_codes}     signed in
//	POST /two-factor/disable       {code}                  204   signed in
//	POST /two-factor/backup-codes  {code}  -> {backup_codes}     signed in
//	POST /two-factor/verify        {code}  -> {user, session}    sets the cookie
//
// A sign-in that needs the code answers 202 with code "two_factor_required"
// and a short-lived cookie; /two-factor/verify reads that cookie.
func (p *Plugin) Routes(r *sesam.Router) {
	r.Handle("GET", "/two-factor", p.handleStatus)
	r.Handle("POST", "/two-factor/setup", p.handleSetup)
	r.Handle("POST", "/two-factor/enable", p.handleEnable)
	r.Handle("POST", "/two-factor/disable", p.handleDisable)
	r.Handle("POST", "/two-factor/backup-codes", p.handleBackupCodes)
	r.Handle("POST", "/two-factor/verify", p.handleVerify)
}

type codeInput struct {
	Code string `json:"code"`
}

func readCode(r *http.Request) (string, error) {
	var in codeInput
	if err := sesam.ReadJSON(r, &in); err != nil {
		return "", err
	}
	return in.Code, nil
}

func (p *Plugin) handleStatus(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	st, err := p.Status(r.Context(), u.ID)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, st)
	return nil
}

func (p *Plugin) handleSetup(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	info, err := p.Setup(r.Context(), u)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, info)
	return nil
}

func (p *Plugin) handleEnable(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	code, err := readCode(r)
	if err != nil {
		return err
	}
	codes, err := p.Enable(r.Context(), u.ID, code)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, map[string]any{"backup_codes": codes})
	return nil
}

func (p *Plugin) handleDisable(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	code, err := readCode(r)
	if err != nil {
		return err
	}
	if err := p.Disable(r.Context(), u.ID, code); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (p *Plugin) handleBackupCodes(w http.ResponseWriter, r *http.Request) error {
	_, u, err := p.a.SessionFromRequest(r)
	if err != nil {
		return err
	}
	code, err := readCode(r)
	if err != nil {
		return err
	}
	codes, err := p.RegenerateBackupCodes(r.Context(), u.ID, code)
	if err != nil {
		return err
	}
	sesam.WriteJSON(w, http.StatusOK, map[string]any{"backup_codes": codes})
	return nil
}

func (p *Plugin) handleVerify(w http.ResponseWriter, r *http.Request) error {
	code, err := readCode(r)
	if err != nil {
		return err
	}
	u, token, s, err := p.VerifySignIn(r.Context(), p.a.PendingToken(r), code, p.a.Meta(r))
	if err != nil {
		return err
	}
	p.a.ClearPendingCookie(w)
	p.a.SetSessionCookie(w, token)
	sesam.WriteJSON(w, http.StatusOK, map[string]any{"user": u, "session": s})
	return nil
}
