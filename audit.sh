#!/usr/bin/env bash
# audit.sh - checks the points of the audit sheet that a machine can check.
# Run it from the root of the repository.
set -u
pass=0; failn=0
ok()   { echo "PASS  $1"; pass=$((pass+1)); }
bad()  { echo "FAIL  $1"; failn=$((failn+1)); }
check() { local name=$1; shift; if "$@" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi; }

check "go.mod exists" test -f go.mod
check "gofmt: nothing to format" test -z "$(gofmt -l .)"
check "go vet" go vet ./...
check "go test" go test ./...
check "builds" go build -o my-ls-1 .
check "no os/exec" bash -c '! grep -rn "\"os/exec\"" --include=*.go .'
check "only allowed packages" bash -c '
	allowed=" fmt os os/user strconv strings syscall time math/rand errors io/fs my-ls-1/internal "
	for pkg in $(go list -f "{{join .Imports \"\\n\"}}" ./... | sort -u); do
		case "$allowed" in *" $pkg "*) ;; *) echo "not allowed: $pkg"; exit 1;; esac
	done'
check "has tests" bash -c 'ls internal/*_test.go'

# The speed target of the subject. The first read of a big directory tree is
# slow because the disk is cold (the real ls is just as slow), so we warm the
# cache first, like you should before the audit.
ls -R "$HOME" >/dev/null 2>&1
start=$(date +%s.%N)
./my-ls-1 -R "$HOME" >/dev/null 2>&1
end=$(date +%s.%N)
if awk "BEGIN{exit !($end-$start < 1.5)}"; then ok "-R \$HOME in less than 1.5 s"; else bad "-R \$HOME is too slow"; fi

# Compare with the real ls.
if ./check.sh | grep -q "ALL SAME"; then ok "same output as ls (check.sh)"; else bad "output differs from ls (run ./check.sh)"; fi

echo "passed: $pass, failed: $failn"
[ $failn -eq 0 ]