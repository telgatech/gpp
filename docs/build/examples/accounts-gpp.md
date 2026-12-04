# User accounts

an experimental SQLite-backed `gpp/exp/http.Accounts` service with an application `_notify` hook, automatic verification/welcome/reset/deletion emails, account lifecycle hooks, a sign-in aware landing page, and a profile page with password management. It uses a server-configured admin policy. It can enable email OTP and authenticator TOTP with a stable `GPP_ACCOUNTS_OTP_KEY`, require enrollment app-wide with `GPP_ACCOUNTS_REQUIRE_2FA=true`, and enable optional JWT bearer sign-in with `GPP_ACCOUNTS_JWT_KEY`. The example prints notifications to the console; run it with `GPP_ADMIN_EMAIL=you@example.com`.

Run it from the repository root:

```bash
gpp run examples/accounts.gpp
```

## `accounts.gpp`

```go
// Run with `gpp run examples/accounts.gpp` and open the URL printed at startup.
// Sign up to try the account flow. Account data persists in ./accounts-example.db.
// This example uses fixed local-only keys so OTP, TOTP, and JWT work out of
// the box. Replace them with stable secrets from the environment or a secret
// manager before deployment. The _notify hook prints email contents and OTPs.
// POST JSON credentials to /account/jwt to try JWT bearer sign-in.
// Visit /account/2fa to enroll email codes or an authenticator app. Save the
// recovery codes shown after enrollment; sign-in accepts one if needed.
// Set GPP_ACCOUNTS_REQUIRE_2FA=true to require enrollment before protected routes.
package main

import (
	"database/sql"
	"fmt"
	exphttp "gpp/exp/http"
	http "gpp/http"
	"html/template"
	_ "modernc.org/sqlite"
)

// ExampleAccounts shows how titled, authenticated GET routes become entries
// on the built-in /account/ page.
class ExampleAccounts : exphttp.Accounts @{http.Mountable, http.CacheControl("no-store")} {
	func _notify(email string, action string, data map[string]any) error {
		fmt.Println("\nNotification {{action}} for {{email}}: {{data}}\n")
		return nil
	}

	func init(db *sql.DB, jwtKey string, otpKey string) {
		super(db: db,
			signupTypes: string["person", "business"],
			allowEmailChange: true,
			jwtKey: jwtKey,
			emailOTP: otpKey != "",
			totp: otpKey != "",
			requireTwoFactor: true,
			otpKey: otpKey,
		)
	}

	func Settings(ctx *http.Context) error @{http.GET("/settings"), http.Auth, http.Title("Settings"), http.Description("Manage your application settings.")} {
		return ctx.Text(200, "replace with a proper template for application settings")
	}

	func Notifications(ctx *http.Context) error @{http.GET("/notifications"), http.Auth, http.Title("Notifications"), http.Description("Choose which updates you receive.")} {
		return ctx.Text(200, "replace with a proper template for notification preferences")
	}

	func Plan(ctx *http.Context) error @{http.GET("/plan"), http.Auth, http.Title("Plan"), http.Description("Review your current plan and billing details.")} {
		return ctx.Text(200, "replace with a proper template for plan and billing")
	}
}

class App : http.Server {
	db *sql.DB

	func _afterInit() {
		this.Template = parseTemplate()
		this.db = sql.Open("sqlite", "accounts-example.db")
		this.db.SetMaxOpenConns(1)
		otpKey := "local-only-otp-key-change-before-deploy-0001"
		jwtKey := "local-only-jwt-key-change-before-deploy-0001"
		this.Mount(ExampleAccounts(this.db, jwtKey, otpKey), "/account")
	}

	func parseTemplate() *template.Template {
		return template.New("accounts").Parse(`
        {{define "/"}}
            <!doctype html>
            <html lang="en" data-theme="light">
            <head>
            <meta charset="utf-8">
            <meta name="viewport" content="width=device-width, initial-scale=1">
            <title>Acme Accounts</title>
            <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@picocss/pico@2.1.1/css/pico.min.css">
            <style>:root{color-scheme:light;--pico-primary:#145cc5;--pico-primary-background:#145cc5;--pico-primary-border:#145cc5;--pico-primary-hover:#104fa8;--pico-primary-hover-background:#104fa8;--pico-primary-hover-border:#104fa8;--pico-primary-inverse:#fff;--pico-background-color:#f4f7fb;--pico-border-radius:.65rem} body{margin:0;background:#f4f7fb} header{display:flex;justify-content:space-between;align-items:center;padding:.8rem max(1rem,calc((100% - 64rem)/2));background:#fff;border-bottom:1px solid #e1e7ef} .brand{font-size:1.15rem;font-weight:700;text-decoration:none} nav{display:flex;align-items:center;gap:.6rem}nav form{margin:0} nav button{width:auto;margin-bottom:0} main.container{width:100%;max-width:68rem;box-sizing:border-box;margin-inline:auto;padding:5rem 1.5rem} .hero{max-width:42rem}.eyebrow{color:var(--pico-primary);font-weight:700;text-transform:uppercase;letter-spacing:.08em}.hero h1{font-size:clamp(2.5rem,6vw,4.5rem);line-height:1.05;margin:.8rem 0}.hero p{font-size:1.2rem;line-height:1.6;color:var(--pico-muted-color)} .actions{display:flex;gap:.8rem;margin-top:2rem;flex-wrap:wrap}a[role=button]{width:auto;text-decoration:none} @media(max-width:600px){header{align-items:flex-start;gap:.75rem;flex-direction:column}nav{flex-wrap:wrap}main.container{padding:2.5rem 1rem}} </style>
            </head>
            <body><header><a class="brand" href="/">Acme</a><nav>{{if .Email}}<a href="/account/">My account</a><form method="post" action="/account/signout"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="button secondary">Sign out</button></form>{{else}}<a href="/account/signin">Sign in</a><a role="button" class="button" href="/account/signup">Create account</a>{{end}}</nav></header>
            <main class="container"><section class="hero"><div class="eyebrow">Acme Accounts</div>{{if .Email}}<h1>Welcome back.</h1><p>You’re signed in as {{.Email}}. Your account and security settings are ready when you need them.</p><div class="actions"><a role="button" class="button" href="/account/">Manage your account</a></div>{{else}}<h1>Your account, made simple.</h1><p>Create an account to get started, or sign in to continue where you left off.</p><div class="actions"><a role="button" class="button" href="/account/signup">Create account</a><a role="button" class="button secondary" href="/account/signin">Sign in</a></div>{{end}}</section></main></body></html>
        {{end}}
		`)
	}

	func Home(ctx *http.Context) error @{http.GET("/")} {
		page := struct(Email: "", CSRF: ctx.CSRFToken)
		if ctx.Account != nil {
			page.Email = ctx.Account.Email
		}
		return ctx.HTML(200, page)
	}

	func _beforeShutdown() error {
		return this.db.Close()
	}
}

func main() {
	try {
		App().Listen()
	} catch err {
		fmt.Println("Accounts example:", err)
	}
}
```
