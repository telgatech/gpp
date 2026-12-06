# OAuth and OIDC

[Back to the `gpp/http` overview](/library/http).

OAuth 2.0 lets an application delegate authorization to an identity provider. OpenID Connect (OIDC) adds a standard identity layer to OAuth, so an application can receive a verified user identity as part of sign-in. `http.OAuth(...)` declares the provider once; `gpp/http` then creates the login and callback routes and runs the protocol flow.

For a built-in provider, the annotation supplies the provider's issuer and defaults:

```go
class App : http.Server @{
	http.OAuth(http.OAuthProvider.Google)
} {
	func _oauthLogin(ctx *http.Context, identity http.OAuthIdentity) error {
		user := findOrCreateUser(identity.Provider, identity.ID, identity.Email)
		session := createSession(user)
		setSessionCookie(ctx.Response, session)
		ctx.Redirect("/", 302)
		return nil
	}

	func _oauthError(ctx *http.Context, provider string, err error) {
		logOAuthFailure(provider, err)
		ctx.Redirect("/login?failed=1", 302)
	}
}
```

The provider configuration automatically reserves these routes:

| Route | What happens |
| --- | --- |
| `GET /auth/google` | Starts login, creates temporary state and PKCE values, adds an OIDC nonce when needed, and redirects the browser to Google. |
| `GET /auth/google/callback` | Checks the returned state, exchanges the authorization code, validates tokens and identity data, then calls `_oauthLogin` or `_oauthLoginWithToken`. |

The runtime also handles provider metadata discovery and callback URL construction. Its state cookie is temporary and protected with `HttpOnly`, `SameSite=Lax`, and `Secure` when the request is HTTPS. Set both credential variables for the selected provider in the service environment; the app reports a configuration error if either is missing.

| Built-in provider | Client ID variable | Client secret variable |
| --- | --- | --- |
| Google | `GOOGLE_CLIENT_ID` | `GOOGLE_CLIENT_SECRET` |
| Facebook | `FACEBOOK_CLIENT_ID` | `FACEBOOK_CLIENT_SECRET` |
| GitHub | `GITHUB_CLIENT_ID` | `GITHUB_CLIENT_SECRET` |
| Microsoft | `MICROSOFT_CLIENT_ID` | `MICROSOFT_CLIENT_SECRET` |
| Apple | `APPLE_CLIENT_ID` | `APPLE_CLIENT_SECRET` |

Keep the secret in your deployment's secret manager or environment configuration, not in source control.

You can request additional scopes or configure an issuer that is not one of the built-in providers:

```go
class App : http.Server @{
	http.OAuth(
		"company",
		"https://identity.example.com",
		"COMPANY_CLIENT_ID",
		"COMPANY_CLIENT_SECRET",
		"openid",
		"email",
	)
} {}
```

The `_oauthLogin` hook receives the normalized identity. Apps that need provider credentials can implement `_oauthLoginWithToken` instead; the framework calls that hook in place of `_oauthLogin`. `_oauthError` is the place to log or customize a failed login response. The library handles the protocol plumbing, while the application still decides whether the person maps to a local account, whether to create or link that account, how to establish its session, and what permissions the user receives. OAuth sign-in alone does not protect unrelated routes; apply application authorization through your session middleware or handler checks.
