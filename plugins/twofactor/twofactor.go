// Package twofactor asks for a second step at sign-in: a code from an
// authenticator app (TOTP), or one of ten backup codes.
//
//	box, err := panzerschrank.OpenKeyFile("data/secret.key") // keep the key apart from the database
//	tf := twofactor.New(twofactor.Options{Box: box, Issuer: "gpanel"})
//	auth, _ := sesam.New(sesam.Config{…, Plugins: []sesam.Plugin{pw, tf}})
//
// Turning it on: Setup gives the secret and an otpauth link for the app;
// Enable with a code from the app turns it on and returns the backup codes.
// From then on every sign-in of that person (with any plugin) stops before
// the session is created with a *sesam.StepRequiredError; VerifySignIn
// with a code finishes it.
//
// The app secret is stored encrypted with the app's panzerschrank key, as
// it must be read back to check a code; backup codes are stored as hashes.
// Codes are refused after too many wrong ones, and every code works once.
package twofactor

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/panzerschrank"

	"github.com/ownlabs-dev/sesam/v2"
)

// Tables of the plugin.
const (
	TableSecrets     = "auth_twofactor_secrets"
	TableBackupCodes = "auth_twofactor_backup_codes"
)

// signInPurpose names waiting sign-ins in the verifications table.
const signInPurpose = "twofactor-sign-in"

// BackupCodeCount is how many backup codes a person gets.
const BackupCodeCount = 10

// Errors of the plugin.
var (
	// ErrCodeRequired is the Err of the *sesam.StepRequiredError a sign-in
	// stops with.
	ErrCodeRequired = &sesam.Error{Status: http.StatusAccepted, Code: "two_factor_required",
		Message: "Enter the code from your authenticator app or one of your backup codes."}
	ErrInvalidCode = &sesam.Error{Status: http.StatusUnauthorized, Code: "invalid_code",
		Message: "The code is wrong or was already used."}
	ErrSignInExpired = &sesam.Error{Status: http.StatusUnauthorized, Code: "sign_in_expired",
		Message: "This sign-in took too long. Please sign in again."}
	ErrNotEnabled = &sesam.Error{Status: http.StatusConflict, Code: "two_factor_off",
		Message: "Two-factor sign-in is not turned on."}
	ErrAlreadyEnabled = &sesam.Error{Status: http.StatusConflict, Code: "two_factor_on",
		Message: "Two-factor sign-in is already turned on."}
	ErrNotSetUp = &sesam.Error{Status: http.StatusConflict, Code: "two_factor_not_set_up",
		Message: "Start setting up two-factor sign-in first."}
	// ErrUnavailable is returned when the stored secret cannot be
	// decrypted, e.g. because the app uses another key. The cause is
	// logged.
	ErrUnavailable = &sesam.Error{Status: http.StatusServiceUnavailable, Code: "two_factor_unavailable",
		Message: "Two-factor sign-in cannot be checked right now."}
)

// Options configure the plugin.
type Options struct {
	// Box encrypts the secrets of authenticator apps. Required. The app
	// keeps its key outside the database (e.g. panzerschrank.OpenKeyFile
	// next to it, or NewFromBase64 from the environment) and backs it up
	// separately: without it, nobody with two-factor sign-in can sign in.
	Box *panzerschrank.Box
	// Issuer is the name authenticator apps show next to the account.
	// Default: the host of sesam.Config.BaseURL.
	Issuer string

	// Wrong codes allowed per person within AttemptWindow (default 5 per
	// 15 minutes); then codes are refused until the window ends.
	MaxAttempts   int
	AttemptWindow time.Duration
	// PendingTTL is how long the code may be entered after the first step
	// of a sign-in. Default 5 minutes.
	PendingTTL time.Duration
}

// Plugin is the two-factor plugin. Create it with New.
type Plugin struct {
	o       Options
	a       *sesam.Auth
	secrets *ablage.Repository[secretRow]
	backups *ablage.Repository[backupRow]
}

// secretRow is the authenticator app secret of a user. EnabledAt is nil
// while the setup is not confirmed. LastStep is the period of the last code
// used, so a code works only once.
type secretRow struct {
	ID        string
	UserID    string `db:",ref=auth_users,cascade,unique"`
	Secret    string // sealed with Options.Box, name "twofactor:" + UserID
	EnabledAt *time.Time
	LastStep  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// backupRow is an unused backup code; CodeHash is its SHA-256 (hex).
type backupRow struct {
	ID        string
	UserID    string `db:",ref=auth_users,cascade,index"`
	CodeHash  string `db:",index"`
	CreatedAt time.Time
}

// New returns the plugin.
func New(o Options) *Plugin {
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 5
	}
	if o.AttemptWindow <= 0 {
		o.AttemptWindow = 15 * time.Minute
	}
	if o.PendingTTL <= 0 {
		o.PendingTTL = 5 * time.Minute
	}
	return &Plugin{o: o}
}

func (p *Plugin) ID() string { return "twofactor" }

func (p *Plugin) Init(a *sesam.Auth) (err error) {
	if p.o.Box == nil {
		return errors.New("Options.Box is required")
	}
	p.a = a
	if p.o.Issuer == "" {
		if u, err := url.Parse(a.Config().BaseURL); err == nil {
			p.o.Issuer = u.Hostname()
		}
	}
	if p.secrets, err = ablage.NewRepository[secretRow](a.Store(), TableSecrets); err != nil {
		return err
	}
	if p.backups, err = ablage.NewRepository[backupRow](a.Store(), TableBackupCodes); err != nil {
		return err
	}
	a.AddHooks(sesam.Hooks{BeforeSignIn: p.beforeSignIn})
	return nil
}

type passedKey struct{}

// beforeSignIn stops the sign-in of a person with two-factor sign-in until
// VerifySignIn got the code.
func (p *Plugin) beforeSignIn(ctx context.Context, u sesam.User) error {
	if id, _ := ctx.Value(passedKey{}).(string); id == u.ID {
		return nil
	}
	on, err := p.Enabled(ctx, u.ID)
	if err != nil || !on {
		return err
	}
	token, err := p.a.CreateVerification(ctx, signInPurpose, u.ID, p.o.PendingTTL)
	if err != nil {
		return err
	}
	return &sesam.StepRequiredError{Err: ErrCodeRequired, Token: token, TTL: p.o.PendingTTL}
}

func (p *Plugin) row(ctx context.Context, userID string) (secretRow, error) {
	return p.secrets.First(ctx, ablage.Query{Where: ablage.Eq("user_id", userID)})
}

// Status says whether two-factor sign-in is on for a person.
type Status struct {
	Enabled bool `json:"enabled"`
	// BackupCodesLeft is how many backup codes are still unused.
	BackupCodesLeft int64 `json:"backup_codes_left"`
}

// Enabled reports whether two-factor sign-in is on for a user.
func (p *Plugin) Enabled(ctx context.Context, userID string) (bool, error) {
	r, err := p.row(ctx, userID)
	if errors.Is(err, ablage.ErrNotFound) {
		return false, nil
	}
	return err == nil && r.EnabledAt != nil, err
}

// Status returns whether two-factor sign-in is on and how many backup
// codes are left.
func (p *Plugin) Status(ctx context.Context, userID string) (Status, error) {
	on, err := p.Enabled(ctx, userID)
	if err != nil || !on {
		return Status{}, err
	}
	n, err := p.backups.Count(ctx, ablage.Eq("user_id", userID))
	return Status{Enabled: true, BackupCodesLeft: n}, err
}

// SetupInfo is what the person adds to an authenticator app.
type SetupInfo struct {
	// Secret is the key to type in by hand.
	Secret string `json:"secret"`
	// URI is the otpauth link, usually shown as a QR code.
	URI string `json:"uri"`
}

// Setup creates a new secret for u, replacing one that was not confirmed
// yet. Two-factor sign-in is on only after Enable. The secret is shown only
// here.
func (p *Plugin) Setup(ctx context.Context, u sesam.User) (SetupInfo, error) {
	secret := newSecret()
	sealed := p.o.Box.SealString(secret, sealName(u.ID))
	now := ablage.NormalizeTime(p.a.Now())
	err := p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		repo := p.secrets.With(tx)
		r, err := repo.First(ctx, ablage.Query{Where: ablage.Eq("user_id", u.ID)})
		switch {
		case errors.Is(err, ablage.ErrNotFound):
			return repo.Create(ctx, &secretRow{UserID: u.ID, Secret: sealed, CreatedAt: now, UpdatedAt: now})
		case err != nil:
			return err
		case r.EnabledAt != nil:
			return ErrAlreadyEnabled
		}
		return repo.Patch(ctx, r.ID, ablage.Row{"secret": sealed, "last_step": int64(0), "updated_at": now})
	})
	if err != nil {
		return SetupInfo{}, err
	}
	account := u.Email
	if account == "" {
		account = u.Username
	}
	if account == "" {
		account = u.ID
	}
	return SetupInfo{Secret: secret, URI: uri(p.o.Issuer, account, secret)}, nil
}

// Enable turns two-factor sign-in on once code from the app matches the
// secret of Setup, and returns the backup codes. They are shown only here.
func (p *Plugin) Enable(ctx context.Context, userID, code string) ([]string, error) {
	if err := p.limit(ctx, userID); err != nil {
		return nil, err
	}
	r, err := p.row(ctx, userID)
	if errors.Is(err, ablage.ErrNotFound) {
		return nil, ErrNotSetUp
	}
	if err != nil {
		return nil, err
	}
	if r.EnabledAt != nil {
		return nil, ErrAlreadyEnabled
	}
	ok, err := p.useTOTP(ctx, r, normalize(code))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInvalidCode
	}
	codes, hashes := newBackupCodes()
	now := ablage.NormalizeTime(p.a.Now())
	err = p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		if err := p.secrets.With(tx).Patch(ctx, r.ID, ablage.Row{"enabled_at": now, "updated_at": now}); err != nil {
			return err
		}
		return p.replaceBackups(ctx, tx, userID, hashes)
	})
	if err != nil {
		return nil, err
	}
	return codes, p.a.ResetLimit(ctx, limitKey(userID))
}

// Disable turns two-factor sign-in off. It needs a code from the app or a
// backup code, so a session left open is not enough.
func (p *Plugin) Disable(ctx context.Context, userID, code string) error {
	if err := p.Verify(ctx, userID, code); err != nil {
		return err
	}
	return p.Reset(ctx, userID)
}

// Reset turns two-factor sign-in off without a code, e.g. by an admin for
// someone who lost the app and the backup codes. Check who asks first.
func (p *Plugin) Reset(ctx context.Context, userID string) error {
	return p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		if _, err := p.backups.With(tx).DeleteWhere(ctx, ablage.Eq("user_id", userID)); err != nil {
			return err
		}
		_, err := p.secrets.With(tx).DeleteWhere(ctx, ablage.Eq("user_id", userID))
		return err
	})
}

// RegenerateBackupCodes replaces the backup codes after checking a code
// and returns the new ones. They are shown only here.
func (p *Plugin) RegenerateBackupCodes(ctx context.Context, userID, code string) ([]string, error) {
	if err := p.Verify(ctx, userID, code); err != nil {
		return nil, err
	}
	codes, hashes := newBackupCodes()
	err := p.a.Store().Tx(ctx, func(tx ablage.Store) error {
		return p.replaceBackups(ctx, tx, userID, hashes)
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// VerifySignIn finishes a sign-in that stopped with a
// *sesam.StepRequiredError: pending is its Token, code a code from the app
// or a backup code. It creates the session like the first step would have.
// An unknown or expired pending token gives ErrSignInExpired.
func (p *Plugin) VerifySignIn(ctx context.Context, pending, code string, m sesam.SessionMeta) (sesam.User, string, sesam.Session, error) {
	fail := func(err error) (sesam.User, string, sesam.Session, error) {
		return sesam.User{}, "", sesam.Session{}, err
	}
	userID, err := p.a.CheckVerification(ctx, signInPurpose, pending)
	if errors.Is(err, sesam.ErrInvalidToken) {
		return fail(ErrSignInExpired)
	}
	if err != nil {
		return fail(err)
	}
	if err := p.Verify(ctx, userID, code); err != nil {
		return fail(err)
	}
	// Only the request that uses up the token signs in.
	if _, err := p.a.ConsumeVerification(ctx, signInPurpose, pending); errors.Is(err, sesam.ErrInvalidToken) {
		return fail(ErrSignInExpired)
	} else if err != nil {
		return fail(err)
	}
	u, err := p.a.User(ctx, userID)
	if errors.Is(err, sesam.ErrNotFound) {
		return fail(ErrSignInExpired)
	}
	if err != nil {
		return fail(err)
	}
	token, s, err := p.a.SignIn(context.WithValue(ctx, passedKey{}, userID), u, m)
	if err != nil {
		return fail(err)
	}
	return u, token, s, nil
}

// Verify checks a code from the app or a backup code of a user with
// two-factor sign-in, e.g. before something the app wants confirmed. A code
// works once; a used backup code is gone. Wrong codes give ErrInvalidCode
// and are limited per user.
func (p *Plugin) Verify(ctx context.Context, userID, code string) error {
	if err := p.limit(ctx, userID); err != nil {
		return err
	}
	r, err := p.row(ctx, userID)
	if errors.Is(err, ablage.ErrNotFound) || (err == nil && r.EnabledAt == nil) {
		return ErrNotEnabled
	}
	if err != nil {
		return err
	}
	c := normalize(code)
	var ok bool
	if isTOTP(c) {
		ok, err = p.useTOTP(ctx, r, c)
	} else {
		ok, err = p.useBackup(ctx, userID, c)
	}
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidCode
	}
	return p.a.ResetLimit(ctx, limitKey(userID))
}

func limitKey(userID string) string { return "twofactor:" + userID }

func (p *Plugin) limit(ctx context.Context, userID string) error {
	return p.a.Limit(ctx, limitKey(userID), p.o.MaxAttempts, p.o.AttemptWindow)
}

func sealName(userID string) string { return "twofactor:" + userID }

// useTOTP checks a code from the app and marks its period as used.
func (p *Plugin) useTOTP(ctx context.Context, r secretRow, c string) (bool, error) {
	if !isTOTP(c) {
		return false, nil
	}
	secret, err := p.o.Box.OpenString(r.Secret, sealName(r.UserID))
	if err != nil {
		p.logger().ErrorContext(ctx, "sesam: two-factor secret cannot be decrypted", "user", r.UserID, "err", err)
		return false, ErrUnavailable
	}
	s, ok := match(secret, c, p.a.Now(), r.LastStep)
	if !ok {
		return false, nil
	}
	// Only one request may use the period, even at the same moment.
	n, err := p.a.Store().Update(ctx, TableSecrets, ablage.Row{"last_step": s},
		ablage.And(ablage.Eq("id", r.ID), ablage.Lt("last_step", s)))
	return n == 1, err
}

// useBackup uses up a backup code.
func (p *Plugin) useBackup(ctx context.Context, userID, c string) (bool, error) {
	if c == "" || len(c) > 64 {
		return false, nil
	}
	n, err := p.backups.DeleteWhere(ctx, ablage.And(ablage.Eq("user_id", userID), ablage.Eq("code_hash", sesam.HashToken(c))))
	return n == 1, err
}

func (p *Plugin) replaceBackups(ctx context.Context, tx ablage.Store, userID string, hashes []string) error {
	repo := p.backups.With(tx)
	if _, err := repo.DeleteWhere(ctx, ablage.Eq("user_id", userID)); err != nil {
		return err
	}
	now := ablage.NormalizeTime(p.a.Now())
	for _, h := range hashes {
		if err := repo.Create(ctx, &backupRow{UserID: userID, CodeHash: h, CreatedAt: now}); err != nil {
			return err
		}
	}
	return nil
}

// newBackupCodes returns codes like "k7qm-3xha-pd2w-n5ty" (80 bits each,
// so a stored hash cannot be guessed back) and the hashes to store.
func newBackupCodes() (codes, hashes []string) {
	for range BackupCodeCount {
		raw := strings.ToLower(rand.Text()[:16])
		codes = append(codes, raw[0:4]+"-"+raw[4:8]+"-"+raw[8:12]+"-"+raw[12:16])
		hashes = append(hashes, sesam.HashToken(raw))
	}
	return codes, hashes
}

// normalize drops spaces and dashes and lowercases, so codes can be typed
// as shown or not.
func normalize(c string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(c)))
}

func (p *Plugin) logger() *slog.Logger {
	if l := p.a.Config().Logger; l != nil {
		return l
	}
	return slog.Default()
}
