# `gpp/exp/http`

This experimental package provides an HTTP client and a mountable Accounts service. The server API, request context, and annotations remain in [`gpp/http`](./http).

## HTTP client

`gpp/exp/http.Client` wraps Go's `net/http.Client` with a cookie jar and typed JSON
helpers. Each client has its own cookie jar by default, so cookies set by one
response are sent on later requests to the same site:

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
summary := client.Get[struct(name: string, level: int)]("/users/summary")
print(summary.name, summary.level)
```

Without a type argument, `Get` and `Post` return raw responses. With `[T]`,
they decode JSON into `T`. Request contexts are optional; omit the final
context argument to use `context.Background()`, or pass one to control
cancellation and deadlines:

```gpp
import (
    "context"
    "time"
)

ctx, cancel := context.WithTimeout(context.Background(), 3 * time.Second)
defer cancel()
user := client.Get[User]("/users/1", ctx)
```

`Get[T]`, `Post[T]`, and `DoJSON[T]` decode successful JSON responses into the
requested type, including anonymous struct types whose fields retain their
declared types. Anonymous struct request values are encoded with their field
names. A non-2xx response becomes an error that includes the
status and up to 4 KiB of its body. As with other GPP calls that return errors,
an unhandled error is raised automatically. `SetTimeout` accepts a
`time.Duration`; zero leaves the request without a total timeout. Set the
transport, timeout, and cookie jar before using the client concurrently. The
timeout can also be changed later with `SetTimeout`. `BaseURL` must be an
absolute HTTP or HTTPS URL without a query or fragment. Relative paths are
resolved under its path prefix, so `/users/1` with a base of
`https://api.example.com/v1` requests `/v1/users/1`. Absolute request URLs
bypass the base URL. Use `SetBaseURL` to change the base later.

For requests that need custom methods or headers, use `Do` with a normal
`net/http.Request`. `Get`, `Post`, `PostForm`, and `Upload` return the raw
`net/http.Response`; check its status and close `Body` when finished. Raw `Post`
accepts a content type and an `io.Reader` body:

```gpp
import (
    "strings"
    http "gpp/exp/http"
)

client := http.Client()
postResponse := client.Post(apiURL, "text/plain", strings.NewReader("hello"))
defer postResponse.Body.Close()

formResponse := client.PostForm(apiURL, struct(name: "Ada", level: 3))
defer formResponse.Body.Close()

uploadResponse := client.Upload(
    uploadURL,
    struct(description: "report"),
    map[string]string{"file": "./report.pdf"},
)
defer uploadResponse.Body.Close()
```

`PostForm` and `Upload` accept anonymous structs for form fields. Each field
name becomes its form key, and its value is formatted as text at the HTTP
boundary. Slice fields produce repeated form values. The file map passed to
`Upload` maps file field names to paths; each path's base name is used as the
uploaded filename. Use `url.Values` with `PostForm`, or `UploadFiles` with
`url.Values` and `[]*http.UploadFile`, when you need repeated values or custom
filenames. Both upload methods stream files from disk. The client does not
retry requests automatically; applications can decide whether a request is
safe to retry.

## Accounts

`gpp/exp/http.Accounts` is an experimental mountable service for password
sign-up, sign-in, email verification, password recovery, account deletion,
sessions, and role checks. Email address changes are optional. It mounts on a
stable `gpp/http.Server`; the shared request identity remains `http.Account` on
`http.Context`.

```gpp
import (
    "database/sql"
    exphttp "gpp/exp/http"
    http "gpp/http"
)

class AppAccounts : exphttp.Accounts {
    func _notify(email string, action string, data map[string]any) error {
        // Deliver or enqueue with the application's provider.
        return sendEmail(email, action, data)
    }
}

class App : http.Server {
    func init(db *sql.DB, baseURL string) {
        this.BaseURL = baseURL
        this.Mount(AppAccounts(
            db: db,
            signupTypes: string["person", "business"],
            allowEmailChange: true,
        ), "/account")
    }
}

app := App(db: db, baseURL: "https://example.com")
```

Accounts supplies an authenticated profile page at the mount root (`/account/`;
`/account` redirects there). Its built-in pages share a responsive card layout
and use Pico CSS 2.1.1 from jsDelivr. Allow that stylesheet in your content
security policy or provide matching server templates and host the stylesheet
locally. Sign-in defaults to the profile page; signup defaults to the
verification page with a check-your-inbox message and resend action. To use the
site's design, define path templates in the server's `Template` or
`TemplateFiles`; a service mounted at `/account` can
override the profile with `/account/` and pages such as
`/account/signin` and `/account/signup`. The page model exposes
`Title`, `Message`, `Action`, `ActionBase`, `Kind`, `CSRF`, `Type`, `Types`,
`ReturnTo`, `Token`, `CurrentEmail`, `SignupType`, `ExpiresAt`,
`AllowEmailChange`, `MessageKind`, and `Sessions`, plus fields used by the
email-change and OTP pages. `allowEmailChange` defaults to `false`;
set it to `true` to show the email-change action and enable those routes.
Unmatched Accounts pages keep their built-in views. The
[Accounts example](https://github.com/telgatech/gpp/blob/main/build/examples/accounts.gpp)
uses the built-in pages; define matching server templates only when you want to
replace them with the site's design.

You can subclass `exphttp.Accounts` and add application routes. A GET route
annotated with both `http.Title` and `http.Description` is added to the built-in
`/account/` page automatically; keep `http.Auth` on the handler to require a
signed-in account:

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

Repeat the `http.Mountable` and `http.CacheControl("no-store")` annotations on
the concrete subclass before mounting it; class annotations are not inherited.
The link path is the mounted Accounts path plus the route path. Routes without
both metadata annotations remain available but do not appear in the profile.

On an authenticated route, `ctx.Account` contains the account identity and
`ctx.Session` contains safe session metadata (`CreatedAt` and `ExpiresAt`). The
session cookie token is not exposed on either value.

The database handle is required. Override `_notify` on an `Accounts` subclass
to handle each email address, action name, and optional data map. Your hook can deliver,
render, enqueue, or otherwise handle the message; GPP does not bundle email
providers. The default hook returns an error, so implement it before enabling
flows that send notifications. `BaseURL` on the hosting
server is optional. When set, it is the canonical scheme and host for absolute
email links and a scheme fallback for same-origin checks. When omitted, Accounts
uses the current request's scheme and host for links, so `Listen(0)` works with
its dynamically assigned port. Set `BaseURL` for public deployments to pin the
email-link host, or behind a reverse proxy or when the public host differs from
the request host. Cookie-backed form submissions validate a CSRF token. Supplied `Origin`
or `Referer` headers must match the current request's host and effective scheme
or the configured public `BaseURL`. Bearer-token requests do not use CSRF
validation.
Table names,
redirects, session cookie options, rate-limit table, and signup types have
defaults. Password recovery is limited per email using the database-backed
`rateLimitsTable`; other request throttles are process-local and still need an
edge or shared limiter in a multi-instance deployment. Accounts invokes
`_notify` synchronously for verification, welcome, password-reset,
password-reset-completion, password-changed, and account-deletion messages.
The `action` identifies the event (for example, `accounts.verify` or
`accounts.password-reset`). The `data` map carries event-specific values such
as the verification or reset URL, which the hook can render with application
templates or pass to a delivery service.

Accounts currently uses these action names:

- `accounts.signin-otp`: `Code`, `ExpiresIn`
- `accounts.verify`: `VerificationURL`
- `accounts.welcome`: no additional data
- `accounts.password-reset`: `ResetURL`
- `accounts.password-reset-complete`, `accounts.password-changed`,
  `accounts.two-factor-reset`, and `accounts.deleted`: no additional data
- `accounts.email-change-confirm`: `CurrentEmail`, `ConfirmURL`
- `accounts.email-changed`: `NewEmail` when sent to the old address, or
  `OldEmail` when sent to the new address

Subclass `exphttp.Accounts` to override hooks: `_afterForgot` receives the
service-generated reset URL for additional application work, and
`_afterPasswordChange` runs after a password update commits. The built-in
`GET /password` and `POST /password` routes require authentication,
current-password confirmation, CSRF validation, and a matching new-password
confirmation. They preserve the current session, revoke other sessions,
invalidate pending reset links, and send a password-changed email. Password
validation failures return to the form with a red error toast.
`GET /email/change` and `POST /email/change` start a change after confirming
the current password. The new address is updated only after the one-time link
is confirmed with `POST /email/confirm`; Accounts notifies both addresses and
revokes existing sessions on completion.
`GET /sessions` shows active cookie and JWT sessions for the signed-in account;
`POST /sessions/revoke` signs out one of them, while
`POST /sessions/revoke-all` signs out every session, including the current one.
The list never exposes session credentials, and revocation is scoped to the
current account.
Accounts has no public lost-factor bypass. An application that has a separate
identity-proof flow can call `RecoverTwoFactor(ctx, accountID, authorize)`;
the required callback must approve the verified account. Recovery removes
configured factors and recovery codes, invalidates challenges and sessions,
and emails a security notice.
`_beforeDeleteAccount`, `_deleteAccountData`, and `_afterDeleteAccount` control
app cleanup around account deletion. Deletion requires a signed-in session,
CSRF validation, and password confirmation. See
[`examples/accounts.gpp`](https://github.com/telgatech/gpp/blob/main/build/examples/accounts.gpp)
and the [Accounts specification](/reference/specifications/std.exp.http.accounts).

Accounts can also offer email one-time codes and authenticator-app TOTP as
second factors. Configure availability when constructing the service:

```gpp
exphttp.Accounts(
    db: db,
    emailOTP: true,
    totp: true,
    otpKey: os.Getenv("GPP_ACCOUNTS_OTP_KEY"),
)
```

Each account opts in by default. Set `requireTwoFactor: true` to require every
account to enroll at least one enabled method before accessing protected routes.
Unenrolled users can sign in with their password only to complete enrollment.
`otpKey` is converted directly from a string to bytes; it must contain at least
32 bytes and remain stable. It encrypts authenticator secrets and protects stored OTP and
recovery-code verifiers. The `_notify` hook receives `accounts.signin-otp`
with the code and expiry in its data map. TOTP enrollment shows a QR code for an authenticator app,
with the secret available for manual setup, then requires a valid code to
activate it. Existing enrollments remain valid if a method is later disabled
for new enrollment.
The built-in `/account/2fa` page is a control center with email OTP
enable/disable actions and the authenticator's setup link. Email removal asks
for a confirmation code; authenticator setup and removal use their own screens.
Recovery codes appear once after enrollment, with a download button. The
`/account/2fa` control center shows how many remain and links to a password
confirmation flow for replacing them. Regeneration invalidates every unused
old code; downloading the replacement set returns the user to `/account/2fa`.
Recently signed-in users can configure factors without being asked for their
password again; older sessions must confirm it. The JSON status endpoint is
`GET /account/2fa/status`, with related JSON and form POST routes under
`/account/2fa/email/` and `/account/2fa/totp/`; applications can build their own
settings UI around those endpoints. Email OTP notifications use the
`accounts.signin-otp` action with `Code` and `ExpiresIn` data.

### Session cookies and JWT

`sessionCookie` customizes the browser session cookie. Its defaults are
`name: "gpp_session"`, `path: "/"`, `sameSite: "Lax"`, a 30-day lifetime, and
no explicit domain. `Secure` is enabled automatically for HTTPS requests and
when `sameSite` is `"None"`; setting it to `true` forces Secure on. Session
cookies are cryptographically random opaque values stored only as hashes, so
cookie sessions do not need a separate signing secret. For example:

```gpp
sessionCookie: exphttp.CookieOptions(
    name: "acme_session",
    domain: ".example.com",
    path: "/",
    secure: true,
    sameSite: "Lax",
    maxAge: 30 * 24 * time.Hour,
),
```

JWT bearer authentication is optional. Pass a stable string signing key of at
least 32 bytes; Accounts converts it directly to bytes and supplies the issuer,
audience, and token lifetimes:

```gpp
jwtKey: os.Getenv("ACCOUNTS_JWT_KEY"),
```

With JWT configured, `POST /account/jwt` accepts JSON `{email, password}` and
returns `{access_token, token_type, expires_in, refresh_token}`. If the account
has opted into email OTP or TOTP, it returns a short-lived challenge instead;
the response has status 202 and lists the available verification methods.
Complete it with `POST /account/jwt/verify` and
`{challenge_token, code}`. When `requireTwoFactor` is enabled, an account that
has not enrolled a factor receives a setup-only bearer session, restricted to
`/account/2fa` setup routes.
Refresh with `POST /account/jwt/refresh` and `{refresh_token}`. Refresh tokens
are single-use: reuse revokes the token family. `POST /account/jwt/revoke`
revokes that family. Send access tokens as `Authorization: Bearer <access-token>`.
The same `http.Auth` middleware then sets `ctx.Account` and `ctx.Session`; roles
are loaded from the database for each request rather than trusted from token
claims. Applications should send these endpoints and bearer requests over
HTTPS and store refresh tokens with the same care as passwords.
