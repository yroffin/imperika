package pocketbase

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"github.com/yroffin/imperika/internal/infrastructure/settings"
)

// UsersCollection holds the people who may sign in.
const UsersCollection = "users"

// sessionSeconds is 30 days, renewed each time a page opens. Access is checked on every request anyway (Host).
const sessionSeconds = 30 * 24 * 3600

// ConfigureAuth applies the settings to the users collection: our OpenID provider only, or a password in demo mode
// (issuer is then ignored). It runs at every start, so the settings always win over what was changed in the admin UI.
func ConfigureAuth(app core.App, s settings.Settings, issuer Issuer) error {
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	if err != nil {
		return err
	}
	users.ListRule, users.ViewRule, users.UpdateRule, users.DeleteRule = nil, nil, nil, nil
	// Records are only created by the first sign-in, after GuardSignIn.
	users.CreateRule = types.Pointer(`@request.context = "oauth2"`)
	users.PasswordAuth.Enabled = s.Demo
	users.OTP.Enabled = false
	// No mail server is configured, so no "new location" alert can be sent.
	users.AuthAlert.Enabled = false
	users.AuthToken.Duration = sessionSeconds
	users.MFA.Enabled = false
	users.OAuth2.Enabled = !s.Demo
	users.OAuth2.Providers = nil
	if !s.Demo {
		users.OAuth2.Providers = []core.OAuth2ProviderConfig{{
			Name: ProviderName, ClientId: s.OIDCClientID, ClientSecret: s.OIDCClientSecret,
			AuthURL: issuer.AuthURL, TokenURL: issuer.TokenURL,
			// No userInfoURL: the user is read from the id_token, checked with these.
			Extra: map[string]any{"jwksURL": issuer.JWKSURL, "issuers": []string{issuer.URL}},
		}}
	}
	return app.Save(users)
}

// GuardSignIn refuses the accounts that are not in the settings. The issuer says who someone is; these lists are the
// game's own say on who may enter.
func GuardSignIn(app core.App, s settings.Settings) {
	// Before the record is created: a stranger leaves no trace in the database.
	app.OnRecordAuthWithOAuth2Request(UsersCollection).BindFunc(func(e *core.RecordAuthWithOAuth2RequestEvent) error {
		if e.OAuth2User == nil || !s.Allows(e.OAuth2User.Email) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		return e.Next()
	})
	// Whatever the way in, token refresh included.
	app.OnRecordAuthRequest(UsersCollection).BindFunc(func(e *core.RecordAuthRequestEvent) error {
		if !s.Allows(e.Record.Email()) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		return e.Next()
	})
}

// DemoAccount makes the only account of the demo and gives its password, kept in the data folder so that a restart
// does not sign anyone out.
func DemoAccount(app core.App) (password string, err error) {
	file := filepath.Join(app.DataDir(), "demo-password.txt")
	account, err := app.FindAuthRecordByEmail(UsersCollection, settings.DemoEmail)
	if err == nil {
		kept, err := os.ReadFile(file)
		return strings.TrimSpace(string(kept)), err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	if err != nil {
		return "", err
	}
	account = core.NewRecord(users)
	account.SetEmail(settings.DemoEmail)
	account.SetVerified(true)
	password = account.SetRandomPassword()
	if err := os.WriteFile(file, []byte(password+"\n"), 0o600); err != nil {
		return "", err
	}
	return password, app.Save(account)
}
