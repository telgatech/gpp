# `gpp/exp/http`

Experimental HTTP client and Accounts service APIs. The server primitives and request identity types are in [`gpp/http`](/library/http/).

## HTTP client

`Client` supports cookie-backed requests, typed JSON helpers, forms, and file uploads. For raw responses, close the response body when finished.

```gpp
import (
    "time"
    http "gpp/exp/http"
)

class User {
    Name string
}

client := http.Client(baseURL: apiURL, timeout: 10 * time.Second)
user := client.Get[User]("/users/1")
created := client.Post[User]("/users", newUser)
```

## Accounts

`Accounts` is a mountable service for signup, authentication, account management, and optional second factors. Subclass it to connect application email delivery and mount it on a `gpp/http.Server`.

```gpp
import (
    "database/sql"
    exphttp "gpp/exp/http"
    http "gpp/http"
)

class AppAccounts : exphttp.Accounts {
    func _notify(email string, action string, data map[string]any) error {
        return sendEmail(email, action, data)
    }
}

class App : http.Server {
    func init(db *sql.DB, baseURL string) {
        this.BaseURL = baseURL
        this.Mount(AppAccounts(db: db), "/account")
    }
}
```

Subclass `Accounts` to add routes. A GET route with both `http.Title` and `http.Description` appears on the built-in profile page; use `http.Auth` to require a signed-in account.

```gpp
import (
    exphttp "gpp/exp/http"
    http "gpp/http"
)

class AppAccounts : exphttp.Accounts @{http.Mountable, http.CacheControl("no-store")} {
    func Settings(ctx *http.Context) error @{
        http.GET("/settings"), http.Auth,
        http.Title("Settings"),
        http.Description("Manage your application settings."),
    } {
        return ctx.Text(200, "Application settings")
    }
}
```

See the [Accounts example](https://github.com/telgatech/gpp/blob/main/build/examples/accounts.gpp) and [Accounts specification](/reference/specifications/std.exp.http.accounts) for a complete setup. The API reference below documents configuration, routes, sessions, notifications, and second-factor methods.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/exp/http`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Accounts</code></p>
<div class="api-declaration-description">
<p>Accounts provides mountable signup, sign-in, verification, password recovery,
account management, sessions, role checks, and optional email OTP and TOTP.
It requires a database and should be mounted once on a gpp/http.Server. Its
built-in profile is at the mount root; the sign-in, signup, verification,
recovery, session, and factor pages can be replaced with server templates
through Server.Template or Server.TemplateFiles. Unmatched pages use their
built-in views. BaseURL on the server sets the canonical host and scheme for
absolute email links; when unset, the current request origin is used.
Subclasses can provide the _notify and account lifecycle hooks and add routes.
A GET route with both gpp/http.Title and gpp/http.Description appears on the
built-in profile; retain gpp/http.Auth when the route requires authentication.
_notify receives accounts.signin-otp (Code, ExpiresIn), accounts.verify
(VerificationURL), accounts.password-reset (ResetURL), and email-change
actions (CurrentEmail, ConfirmURL, NewEmail, or OldEmail as applicable).
Other actions include accounts.welcome, accounts.password-reset-complete,
accounts.password-changed, accounts.two-factor-reset, and accounts.deleted.
The default _notify returns an error, so implement it before enabling flows
that send messages. Cookie-backed forms validate CSRF tokens and reject
supplied Origin or Referer headers that do not match the request origin or
configured BaseURL; bearer requests do not use CSRF validation. Routes send
no-store responses.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(<br>&nbsp;&nbsp;    db *sql.DB, accountsTable string = "accounts",<br>&nbsp;&nbsp;    sessionsTable string = "account_sessions",<br>&nbsp;&nbsp;    tokensTable string = "account_tokens", rolesTable string = "account_roles",<br>&nbsp;&nbsp;    twoFactorTable string = "account_two_factor",<br>&nbsp;&nbsp;    otpChallengesTable string = "account_otp_challenges",<br>&nbsp;&nbsp;    recoveryCodesTable string = "account_recovery_codes",<br>&nbsp;&nbsp;    signupTypes []string = []string{"person"}, signInRedirect string = "",<br>&nbsp;&nbsp;    signUpRedirect string = "", sessionCookie *CookieOptions = nil,<br>&nbsp;&nbsp;    jwtKey string = "", jwtRefreshTable string = "account_jwt_refresh_tokens",<br>&nbsp;&nbsp;    emailOTP bool = false, allowEmailChange bool = false, totp bool = false,<br>&nbsp;&nbsp;    requireTwoFactor bool = false, otpKey string = "",<br>&nbsp;&nbsp;    emailChangesTable string = "account_email_changes",<br>&nbsp;&nbsp;    rateLimitsTable string = "account_rate_limits"<br>&nbsp;&nbsp;)</code></p>
<div class="api-signature-description">
<p>init configures persistence, signup, redirects, sessions, and optional
token and second-factor flows. The database is required. Table defaults
are accounts, account_sessions, account_tokens, account_roles,
account_two_factor, account_otp_challenges, account_recovery_codes,
account_jwt_refresh_tokens, account_email_changes, and account_rate_limits.
signupTypes defaults to [&quot;person&quot;]. Empty redirects use the built-in
profile after sign-in and the verification page after signup. A nil
sessionCookie uses CookieOptions defaults. jwtKey enables JWT endpoints
and must contain at least 32 bytes. emailOTP and totp enable enrollment;
requireTwoFactor requires each account to enroll an enabled factor.
These factor options require an otpKey of at least 32 bytes. otpKey is
converted directly to bytes and protects authenticator secrets, OTP
verifiers, and recovery-code verifiers. allowEmailChange enables the
email-change routes. Password recovery limits are stored in
rateLimitsTable; other request throttles are process-local.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignInPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignInPage renders the sign-in page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignIn(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignIn checks credentials and starts the configured sign-in flow.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignInOTPPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignInOTPPage renders the second-factor challenge page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func VerifySignInOTP(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>VerifySignInOTP validates the sign-in one-time code and completes authentication.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ResendSignInOTP(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ResendSignInOTP resends the sign-in one-time code.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JWTSignIn(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>JWTSignIn accepts JSON credentials at POST /jwt. It returns access and
refresh tokens unless the account has an enabled second factor, in which
case it returns status 202 with a short-lived challenge and available
verification methods. Accounts without an enrolled factor receive a
setup-only bearer session when requireTwoFactor is enabled.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JWTVerify(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>JWTVerify completes a challenge from POST /jwt with its challenge token
and one-time code, then returns the bearer and refresh tokens.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JWTRefresh(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>JWTRefresh rotates a single-use refresh token. Replaying a used token
revokes the whole refresh-token family.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func JWTRevoke(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>JWTRevoke revokes the refresh-token family. Access JWTs from that family
fail authentication on the next request.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func TwoFactorPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>TwoFactorPage renders the account two-factor settings page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RecoveryCodesPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>RecoveryCodesPage renders the recovery-code regeneration page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RegenerateRecoveryCodes(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>RegenerateRecoveryCodes replaces every recovery code. The new codes are
shown once; all unused codes from the prior set become invalid.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func TOTPSettingsPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>TOTPSettingsPage renders TOTP enrollment and status settings.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func TwoFactorStatus(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>TwoFactorStatus returns the account's available and enrolled second
factors and remaining recovery-code count as JSON.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DisableTOTPPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DisableTOTPPage renders the TOTP disable confirmation page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func EnableEmailOTP(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>EnableEmailOTP enables email one-time codes after password confirmation.
The account must confirm the emailed code before the factor is active.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DisableEmailOTPRequest(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DisableEmailOTPRequest sends a confirmation code to the account email to
begin disabling email OTP.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DisableEmailOTP(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DisableEmailOTP disables email one-time codes after code verification.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func BeginTOTPEnrollment(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>BeginTOTPEnrollment creates a pending TOTP secret and QR code for an
authenticator app. The factor is not active until its code is confirmed.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ConfirmTOTPEnrollment(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ConfirmTOTPEnrollment verifies a code from the pending secret and enables
the authenticator factor.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DisableTOTP(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DisableTOTP disables TOTP after confirming the account password and code.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignUpPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignUpPage renders the account sign-up page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignUp(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignUp validates a sign-up request, creates the account, and starts verification.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func VerifyPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>VerifyPage renders the email verification page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Verify(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>Verify verifies an account email address from its token.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SignOut(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>SignOut ends the current account session.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DeleteAccountPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DeleteAccountPage renders the account deletion confirmation page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ProfileRedirect(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ProfileRedirect redirects the account root route to the profile page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Profile(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>Profile renders the authenticated account profile.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ChangePasswordPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ChangePasswordPage renders the password change form.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ChangeEmailPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ChangeEmailPage renders the email change form when email changes are enabled.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RequestEmailChange(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>RequestEmailChange starts an email change after current-password
confirmation. The address changes only after the new address confirms
its one-time link; completion notifies both addresses and revokes sessions.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ConfirmEmailChangePage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ConfirmEmailChangePage renders the email change confirmation page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ConfirmEmailChange(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ConfirmEmailChange confirms a requested email address change.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ChangePassword(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ChangePassword changes the authenticated account password after current
password and new-password confirmation. It preserves the current session,
revokes other sessions, invalidates pending reset links, and sends a
password-changed notification.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Sessions(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>Sessions lists active cookie and JWT sessions for the authenticated
account. IDs are opaque revocation handles, never credentials.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RevokeSession(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>RevokeSession revokes an ID returned by GET /sessions. Cookie requests
require CSRF validation; bearer requests are authenticated by their JWT.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RevokeAllSessions(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>RevokeAllSessions signs the account out of every browser and JWT session,
including the current session.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RecoverTwoFactor(<br>&nbsp;&nbsp;    ctx *gpphttp.Context, accountID string,<br>&nbsp;&nbsp;    authorize func(ctx *gpphttp.Context, account *gpphttp.Account) error<br>&nbsp;&nbsp;) error</code></p>
<div class="api-signature-description">
<p>RecoverTwoFactor is for an application-owned recovery route after a
separate identity check. authorize must approve the verified account.
Recovery removes its configured factors and recovery codes, invalidates
outstanding challenges and sessions, and sends a security notification.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DeleteAccount(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>DeleteAccount deletes the authenticated account after password
confirmation. Cookie submissions require CSRF validation. The lifecycle
hooks can remove application data around the account deletion.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ForgotPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ForgotPage renders the password recovery request page.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Forgot(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>Forgot starts password recovery without disclosing whether an account
exists. Recovery requests are rate-limited per email in rateLimitsTable.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func ResetPage(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>ResetPage renders the password reset page for a valid recovery token.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Reset(ctx *gpphttp.Context) error</code></p>
<div class="api-signature-description">
<p>Reset sets a new password from a valid recovery token and invalidates
other recovery links for the account.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func GrantRole(accountID string, role string) error</code></p>
<div class="api-signature-description">
<p>GrantRole grants a role to an account.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RevokeRole(accountID string, role string) error</code></p>
<div class="api-signature-description">
<p>RevokeRole removes a role from an account.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Client</code></p>
<div class="api-declaration-description">
<p>Client wraps Go's HTTP client with cookie persistence and typed JSON helpers.
Each client gets a cookie jar by default. BaseURL must be an absolute HTTP or
HTTPS URL; relative requests resolve under its path prefix, while absolute
request URLs bypass it.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>BaseURL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Timeout</code></td>
<td><code>time.Duration</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(baseURL string = "", timeout time.Duration = 0) error</code></p>
<div class="api-signature-description">
<p>init configures the base URL and timeout. A zero timeout adds no total request deadline.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SetBaseURL(baseURL string) error</code></p>
<div class="api-signature-description">
<p>SetBaseURL changes the base used to resolve relative request URLs; an empty value clears it.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SetTransport(transport stdhttp.RoundTripper)</code></p>
<div class="api-signature-description">
<p>SetTransport configures the underlying transport. Set it before sending requests.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SetTimeout(timeout time.Duration)</code></p>
<div class="api-signature-description">
<p>SetTimeout sets the total request timeout. Zero means no timeout.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SetCookieJar(jar stdhttp.CookieJar)</code></p>
<div class="api-signature-description">
<p>SetCookieJar replaces the cookie jar. Passing nil disables cookie storage.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Do(request *stdhttp.Request) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>Do sends request after resolving a relative URL against BaseURL. The caller must close a successful response body.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(target string, ctx context.Context = nil) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>Get sends a GET request. The caller must close a successful response body.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Post(<br>&nbsp;&nbsp;    target string, contentType string, body io.Reader, ctx context.Context = nil<br>&nbsp;&nbsp;) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>Post sends a request body and returns the raw response. The caller must
close a successful response body.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func DoJSON[T](request *stdhttp.Request) (T, error)</code></p>
<div class="api-signature-description">
<p>DoJSON sends request, decodes a successful JSON response into T, and closes
the body. Non-2xx responses return an error with status and up to 4 KiB of body text.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get[T](target string, ctx context.Context = nil) (T, error)</code></p>
<div class="api-signature-description">
<p>Get[T] sends a GET request and decodes its successful JSON response into T,
including anonymous struct types. A nil context uses context.Background().</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Post[T](target string, value any, ctx context.Context = nil) (T, error)</code></p>
<div class="api-signature-description">
<p>Post[T] sends value as a JSON request body and decodes a successful JSON
response into T. Anonymous struct request and response values are supported;
a nil context uses context.Background().</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PostForm(<br>&nbsp;&nbsp;    target string, values any, ctx context.Context = nil<br>&nbsp;&nbsp;) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>PostForm sends URL-encoded form values from an anonymous struct or url.Values.
The caller must close a successful response body.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func UploadFiles(<br>&nbsp;&nbsp;    target string, values url.Values, files []*UploadFile,<br>&nbsp;&nbsp;    ctx context.Context = nil<br>&nbsp;&nbsp;) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>UploadFiles sends form values and files as multipart form data. An empty
Filename uses the file's base name. The caller must close a successful
response body.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Upload(<br>&nbsp;&nbsp;    target string, values any, files map[string]string,<br>&nbsp;&nbsp;    ctx context.Context = nil<br>&nbsp;&nbsp;) (*stdhttp.Response, error)</code></p>
<div class="api-signature-description">
<p>Upload accepts an anonymous struct of form fields and a map from file field
names to paths. Use UploadFiles with url.Values and UploadFile values for
repeated values or custom filenames.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class CookieOptions</code></p>
<div class="api-declaration-description">
<p>CookieOptions controls the browser session cookie used by Accounts. Defaults
are name gpp_session, path /, SameSite Lax, and a 30-day maximum age. Secure
is enabled automatically for HTTPS requests and SameSite None; set Secure to
true to require it on every request. Cookie sessions are opaque random values
stored only as hashes and do not require a separate signing secret.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Name</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Domain</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Path</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Secure</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>SameSite</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>MaxAge</code></td>
<td><code>time.Duration</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(<br>&nbsp;&nbsp;    name string = "gpp_session", domain string = "", path string = "/",<br>&nbsp;&nbsp;    secure bool = false, sameSite string = "Lax",<br>&nbsp;&nbsp;    maxAge time.Duration = 30*24*time.Hour<br>&nbsp;&nbsp;)</code></p>
<div class="api-signature-description">
<p>init configures the cookie name, scope, security flags, SameSite policy, and lifetime.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class SignupRequest</code></p>
<div class="api-declaration-description">
<p>SignupRequest contains the common credentials and additional form values
for an application-specific signup flow.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Type</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Email</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Fields</code></td>
<td><code>map[string][]string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class UploadFile</code></p>
<div class="api-declaration-description">
<p>UploadFile describes one file part in a multipart request.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Field</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Path</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Filename</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<!-- generated-library-api:end -->
