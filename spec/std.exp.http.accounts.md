# Experimental HTTP Accounts

## Goal

Add a reusable, mountable account service to `gpp/exp/http` for password-based
sign-up, sign-in, sign-out, email verification, and password recovery. The
service owns authentication identity and session mechanics. Applications retain
their domain model: an account may represent a person, a business owner, or a
member of several businesses, and signup may create those domain records.

This is a new subsystem, not an extension of OAuth provider configuration.
OAuth may later connect provider identities to `Accounts` through the same
account lifecycle hooks.

## API shape

```gpp
import (
    exphttp "gpp/exp/http"
    http "gpp/http"
    gppsql "gpp/sql"
)

class AppAccounts : exphttp.Accounts {
    func _notify(email string, action string, data map[string]any) error {
        // Deliver or enqueue with an application-owned provider.
        return sendEmail(email, action, data)
    }
}

accounts := AppAccounts(db: db,
    accountsTable: "accounts",
    sessionsTable: "account_sessions",
    tokensTable: "account_tokens",
    rolesTable: "account_roles",
    emailChangesTable: "account_email_changes",
    rateLimitsTable: "account_rate_limits",
    signupTypes: string["person", "business"],
    allowEmailChange: true,
)
this.Mount(accounts, "/account")
```

Import `exphttp` from `gpp/exp/http`; the server and context types remain in
`gpp/http`. `Context.Account` uses the shared `http.Account` identity type.
On authenticated routes, `Context.Session` uses `http.Session` and exposes the
session's `CreatedAt` and `ExpiresAt` timestamps. It does not expose the cookie
token.

All table names and policy options have defaults. Override `_notify` on an
`Accounts` subclass to handle the email, action name, and data; the hook owns delivery,
queues, and message rendering. GPP does not bundle an email delivery provider.
The default `_notify` returns an error, so implement the hook before enabling
flows that send notifications.
`allowEmailChange` defaults to `false`; set it to `true` to show the profile
action and enable the email-change and confirmation routes. The
hosting server's `BaseURL` is optional: Accounts uses it as the canonical origin
for absolute verification, recovery, and email-change links. When omitted,
links use the current request's scheme and host, including a dynamically assigned
port. Set `BaseURL` for public deployments to pin the email-link host, and when
the app is behind a reverse proxy or has a public host different from the
request host. The `_notify` hook receives the target email address, a stable action name
(such as `accounts.verify` or `accounts.signin-otp`), and a data map
containing event-specific values such as one-time codes or generated URLs. Each
table name is independently overridable; there
is no schema name or table-prefix convention. Identifiers must be validated
before use in SQL. `rateLimitsTable` stores hashed keys for database-backed
password-recovery throttling. The initial implementation supports SQLite and PostgreSQL through
`database/sql`; other dialects require an explicitly supported implementation
rather than silently receiving incompatible SQL.

Cookie-backed state-changing requests require the CSRF token from the `gpp_csrf`
cookie to match the form's `csrf` value or the `X-CSRF-Token` header. When an
`Origin` or `Referer` header is supplied, it must match the current request's
host and effective scheme or the server's configured `BaseURL`. An opaque `null`
origin is accepted only when the CSRF cookie and submitted token match.
Bearer-token requests are exempt from CSRF validation.

`Accounts` is a mountable class and can be subclassed to customize lifecycle
hooks. Its `_afterInit()` ensures the configured tables exist and propagates
setup failures through ordinary GPP error-to-exception behavior. The mount root
(`/account/`) is an authenticated profile page with the account email, signup
type, session expiry, and links to the account's security actions. `/account`
redirects to `/account/`. Applications can replace the profile with a server
template named `/account/`.

An application can subclass `Accounts` and declare additional routes on that
subclass. An authenticated `GET` method carrying both `http.Title` and
`http.Description` is included in the built-in profile as a link. The route
must still carry `http.Auth` when it should require a signed-in account. Routes
without both display annotations are registered normally but are not listed on
the profile. The link path combines the mounted Accounts path and the route's
GET path.

```gpp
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

The concrete subclass repeats `http.Mountable` and `http.CacheControl("no-store")`
before it is mounted; class annotations are not inherited.

## Identity and signup types

`Accounts` stores credentials and account identity only. Business, team,
subscription, and other application records remain application-owned.

The sign-up form submits a `type` from `signupTypes` as a hidden value. A
matching `?type=` query selects the type shown on the form; an absent or
unrecognized query value falls back to the first configured type. The POST
still rejects an unknown or omitted type. A submitted type is never an
authorization grant. Additional form values are exposed to signup hooks so an
application can validate the request or schedule follow-up work. Role
assignment is never accepted from signup fields.

Protected hooks:

```gpp
func _beforeSignup(ctx *http.Context, request *exphttp.SignupRequest) error
func _afterSignup(ctx *http.Context, account *http.Account, request *exphttp.SignupRequest) (string, error)
func _afterSignin(ctx *http.Context, account *http.Account) (string, error)
func _afterSignout(ctx *http.Context, account *http.Account) error
func _afterForgot(ctx *http.Context, account *http.Account, resetURL string) error
func _afterPasswordChange(ctx *http.Context, account *http.Account) error
func _beforeDeleteAccount(ctx *http.Context, account *http.Account) error
func _deleteAccountData(ctx *http.Context, account *http.Account, exec gppsql.Executor) error
func _afterDeleteAccount(ctx *http.Context, account *http.Account) error
func _authorize(ctx *http.Context, account *http.Account, role string) (bool, error)
```

`_beforeSignup` runs after request parsing and normalization but before
persistent changes; returning an error rejects signup. `_afterSignup` runs after
the account transaction commits, so it can enqueue follow-up work such as
domain provisioning or an application-specific notification. Accounts sends
its built-in welcome message through `_notify`. If that
hook returns an error, the account remains created; the failure is logged and
signup still succeeds. Its optional redirect result can choose a local
destination after signup. `_afterSignin` can choose a local
redirect after a successful sign-in, and `_afterSignout` runs after the session
is revoked. Accounts synchronously sends its built-in verification, welcome,
password-reset, password-reset-completion, password-changed, and account-deletion
emails through `_notify`. The hook receives stable action names such as `accounts.verify`,
`accounts.password-reset`, or `accounts.signin-otp`. Its data map carries
short-lived values such as `VerificationURL`, `ResetURL`, `ConfirmURL`, and
`Code`; applications can render their own templates or pass these values to
their chosen delivery service.
`_afterForgot` receives the generated reset URL for additional application work;
token generation, storage, expiry, and verification stay inside `Accounts`.
Treat the URL as a secret. The authenticated `GET /email/change` and
`POST /email/change` routes start an email change after CSRF and current-password
checks. Accounts emails a single-use confirmation link to the new address;
`GET /email/confirm` only displays the confirmation form, and
`POST /email/confirm` consumes the token. The new address becomes verified only
after confirmation. Completion notifies both addresses, invalidates reset
links and challenges, revokes active sessions, and requires signing in again.
Pending changes expire after 30 minutes. `emailChangesTable` defaults to
`account_email_changes`.

The authenticated `GET /password` and `POST /password`
routes let an account change its password after confirming the current password.
The POST validates CSRF, rate-limits attempts, and confirms the new password
twice. It preserves the current session while revoking other cookie sessions and
JWT refresh families, and invalidates pending reset links and OTP challenges.
After committing the change, Accounts sends the password-changed email and calls
`_afterPasswordChange`; failures are logged and do not undo the password update.
Password validation failures redirect back to the form with an `error` flash
message, rendered as a red toast by the built-in template.
`GET /sessions` lists the caller's active cookie sessions and JWT refresh
families. Each item has an opaque `id`, a `kind`, timestamps, and a `current`
flag; it never contains a session cookie or JWT credential. Submit an item's ID
to `POST /sessions/revoke` to revoke that session. The built-in HTML page shows
each session and offers individual sign-out actions; `POST /sessions/revoke-all`
signs out every cookie and JWT session, including the current one. Cookie-based
requests require CSRF validation, and revocation is scoped to the authenticated
account.
`_beforeDeleteAccount` can veto a
deletion, `_deleteAccountData` can remove application-owned rows in the same
transaction, and `_afterDeleteAccount` can queue post-commit work. Errors from
the post-delete hook are logged; they do not restore the deleted account. The
service deletes its account, role, session, and token rows after the data hook
succeeds.
Deletion requires an authenticated session, CSRF token, and password
confirmation.
Delivery errors are logged while generic signup and recovery responses remain
unchanged. `_authorize` is the
role-policy extension point. Its default implementation checks the configured
account-role table; applications can override it for tenant-scoped memberships
and domain-specific policies.

## Route policy

`http.Auth` accepts zero or more role strings and applies to classes and
handler methods:

- `@{http.Auth}` requires a valid authenticated account.
- `@{http.Auth("admin")}` requires authentication and authorization for `admin`.
- `@{http.Auth("admin", "editor")}` requires authentication and authorization for either role.
- A method-level `http.Auth` replaces the class-level role list for that method.

After authentication, `ctx.Account.Roles` contains the roles loaded from the
configured `rolesTable`; `ctx.Account.HasRole(role)` checks membership. The
list reflects persisted Accounts roles, not additional permissions granted by
a custom `_authorize` hook.
- A handler without `http.Auth` is public.

There are no `http.Role` or `http.NoAuth` annotations. Class-level `http.Auth`
protects every annotated route on that class. The `_authorize` hook is checked
once per listed role until one is allowed. The `Accounts` mountable's own
sign-in, sign-up, sign-out, verification, and recovery routes are public. Its
`GET /delete` and `POST /delete` routes require an authenticated account and a
fresh password confirmation; the POST also validates CSRF and is rate-limited.

If a route requires authentication and no account service is mounted, server
startup fails clearly. The authenticated account and session metadata are
available on the request `Context` for handler use. Authorization is checked
for every request; a role failure returns 403, while a missing or invalid
session returns 401 for API requests or redirects browser requests to sign-in.

## Optional OTP two-factor authentication

`Accounts` can make email OTP and authenticator-app TOTP available as optional
per-account second factors. Constructor settings control new enrollment; they do
not force every account to enroll unless `requireTwoFactor` is enabled:

```gpp
emailOTP: true,
totp: true,
requireTwoFactor: false,
otpKey: os.Getenv("GPP_ACCOUNTS_OTP_KEY"),
```

When either method is enabled, `otpKey` is required. Accounts converts the
string directly to bytes; it must contain at least 32 bytes. Keep it stable and
secret: it encrypts TOTP secrets and protects
stored OTP and recovery-code verifiers. Losing or rotating it requires users
to enroll TOTP again and invalidates outstanding challenges and recovery codes.
Disabling a method in configuration prevents new enrollments but does not stop
existing accounts from using that factor to sign in or remove it from settings.
`requireTwoFactor` defaults to false, allowing each account to opt in. When true,
every account must enroll at least one enabled method. After password
verification, an unenrolled account receives access only to the two-factor
setup flow and cannot receive a normal authenticated session until enrollment
is complete. Configuration is invalid if `requireTwoFactor` is true while both
methods are disabled.

The authenticated `/2fa` page is a control center with each factor's status
and direct email enable/disable actions. Disabling email OTP opens a
confirmation screen after the code is sent. Authenticator setup has its own
page at `/2fa/totp`, where it displays a QR code and manual secret/URI; a
valid code is required before activation. Authenticator disable confirmation
also has its own screen. Newly generated recovery codes are shown once and can
be downloaded from the enrollment screen. The `/2fa` control center shows the
remaining count and links to a password-confirmation flow for replacing and
downloading the set. Regeneration invalidates every unused code from the old
set; after download, the user returns to `/2fa`. The flow is also available as
`GET` and `POST /2fa/recovery-codes/regenerate`. The JSON status endpoint is
`GET /2fa/status`;
related JSON and form POST routes live under `/2fa/...`. Sessions authenticated
within the last ten minutes can
enroll or remove a factor without another password prompt; older sessions must
confirm the password for those changes.
Email OTP is sent through `_notify`. At sign-in, Accounts creates
a short-lived challenge after password verification and does not issue the
session until a factor or recovery code is accepted. Challenges and recovery
codes are single-use, attempts are rate-limited, and TOTP codes cannot be
replayed. The TOTP algorithm follows [RFC 6238](https://www.rfc-editor.org/rfc/rfc6238/).

Accounts does not expose a public lost-factor bypass. Applications that have a
separate, strong identity-proof process can call
`RecoverTwoFactor(ctx, accountID, authorize)` from their own recovery flow.
The required `authorize` callback must verify the account through that
application-owned process; a nil callback is rejected.
Approved recovery removes enrolled factors and recovery codes, clears pending
OTP challenges, revokes all cookie sessions and JWT refresh families, and
sends a security notification to the account email. The user must enroll a
factor again when `requireTwoFactor` is enabled.

## Session cookie configuration and optional JWT

The `sessionCookie` constructor argument takes `CookieOptions`, with defaults
`name="gpp_session"`, `domain=""`, `path="/"`, `secure=false`,
`sameSite="Lax"`, and a 30-day `maxAge`. Secure is applied automatically for
HTTPS requests and is required when SameSite is `None`; `secure=true` forces it
on. All Accounts cookies use the configured domain and SameSite policy. Session
tokens are random opaque values stored as hashes, so cookie sessions do not
need a separate signing secret. Cookie-session authentication remains the
default.

An optional string `jwtKey` constructor argument enables JWT authentication.
Accounts converts the string directly to bytes; it must contain at least 32
bytes. When omitted, JWT authentication is disabled.
Accounts supplies the issuer, audience, and token lifetimes internally: access
tokens last 15 minutes and refresh tokens last 30 days. The access token is
HS256 signed and checked for signature, issuer, audience, subject, issued-at,
and expiry. It contains no role claims; current roles are reloaded from the
configured table on each authenticated request. The JWT session ID identifies
a server-side refresh-token family, so revoking the family invalidates its
access tokens on their next request.

When JWT is enabled, the mount exposes:

- `POST /jwt` accepts JSON `{email, password}` and issues an access/refresh
  token pair (`access_token`, `token_type`, `expires_in`, `refresh_token`) after
  password verification. Existing account 2FA settings are
  honored; accounts with a configured factor receive a status-202 challenge
  response with available verification methods instead of tokens. When
  `requireTwoFactor` is enabled, unenrolled accounts receive a setup-only
  bearer session restricted to the factor setup routes.
- `POST /jwt/verify` accepts `{challenge_token, code}` and completes email OTP,
  TOTP, or recovery-code verification. Email OTP challenges are delivered by
  the `_notify` hook. A challenge expires after ten minutes and allows at
  most five failed attempts.
- `POST /jwt/refresh` accepts `{refresh_token}`. Refresh tokens are opaque,
  stored only as hashes, and rotated once. Replaying a consumed refresh token
  revokes all still-active refresh tokens in that family.
- `POST /jwt/revoke` accepts `{refresh_token}` and revokes the associated
  refresh-token family. Bearer access tokens then fail Accounts authentication.

Send tokens only over HTTPS. Keep refresh tokens secret and store them with
care. Browser cookie sessions retain their normal CSRF protection; bearer
requests do not use cookies and skip cookie CSRF validation.

## Redirect behavior

On an unauthenticated browser request to an `http.Auth` route, preserve the
original local request path and query as `returnTo` when redirecting to sign-in.
After sign-in, use that local return path if valid; otherwise use a local path
returned by `_afterSignin`, then fall back to `signInRedirect`.
By default, `signInRedirect` resolves to the Accounts mount root (`/account/`
when mounted at `/account`); set it explicitly to choose another local path.

After signup, a valid local `returnTo` takes precedence over a local redirect
returned by `_afterSignup`, which takes precedence over `signUpRedirect`. By
default, `signUpRedirect` resolves to the mounted verification page with the
submitted email and a check-your-inbox message (`/account/verify?notice=signup`
when mounted at `/account`). That page also provides a resend action. Set
`signUpRedirect` when the app needs a different destination; the hook can choose
a dynamic local destination after provisioning a business or other domain
entity. Signup type selection and redirect selection are separate inputs.

Reject absolute, protocol-relative, malformed, or otherwise non-local
`returnTo` values. Never redirect to an arbitrary URL supplied by a request.

## Security requirements

- Store only salted, slow password hashes; never plaintext passwords.
- Generate session and email tokens with a cryptographic random source and
  persist only token hashes.
- Use 30-day expiring sessions, rotate sessions on sign-in, and revoke them on
  sign-out and password reset. Password changes preserve only the session used
  to make the change.
- Use `HttpOnly`, `SameSite=Lax`, and `Secure` cookies when served over HTTPS.
- Protect state-changing browser forms against CSRF.
- The HTTP server validates CSRF centrally for every non-safe method on an
  `http.Auth` route. Public form routes validate their own CSRF tokens.
- Use expiring, single-use verification and reset tokens.
- Opening a verification link consumes its single-use token and shows whether
  verification succeeded. `/verify` without a token accepts an email to resend
  a verification link and returns the same response whether a pending account
  exists or not.
- Keep unknown-account and incorrect-password sign-in responses generic. When
  the password is correct but the account is unverified, explain that email
  verification is needed and link to the resend form with the email prefilled.
- Keep password-recovery responses generic so they do not disclose whether an
  account exists.
- Bound form requests to 1 MiB. Apply process-local per-IP throttles to sign-in
  (10/minute), sign-up (10/hour), verification/resend, and password
  recovery/reset, password changes, and account deletion (5/hour). Password
  recovery also applies a database-backed per-email limit; other distributed
  deployments still need an edge or shared rate limiter.
- Never accept role assignments from client-controlled fields.
- Authorization defaults to deny when the account service or role policy is
  unavailable or returns an error.

## Initial implementation boundary

The first version provides HTML form flows and a typed account identity,
configurable table names, signup type allowlisting, overridable hooks, an email
callback, and request-level authorization. Custom signup data remains
application-owned and is carried to hooks as form values.

Accounts uses an embedded view with a shared responsive card layout when no
page template matches the request path.
To control the page markup, define path templates in the hosting server's
`Template` or `TemplateFiles`. For an Accounts service mounted at `/account`,
`/account/` overrides the built-in profile, while names such as
`/account/signin` and `/account/signup` override those pages; unmatched pages
keep using the embedded view. Templates receive
the page model fields `Title`, `Message`, `Notice`, `Action`, `ActionBase`, `Kind`,
`CSRF`, `Type`, `Types`, `ReturnTo`, `Token`, `SignupFields`, `EmailOTP`,
`CurrentEmail`, `NeedsVerification`, `SignupType`, `ExpiresAt`,
`AllowEmailChange`, `Sessions`, and `MessageKind` for toast styling. When correct
credentials belong to an unverified account, sign-in redirects to the
verification page with the email shown for confirmation and a resend-only form.
See `examples/accounts.gpp` for a working customization.
