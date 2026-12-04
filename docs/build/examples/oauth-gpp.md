# OAuth and OIDC

the bundled `gpp/http` OAuth/OIDC login flow with a built-in provider, PKCE, callback state, normalized identity, and login/error hooks.

Run it from the repository root:

```bash
gpp run examples/oauth.gpp
```

## `oauth.gpp`

```go
package main

import (
	"fmt"
	http "gpp/http"
	stdhttp "net/http"
)

// This example demonstrates the framework-owned OAuth/OIDC login flow.
// Set GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET before running it.
class App : http.Server @{http.OAuth(http.OAuthProvider.Google)} {
	func _oauthLogin(ctx *http.Context, identity http.OAuthIdentity) error {
		fmt.Println("authenticated", identity.Provider, identity.ID, identity.Email)
		ctx.Redirect("/", 302)
		return nil
	}

	func _oauthError(ctx *http.Context, provider string, err error) {
		fmt.Println("OAuth failed", provider, err)
		ctx.Text(400, "login failed")
	}
}

func main() {
	try {
		app := App()
		app.Listen(port: 0, ips: string["127.0.0.1"])
	} catch err {
		if err != stdhttp.ErrServerClosed {
			fmt.Println("OAuth example:", err)
		}
	}
}
```
