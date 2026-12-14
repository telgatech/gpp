#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
temp_root="$(mktemp -d "${TMPDIR:-/tmp}/gpp-example-smoke.XXXXXX")"
trap 'rm -rf "$temp_root"' EXIT
module_cache="$(go env GOMODCACHE)"

export GPP_CACHE="$temp_root/gpp-cache"
export GOCACHE="$temp_root/go-cache"
export GOMODCACHE="$module_cache"
export GIT_CONFIG_GLOBAL="$temp_root/gitconfig"
mkdir -p "$temp_root/bin"

# gpp init makes an initial commit, so give this isolated project a temporary
# identity without changing the user's Git configuration.
git config --global user.name "GPP example smoke test"
git config --global user.email "gpp-smoke@example.invalid"

echo "Building GPP compiler..."
(cd "$repo_root" && go build -o "$temp_root/bin/gpp" .)
gpp="$temp_root/bin/gpp"

project="$temp_root/project"
echo "Initializing temporary project..."
"$gpp" init -module example.com/gpp-example-smoke "$project"
cp -R "$repo_root/examples" "$project/examples"
cp -R "$repo_root/tests" "$project/tests"
cd "$project"

run_example() {
    local name="$1"
    shift
    echo "Running example: $name"
    "$gpp" run "$@" >"$temp_root/$name.log" 2>&1 || {
        cat "$temp_root/$name.log"
        echo "Example failed: $name" >&2
        return 1
    }
}

build_example() {
    local name="$1"
    shift
    echo "Building example: $name"
    "$gpp" build "$@" >"$temp_root/$name.log" 2>&1 || {
        cat "$temp_root/$name.log"
        echo "Example failed to build: $name" >&2
        return 1
    }
}

for source in examples/*.gpp; do
    example="$(basename "$source" .gpp)"
    case "$example" in
        foo.bar) continue ;;
        accounts|http|http_basic|oauth|sse|todo-app)
            # These examples start listeners; compile and link them here.
            build_example "$example" "$source"
            ;;
        testing)
            echo "Running GPP test example..."
            "$gpp" test "$source" >"$temp_root/testing.log" 2>&1 || {
                cat "$temp_root/testing.log"
                echo "Example tests failed" >&2
                exit 1
            }
            ;;
        foo) run_example "$example" "$source" examples/foo.bar.gpp ;;
        tpl) run_example "$example" "$source" examples/tpl_external.gpp.tpl ;;
        workflow) run_example "$example" "$source" -- seed ;;
        *) run_example "$example" "$source" ;;
    esac
done

echo "Running durable queue tests..."
"$gpp" test tests/queue.gpp >"$temp_root/queue-tests.log" 2>&1 || {
	cat "$temp_root/queue-tests.log"
	echo "Queue tests failed" >&2
	exit 1
}

echo "Running durable workflow tests..."
"$gpp" test tests/workflow.gpp >"$temp_root/workflow-tests.log" 2>&1 || {
	cat "$temp_root/workflow-tests.log"
	echo "Workflow tests failed" >&2
	exit 1
}

echo "Running cache tests..."
"$gpp" test tests/cache.gpp >"$temp_root/cache-tests.log" 2>&1 || {
	cat "$temp_root/cache-tests.log"
	echo "Cache tests failed" >&2
	exit 1
}

echo "Running Accounts tests..."
"$gpp" test tests/accounts.gpp >"$temp_root/accounts-tests.log" 2>&1 || {
	cat "$temp_root/accounts-tests.log"
	echo "Accounts tests failed" >&2
	exit 1
}

echo "Running HTTP flash tests..."
"$gpp" test tests/http_flash.gpp >"$temp_root/http-flash-tests.log" 2>&1 || {
	cat "$temp_root/http-flash-tests.log"
	echo "HTTP flash tests failed" >&2
	exit 1
}

echo "Running container tests..."
"$gpp" test tests/containers.gpp >"$temp_root/container-tests.log" 2>&1 || {
	cat "$temp_root/container-tests.log"
	echo "Container tests failed" >&2
	exit 1
}

run_example packages examples/packages/people.gpp examples/packages/main.gpp
run_example interop-go-from-gpp examples/interop/go_from_gpp
run_example interop-go-imports-gpp examples/interop/go_imports_gpp

echo "Checking Go-only project with Go and GPP commands..."
(
    cd examples/interop/go_project
    go test ./... >"$temp_root/go-project-go-test.log" 2>&1 || {
        cat "$temp_root/go-project-go-test.log"
        echo "Go-only project failed go test" >&2
        exit 1
    }
    "$gpp" test ./... >"$temp_root/go-project-gpp-test.log" 2>&1 || {
        cat "$temp_root/go-project-gpp-test.log"
        echo "Go-only project failed gpp test" >&2
        exit 1
    }
    go build -o "$temp_root/go-project-go" ./cmd/shop >"$temp_root/go-project-go-build.log" 2>&1 || {
        cat "$temp_root/go-project-go-build.log"
        echo "Go-only project failed go build" >&2
        exit 1
    }
    "$gpp" build -o "$temp_root/go-project-gpp" ./cmd/shop >"$temp_root/go-project-gpp-build.log" 2>&1 || {
        cat "$temp_root/go-project-gpp-build.log"
        echo "Go-only project failed gpp build" >&2
        exit 1
    }
    "$temp_root/go-project-go" >"$temp_root/go-project-go-run.log"
    "$gpp" run ./cmd/shop >"$temp_root/go-project-gpp-run.log"
)
diff -u "$temp_root/go-project-go-run.log" "$temp_root/go-project-gpp-run.log"
grep -Fqx '3 featured items; total $24.00' "$temp_root/go-project-gpp-run.log"

echo "All GPP examples passed."
