# Installation

Install the GPP command-line tool, then create and run a starter project.

## Requirements

- Go 1.27 or newer

<div class="install-options">
  <section class="install-card">
    <div class="install-card-heading">
      <img src="/homebrew.svg" width="32" height="32" alt="Homebrew icon">
      <h3>Homebrew</h3>
    </div>
    <ol>
      <li><a href="https://brew.sh/">Install Homebrew</a> if needed.</li>
      <li>Add the GPP tap: <pre><code>brew tap telgatech/gpp</code></pre></li>
      <li>Install GPP and verify it: <pre><code>brew install --HEAD telgatech/gpp/gpp
gpp version</code></pre></li>
      <li>Update to the latest commit on <code>main</code>: <pre><code>brew update
brew upgrade --fetch-HEAD telgatech/gpp/gpp</code></pre></li>
    </ol>
    <p>The formula currently tracks <code>main</code>, so <code>--HEAD</code> is required until a versioned release. Homebrew Core also has an unrelated formula named <code>gpp</code>; uninstall it first if present, since Homebrew cannot install both same-named formulae side by side.</p>
  </section>
  <section class="install-card">
    <div class="install-card-heading">
      <img src="/go.svg" width="32" height="32" alt="Go icon">
      <h3>Go install</h3>
    </div>
    <p>For Go developers who already have Go 1.27 or newer and want to try GPP quickly:</p>
    <pre><code>go install github.com/telgatech/gpp@main</code></pre>
    <p>Check the installation with <code>gpp version</code>.</p>
  </section>
</div>

Try the command:

```bash
gpp version
```

If your terminal says it can't find `gpp`, add Go's install directory to your
`PATH` using the steps below.

::: details Troubleshooting: `gpp` command not found

`go install` puts the `gpp` executable in `GOBIN` when that variable is set;
otherwise it uses `GOPATH/bin`. With Go's default settings, this is `~/go/bin`
on macOS and Linux, and `%USERPROFILE%\go\bin` on Windows. Check the actual
location with `go env GOBIN GOPATH`.

**Windows:** In PowerShell, print the directory Go uses:

```powershell
$goBin = (go env GOBIN)
if (-not $goBin) { $goBin = Join-Path (go env GOPATH) 'bin' }
$goBin
```

Copy the printed path. Open **Edit environment variables for your account** from
the Start menu, select **Path** under **User variables**, choose **Edit** →
**New**, and paste the path. Open a new terminal for the change to take effect.

**macOS and Linux:** Add these lines to your shell startup file, then open a new
terminal (or source the file):

```bash
goBin="$(go env GOBIN)"
[ -n "$goBin" ] || goBin="$(go env GOPATH)/bin"
export PATH="$goBin:$PATH"
```

Use `~/.zshrc` for the default shell on macOS, or `~/.bashrc` for Bash on Linux
(some login shells use `~/.bash_profile` instead).

:::

## Editor support

Install the [GPP VS Code extension](
https://marketplace.visualstudio.com/items?itemName=telgatech.telga-goplusplus-vscode
) for syntax highlighting and snippets in `.gpp` and `.gpp.tpl` files. With
the GPP CLI installed, it also provides language-server features, formatting,
and project commands.

## Create a project

Start with a project directory:

```bash
gpp init hello
cd hello
```

`gpp init` creates a starter project with `main.gpp` and a Go module.

The generated `main.gpp` contains:

```go
import "fmt"

func main() {
	fmt.Println("Hello from GPP")
}
```

Run the starter project:

```bash
gpp run
```

Build a native executable:

```bash
gpp build
./hello
```

