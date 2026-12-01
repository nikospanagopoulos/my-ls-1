#!/usr/bin/env bash
# check.sh - compares my-ls-1 with the real ls on every case of the audit sheet
# and on many other flag combinations.
#
# Usage: ./check.sh            (build first: go build -o my-ls-1 .)
#
# The cases run inside a small directory tree that this script creates in a
# temporary folder, so the result does not depend on where you run it.
# For each case, stdout, stderr and the exit status are compared.
set -u
BIN="${MYLS:-$(cd "$(dirname "$0")" && pwd)/my-ls-1}"
[ -x "$BIN" ] || { echo "build first: go build -o my-ls-1 ."; exit 2; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 2

# --- the test tree -----------------------------------------------------------
mkdir -p top/sub1/deep top/sub2 ./-
touch file.txt other.log top/f1 top/.hidden top/sub1/a top/sub1/deep/z top/sub2/b ./-/inside
echo "some text" > top/sub1/big
# Same modification time everywhere, as the audit sheet asks for -alRrt.
touch -d "2026-01-01 10:00" top top/f1 top/.hidden top/sub1 top/sub1/a top/sub1/big \
	top/sub1/deep top/sub1/deep/z top/sub2 top/sub2/b
ln -s file.txt linkfile
ln -s top linkdir
ln -s nothing broken

fail=0
compare() {
	local expected got
	expected=$(env LC_ALL=C COLUMNS=80 ls "$@" 2>&1; echo "status=$?")
	got=$(env LC_ALL=C COLUMNS=80 "$BIN" "$@" 2>&1; echo "status=$?")
	if [ "$expected" == "$got" ]; then
		echo "SAME  ls $*"
	else
		echo "DIFF  ls $*"; fail=1
		diff <(echo "$expected") <(echo "$got") | head -6
	fi
}

echo "== the audit sheet"
compare                                   # no arguments
compare file.txt                          # a file
compare top                               # a directory
compare -l
compare -l file.txt
compare -l top
compare -l /usr/bin                       # symbolic links
(cd top && compare -R)                    # -R in a directory with folders
compare -a
compare -r
compare -t
compare -la
compare -l -t top
compare -lRr top
compare -l top -a file.txt
compare -lR top///sub1/// top/sub1/       # the number of "/" must be kept
compare -la /dev
compare -alRrt top                        # same modification time everywhere
compare -                                 # a file or directory called "-"
compare -- -
compare -l linkfile/
compare -l linkfile
compare -l linkdir/
compare -l linkdir

echo "== other combinations"
for flags in -A -1 -C -la -lA -lt -ltr -lR -lRa -lat -lart -Rr -ltR -aR -tr -lrt -lh -lah -lhR -lht; do
	compare $flags
	compare $flags top
done
compare /nonexistent
compare -l /nonexistent top
compare -R /usr/include
compare --color=always
compare --color=always -l top
compare --color=never -l
compare broken
compare -l broken

[ $fail -eq 0 ] && echo "ALL SAME" || { echo "SOME DIFFS"; exit 1; }