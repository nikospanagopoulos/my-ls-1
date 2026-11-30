#!/usr/bin/env bash
# check.sh - compare my-ls-1 with the real ls, for a list of argument sets.
# Usage: ./check.sh [directory]     (default: the current directory)
# It prints SAME or DIFF for every case: stdout, stderr and exit status are compared.
set -u
cd "${1:-.}" || exit 2
BIN="${MYLS:-$OLDPWD/my-ls-1}"
[ -x "$BIN" ] || { echo "build first: go build -o my-ls-1 ."; exit 2; }

fail=0
compare() {
	local expected got
	expected=$(env LC_ALL=C COLUMNS=80 ls "$@" 2>&1; echo "status=$?")
	got=$(env LC_ALL=C COLUMNS=80 "$BIN" "$@" 2>&1; echo "status=$?")
	if [ "$expected" == "$got" ]; then
		echo "SAME  ls $*"
	else
		echo "DIFF  ls $*"; fail=1
		diff <(echo "$expected") <(echo "$got") | head -5
	fi
}

for flags in "" -l -a -A -r -t -R -1 -C -la -lA -lt -ltr -lR -lRa -lat -lart -Rr -ltR -aR -tr -lrt; do
	compare $flags
	compare $flags .
done
compare -l /dev/null /etc/passwd
compare -l /dev
compare /nonexistent
compare -l /nonexistent .
compare --color=always
compare --color=always -l
compare --color=never -l
compare -R /usr/include
compare -- -l

[ $fail -eq 0 ] && echo "ALL SAME" || { echo "SOME DIFFS"; exit 1; }