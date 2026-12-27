# OAuth and OIDC

[Back to the `gpp/http` overview](/library/http/).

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

Provider sign-in supplies an identity; the application still maps it to a local
account, establishes its session, and authorizes protected routes.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/http`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class OAuthIdentity</code></p>
<div class="api-declaration-description">
<p>OAuthIdentity is the normalized identity delivered to an application's login hook.</p>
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
<td><code>Provider</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>ID</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Email</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Name</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Picture</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>EmailVerified</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>Claims</code></td>
<td><code>map[string]any</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class OAuthToken</code></p>
<div class="api-declaration-description">
<p>OAuthToken contains the provider credentials passed to _oauthLoginWithToken.</p>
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
<td><code>AccessToken</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>RefreshToken</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>TokenType</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Expiry</code></td>
<td><code>time.Time</code></td>
<td></td>
</tr>
<tr>
<td><code>Scopes</code></td>
<td><code>[]string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

### Enums

<div class="api-declaration-card">
<div class="api-declaration-header">
<p class="api-signature"><code>enum OAuthProvider string</code></p>
<div class="api-declaration-description">
<p>OAuthProvider names a built-in OAuth or OpenID Connect provider.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Values</strong></p>
<ul>
<li><code>Google = &quot;google&quot;</code></li>
<li><code>Facebook = &quot;facebook&quot;</code></li>
<li><code>GitHub = &quot;github&quot;</code></li>
<li><code>Microsoft = &quot;microsoft&quot;</code></li>
<li><code>Apple = &quot;apple&quot;</code></li>
</ul>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation OAuth(options ...any) on class</code></p>
<div class="api-signature-description">
<p>OAuth configures an identity provider and registers login and callback routes.
The runtime discovers provider metadata, uses state and PKCE (plus an OIDC
nonce when needed), validates the callback, and invokes the Server OAuth hooks.</p>
</div>
</div>

<!-- generated-library-api:end -->
