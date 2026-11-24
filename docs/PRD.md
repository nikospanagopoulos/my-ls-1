# PRD — my-ls-1
*Team: npanagopoul (Coder A), dsakkas (Coder B) | Zone01 Athens*
*Scope: core (`-l -R -a -r -t`) + audit bonuses (colors, extra flags, tests, good practices, speed)*

---

## 1. What We're Building and Why

`my-ls-1` is a Go program that behaves like the Unix command `ls`: it lists the files and folders of the paths given on the command line (or of the current directory when none is given), with the flags `-l`, `-R`, `-a`, `-r`, `-t` and any combination of them.

The hard part of this project is not an algorithm. It is **knowing what `ls` really does**: what the operating system stores about a file (`stat`), how a directory is read, in which order things are printed, and how `-l` formats every column. The audit compares our output with the system `ls`, so "almost the same" fails.

We ship:

- **Core**: argument parsing, listing, sorting, `-R`, and a `-l` output identical to the system command
- **Error behaviour like `ls`**: same messages on stderr, same exit status
- **Bonus (audit)**: colors like `ls`, extra flags, a test file with tests for each case, speed (`-R ~` in under 1.5 s)

**Design goals, in priority order:**

1. **Correctness against the audit**: every audit command gives the same output as the GNU `ls` on Linux, byte for byte.
2. **Never crash**: no input makes the program panic. Errors are reported the way `ls` reports them.
3. **Learnable architecture**: small files with one job each, connected by contracts agreed before coding.
4. **Fast by design**: we read what we need and nothing more (section 10).

**Allowed packages** (from the subject): `fmt`, `os`, `os/user`, `strconv`, `strings`, `syscall`, `time`, `math/rand`, `errors`, `io/fs`.

Consequences we must plan for from day one:

- `os/exec` is forbidden in the whole codebase, **tests included**. We never call the system `ls` from Go code.
- `sort`, `slices`, `bufio`, `io`, `bytes`, `unicode` and `path/filepath` are **not on the list**. We write our own sort (section 6.3) and join paths with plain strings.
- The `testing` package is used in `*_test.go` files only (the subject recommends unit tests).

---

## 2. Design Principles

- **One job per file.** Argument parsing does not touch the disk. Sorting does not format. Formatting does not read directories.
- **Contracts first.** The types and function signatures in section 8 are agreed before anyone writes a function body. Changing a contract needs both coders.
- **Never crash.** Every function that can fail returns an `error`. No `panic`, no `log.Fatal`, no `os.Exit` outside `main`.
- **Only `main` prints.** The `ls` package returns the text for stdout, the text for stderr and an exit status. `main` writes them and exits. This is what makes the whole program testable without a terminal.
- **Deterministic output.** Same input, same output, every run. Nothing the user can see depends on Go `map` order.
- **Check by machine, not by eye.** `audit.sh` runs the audit commands with both the system `ls` and our program and diffs them (section 12).
- **Time is injected.** Nothing inside the package calls `time.Now()`; the "now" comes from `Env`. Otherwise the `-l` date column cannot be tested.
- **Platform code is isolated.** Everything that reads the operating system's `stat` data lives in one small file, `stat.go`. It is written for **Linux only**.
- **No concurrency.** The pipeline is strictly sequential (section 11).
- **The reference is GNU `ls` on Linux.** The audit runs on Linux. The macOS `ls` is a different program (section 14).

---

## 3. Command Line

Usage: `./my-ls-1 [flags] [paths...]` (also `go run . [flags] [paths...]`)

### 3.1 Mandatory flags

| Flag | Meaning |
|---|---|
| `-l` | long format: type and permissions, link count, owner, group, size, modification time, name |
| `-R` | list sub-directories recursively |
| `-a` | do not hide entries that start with `.` (this includes `.` and `..`) |
| `-r` | reverse the order |
| `-t` | sort by modification time, newest first |

### 3.2 Parsing rules (the same as `ls`)

1. An argument that starts with `-` and has more than one character is a **group of flags**. Each character after the `-` is one flag: `-lRr` means `-l -R -r`.
2. Flags can come **before, between or after** the paths: `ls -l dir -a file` is valid and means `-l -a dir file`.
3. `--` ends the flags. Everything after it is a path, even if it starts with `-`.
4. A single `-` is a **path** (a file or directory named `-`), not a flag.
5. The same flag can be repeated.
6. An unknown flag is an error: nothing is listed (section 9).
7. No path means `.` (the current directory).

### 3.3 Bonus flags (planned, see section 13)

`-1` · `-A` · `-d` · `-p` · `-F` · `-C` · `-S` · `-h` · `-s` · `-i` · `-n` · `-u` · `--color[=WHEN]`

Long options (`--all`, `--help`, ...) other than `--color` are out of scope (section 17).

---

## 4. Output Formats

### 4.1 Names only (no `-l`)

Version 1 prints **one name per line**. This is what `ls` does when its output is not a terminal. In a terminal the real `ls` prints names in columns; our column layout is card LS-17.

```
$ ls
Apple
Zebra
apple
banana
file.txt
mydir
mylink
```

### 4.2 Long format (`-l`)

```
total 8
-rw-r--r-- 1 nikos nikos    6 Nov 24 16:27 file.txt
drwxr-xr-x 2 nikos nikos 4096 Nov 24 16:29 mydir
lrwxrwxrwx 1 nikos nikos    5 Nov 24 16:30 mylink -> mydir
```

| # | Column | Notes |
|---|---|---|
| 1 | Type and permissions | 10 characters, section 5.6 |
| 2 | Link count | right-aligned |
| 3 | Owner | name, left-aligned; the number if there is no name |
| 4 | Group | name, left-aligned; the number if there is no name |
| 5 | Size in bytes | right-aligned; for device files `major, minor` instead |
| 6 | Modification time | `Nov 24 16:27` or `Nov 24  2025` |
| 7 | Name | symbolic links: `name -> target` |

Columns are separated by one space. The widths are computed **per listing** (per directory, or for the group of file paths).

### 4.3 Several paths, and headers

Paths that are files come first, then each directory with a header. A blank line separates the blocks.

```
$ ls file1 dir1 dir2
file1

dir1:
x

dir2:
y
```

A header `name:` is printed when there is more than one path **or** `-R` is used (also for a single directory). The header shows the path **exactly as typed**.

### 4.4 Recursive (`-R`)

```
$ ls -R
.:
a
b

./a:
x
```

A sub-directory's header is its parent's path, a `/` (unless the parent already ends with `/`), and its name. Repeated slashes typed by the user are kept (`a///b///c:`).

---

## 5. Listing Rules

All rules below describe the GNU `ls` on Linux. Items marked *(verify)* must be confirmed by an experiment on the real `ls` while the card is done, then written into the test.

### 5.1 Paths (operands)

- Each path is looked at with `lstat` (the link itself), except in the two cases of 5.5.
- A path that does not exist is reported on stderr (section 9); the other paths are still listed.
- File paths are listed first, as a group, **printed as typed** (`dir/file.txt` stays `dir/file.txt`). Directory paths follow, each with its own block.
- File paths and directory paths are each **sorted** with the same rules as entries (5.3).
- For file paths in `-l` mode, no `total` line is printed.

### 5.2 Hidden entries

- Names starting with `.` are hidden unless `-a` is given.
- With `-a`, the directory's own `.` and `..` are listed too, sorted like any other entry. `os.ReadDir` does not return them; we add them ourselves.
- With `-R`, we never go into `.` or `..`.
- With `-R` and without `-a`, hidden directories are not visited.

### 5.3 Sorting

| Flags | Order |
|---|---|
| none | by name, ascending, **byte order** (see below) |
| `-t` | by modification time, newest first. Same time: by name, ascending |
| `-r` | the complete opposite of the order above, ties included |
| `-t -r` | oldest first. Same time: by name, **descending** |

**Byte order:** names are compared byte by byte (this is what Go's `<` does on strings). Uppercase letters come before lowercase ones, and `.` comes before letters: `.hidden  Apple  Zebra  apple  banana`. This matches `ls` in the `C`/`C.UTF-8` locale, which is what both our machines use (observed: `locale` shows `C.UTF-8` and `locale -a` lists only `C`, `C.utf8`, `POSIX`). The system `ls` in another locale (for example `en_US.UTF-8`) sorts differently. We do not implement locale rules (section 17), and `audit.sh` runs the system `ls` with `LC_ALL=C`.

**Time comparison** uses seconds and nanoseconds. The audit case "all files have the same time" exists to test the tie rule.

### 5.4 Recursion (`-R`)

- A directory's own entries are printed first. Then, for each **real directory** among them, in the **sorted order** (so `-r` and `-t` apply), the same is done recursively.
- Blocks are separated by one blank line, and each block starts with its header (4.4).
- Symbolic links to directories are **not** followed in `-R`.
- A directory that cannot be read: its header is printed, the error goes to stderr, and the walk continues *(verify)*.
- We design the recursion from the first day (the subject's hint): every function that lists a directory takes the path as a parameter and returns text, so `-R` is "call yourself for each sub-directory".

### 5.5 Symbolic links

- In `-l` mode, a link is shown as itself: type `l`, size = length of the target text, name `link -> target`. The link is never followed.
- A path operand that is a link to a directory:
  - **with `-l`**: shown as a link, unless the path ends with `/` (then the OS follows it and the directory's contents are listed);
  - **without `-l`**: followed, the directory's contents are listed *(verify)*.
- A path operand that is a link to a **file** and ends with `/`: an error, `Not a directory` (audit case).

Observed on the real `ls`: `ls -l mylink` shows `lrwxrwxrwx 1 nikos nikos 5 ... mylink -> mydir` (5 is the length of the text `mydir`), and `ls -l mylink/` shows `total 4` followed by the contents of `mydir`.

### 5.6 Long-format details

- **Type character:** `-` regular file · `d` directory · `l` symbolic link · `c` character device · `b` block device · `p` named pipe · `s` socket.
- **Permissions:** three groups `rwx` for owner, group, others; `-` for a missing right. Special bits replace the `x` of their group: setuid (owner) `s`, or `S` if there is no `x`; setgid (group) the same; sticky (others) `t`, or `T` if there is no `x`. Examples: `/tmp` is `drwxrwxrwt`, `sudo` is `-rwsr-xr-x`.
- **No ACL or SELinux marker** (`+` or `.`) is printed. The audit says to ignore it.
- **Link count:** for a regular file the number of names; for a directory (on ext4) `2 + number of sub-directories`. Observed: `testdata` 2, `cmd` 3, `internal` 8.
- **Owner and group:** the numbers stored in the file (uid, gid) are turned into names through `os/user`. If there is no name, the number is printed.
- **Size:** in bytes, the real content size. For a symbolic link, the length of the target text. For character and block devices, `major, minor` replaces the size (the numbers are right-aligned, each in its own column width) *(verify with `ls -la /dev`)*.
- **Time:** modification time, local time zone. If the time is within the **last six months** (and not in the future): `Mon _D HH:MM` (day padded with a space to width 2). Otherwise: `Mon _D  YYYY` (two spaces before the year). The six-month limit is about 182.6 days; find the exact boundary with `touch -d` *(verify)*.
- **`total` line:** printed at the top of each directory listing in `-l` mode. It is the sum of the **disk blocks** of the listed entries, in units of 1 KB, **rounded up**. With `-a` the entries `.` and `..` count. An empty directory prints `total 0`.
  - Observed: the `total` is the sum of the first column of `ls -ls`. A file of 16613 bytes uses 20 (five 4 KB blocks), a file of 25 bytes uses 4, a file of 2565839 bytes uses 2508.
  - The OS reports blocks in units of **512 bytes** (`st_blocks`), so the 1 KB value is half of it, rounded up.
- **Widths:** each of the columns link count, owner, group, size has the width of its longest value **in this listing**.

---

## 6. The Approach

### 6.1 What the OS tells us about a file

| Piece of information | Needed by | Where it comes from |
|---|---|---|
| Name (as printed) | everything | `DirEntry.Name()`, or the path typed by the user |
| Path (to stat, read the link, recurse) | `-R`, `-l` | built by us from the directory path and the name |
| Type and permission bits | `-l`, `-R`, colors | `FileInfo.Mode()` |
| Size in bytes | `-l` | `FileInfo.Size()` |
| Modification time | `-l`, `-t` | `FileInfo.ModTime()` |
| Link count | `-l` | `FileInfo.Sys()` (`stat.go`) |
| Owner (uid) and group (gid) | `-l` | `FileInfo.Sys()` (`stat.go`), then `os/user` |
| Disk blocks (units of 512 bytes) | `total`, `-s` | `FileInfo.Sys()` (`stat.go`) |
| Device numbers (`rdev`) | `-l` on `/dev` | `FileInfo.Sys()` (`stat.go`) |
| Link target | `-l` on symbolic links | `os.Readlink` |
| Inode number | `-i` (bonus) | `FileInfo.Sys()` (`stat.go`) |

`Sys()` gives a `*syscall.Stat_t`. Its layout is specific to the operating system (it is different on Linux, macOS and Windows), so the code that opens it lives in one file, `stat.go`, written for Linux (section 7.1).

### 6.2 The flow for one directory

1. Read the directory: `os.ReadDir(path)` gives names and types for free (no `stat`).
2. Hide the names that start with `.` unless `-a`; with `-a`, add `.` and `..`.
3. Build one `Entry` per name. Only when a flag needs more than the name and type (`-l`, `-t`, `-s`, `-i`, ...) call `lstat` and fill the rest.
4. Sort the entries (5.3).
5. Render them: names only, or `-l` with widths and the `total` line.
6. With `-R`: for each directory entry, in the sorted order, go to step 1 with the sub-directory's path.

For the command line: classify the paths first (missing / file / directory), then list the files as one group, then each directory with steps 1 to 6.

### 6.3 Chosen approach

- **Reading:** `os.ReadDir` and `os.Lstat`. Opened files are always closed (the audit asks about leaks).
- **Sorting:** our own **merge sort**, with a comparison function chosen from the flags. Reasons: `sort` is not allowed; merge sort is stable and always `O(n log n)`; a directory of 100 000 entries must not take seconds.
- **`-r`:** the comparison function with its two arguments swapped. The whole order is reversed, ties included, exactly as `ls` does.
- **Building the text:** `strings.Builder`, one big string returned to `main`.
- **User and group names:** looked up once per uid/gid and kept in a cache for the whole run.

### 6.4 What we rejected

- ~~`os/exec` calling the system `ls`~~: forbidden, and it teaches nothing.
- ~~`filepath.Walk` / `fs.WalkDir` for `-R`~~: they visit entries in their own order and cannot print the `dir:` headers and the sorted order that `ls` uses. We write the recursion ourselves.
- ~~The `sort` package~~: not allowed.
- ~~Insertion sort or bubble sort~~: `O(n²)`, too slow for big directories.
- ~~Relying on the order of `os.ReadDir`~~: it is name order only. It cannot give `-t`, `-r` or `.` and `..`.
- ~~`lstat` on every entry always~~: `ls -R` without `-l` or `-t` does not need it, and it is the slowest part of `-R ~`.
- ~~`user.LookupId` for every line~~: it can read `/etc/passwd` each time. We cache.
- ~~`s += ...` in a loop to build the output~~: quadratic cost.

### 6.5 Verified observations

Observed on the real GNU `ls` (Ubuntu in WSL2, 2026-11-24). They become test expectations.

| # | Command | Observed |
|---|---|---|
| 1 | `ls -a` in a folder with `Apple apple banana Zebra .hidden file.txt mydir mylink` | `.  ..  .hidden  Apple  Zebra  apple  banana  file.txt  mydir  mylink` (same with `LC_ALL=C`) |
| 2 | `ls -l mylink` (link to `mydir`) | `lrwxrwxrwx 1 nikos nikos 5 Nov 24 16:30 mylink -> mydir` |
| 3 | `ls -l mylink/` | `total 4`, then `-rw-r--r-- 1 nikos nikos 3 Nov 24 16:29 inside.txt` |
| 4 | `ls -ls` | `total` = the sum of the first column |
| 5 | blocks of files of 25 B / 6 B / 16613 B / 2565839 B | 4 / 4 / 20 / 2508 |
| 6 | link count of directories with 0 / 1 / 6 sub-directories | 2 / 3 / 8 |

---

## 7. Architecture Overview

One binary. One sequential pipeline:

```
main
  → ls.Run(args, env)
       → ParseArgs        args            → Options + paths      (or error)
       → classify paths   paths           → missing / files / dirs
       → ReadDir          dir path        → entries
       → NewEntry         dir entry       → Entry (+ stat if needed)
       → SortEntries      entries, opts   → entries in order
       → Render           entries, opts   → text (names or -l)
       → (-R) repeat for each sub-directory
       → out, errOut, status
  → write out and errOut, os.Exit(status)
```

### 7.1 Repository structure

All Go code and all tests are inside `internal/`, in **one package** (no sub-folders).

```
my-ls-1/
├── main.go                  # wiring only: builds Env, calls ls.Run, writes, exits
├── go.mod                   # module my-ls-1, no requires
├── README.md
├── check.sh                 # gofmt, vet, build, test
├── audit.sh                 # compares with the system ls (Linux only)
├── .gitignore
│
├── docs/
│   ├── prd.md
│   └── task_cards.md
│
└── internal/                # package ls
    ├── doc.go               # package comment
    ├── options.go           # flags and paths from os.Args
    ├── options_test.go
    ├── entry.go             # Entry type, NewEntry
    ├── entry_test.go
    ├── stat.go              # Linux only: link count, uid, gid, blocks, rdev, inode
    ├── sorting.go           # merge sort and the comparison functions
    ├── sorting_test.go
    ├── list.go              # paths, directories, hidden, -R recursion
    ├── list_test.go
    ├── longformat.go        # -l: modes, time, widths, total
    ├── longformat_test.go
    ├── names.go             # uid/gid → name, with cache
    ├── names_test.go
    ├── run.go               # Run, errors → messages and status
    ├── run_test.go          # whole-program tests on temporary folders
    ├── color.go             # bonus
    ├── color_test.go
    ├── columns.go           # terminal columns (LS-17)
    └── columns_test.go
```

`go run . dir` works from the repo root because `main.go` is there. `internal/` stops other modules from importing our code. The folder is called `internal` but the package is named `ls`; `main.go` imports it as `ls "my-ls-1/internal"`.

### 7.2 Who calls whom

Everything is one package, so the compiler does not stop wrong dependencies. We keep these rules by review:

- `run.go` calls `options.go`, `list.go` and nothing else directly.
- `list.go` calls `entry.go`, `sorting.go` and the rendering functions.
- `longformat.go`, `columns.go` and `color.go` only turn entries into text. They never read the disk.
- `sorting.go` only orders entries. It does not read the disk and does not print.
- `stat.go` is called only by `entry.go`.
- `main.go` calls `ls.Run` and the standard library. Nothing else.

---

## 8. Contracts: Shared Types and Functions

Signatures and descriptions only. Bodies are written by the owner. The **exact Go types of the fields are agreed in card LS-02** (pseudocode first).

### 8.1 `Options` (Coder A)

One field per flag: `Long`, `Recursive`, `All`, `Reverse`, `ByTime`, plus the bonus flags added by their cards. Nothing else (no state).

### 8.2 `Env` (Coder A)

Everything the program needs to know about the outside world, passed in so tests can control it:

| Field | Meaning |
|---|---|
| `Now` | the current time (for the six-month rule) |
| `Terminal` | is stdout a terminal? (for colors and columns) |
| `Width` | terminal width in characters (from `COLUMNS`, else 80) |
| `LSColors` | the value of the `LS_COLORS` variable |

### 8.3 `Entry` (Coder B)

Everything section 6.1 lists for one file or folder: name, path, mode, size, modification time, link count, uid, gid, blocks, device numbers, link target, inode. Fields needed only by some flags are filled only when asked.

### 8.4 Functions

```go
type Options struct { /* section 8.1 */ }
type Env struct { /* section 8.2 */ }
type Entry struct { /* section 8.3 */ }

// options.go (A): flags and paths. Error for an unknown flag.
func ParseArgs(args []string) (Options, []string, error)

// entry.go (B): build an Entry from a directory entry; stat only if opts need it.
func NewEntry(dir string, d fs.DirEntry, opts Options) (Entry, error)
// entry.go (B): build an Entry from a path. follow=true uses os.Stat, false os.Lstat.
func NewEntryFromPath(path string, follow bool, opts Options) (Entry, error)

// sorting.go (B): order entries in place according to opts (name, time, reverse).
func SortEntries(entries []Entry, opts Options)

// longformat.go / columns.go (B / A): text for one listing.
// withTotal is true for a directory listing in -l mode.
func Render(entries []Entry, opts Options, env Env, withTotal bool) string

// list.go (A): the text of one directory, and of its sub-directories with -R.
func ListDir(path string, opts Options, env Env) (out string, errOut string, status int)

// run.go (A): the whole program, without printing.
func Run(args []string, env Env) (out string, errOut string, status int)
```

Error values (in `options.go` and `run.go`): `ErrInvalidOption`. All other errors come from the OS (`fs.ErrNotExist`, `fs.ErrPermission`, ...) and are turned into messages in `run.go`.

### 8.5 Naming and code conventions

- Exported names (capital first letter) only for what `main` or another file's owner needs. Everything else is unexported.
- No package-level variables that hold state. The only package-level variables are error values and small constant tables (month names, color codes).
- Loop variables: `entry`, `dir`, `path`, `name`, not `x`, `tmp`.
- `gofmt` formatting, `go vet` clean, every exported name has a doc comment.
- Every opened file or directory is closed.

---

## 9. Error Handling

Errors go to **stderr**, in the format of the GNU `ls`. Listing continues for the other paths.

| Case | stderr | Status |
|---|---|---|
| Unknown flag `-z` | `ls: invalid option -- 'z'` and `Try 'ls --help' for more information.` | 2 |
| Path does not exist | `ls: cannot access 'x': No such file or directory` | 2 |
| Path ends with `/` but is a file or a link to a file | `ls: cannot access 'link/': Not a directory` | 2 |
| Directory path cannot be opened | `ls: cannot open directory 'x': Permission denied` | 2 |
| Sub-directory (found by `-R`) cannot be opened | `ls: cannot open directory 'dir/x': Permission denied` | 1 |
| An entry inside a directory cannot be stat'ed | `ls: cannot access 'dir/x': <reason>` | 1 |
| Everything fine | none | 0 |

Rules:

- The text of the reason is the system's error text with the **first letter capitalized** (Go says `no such file or directory`, `ls` says `No such file or directory`).
- The path in the message is quoted with single quotes `'...'`.
- With several problems, the status is the highest one.
- The exact texts and statuses are *(verify)* against the real `ls` (`ls nofile; echo $?`).

**Implementation rules:**
- Only `main` calls `os.Exit`.
- No function panics on bad input. Slice indexes and map reads are guarded.

---

## 10. Performance

### 10.1 Audit requirement

`time ./my-ls-1 -R ~` must take **less than 1.5 seconds** (real time).

### 10.2 Team targets (on Linux, warm cache)

| Test | Target |
|---|---|
| `-R ~` (the home folder in WSL) | under 0.5 s |
| one folder with 100 000 empty files, no flags | under 1 s |
| the same folder with `-l` | under 2 s |

### 10.3 Rules that keep the time low

1. `lstat` only when a flag needs more than names and types.
2. `os.ReadDir` gives type information for free; use it to decide which entries are directories.
3. User and group names are looked up **once per id** and cached for the whole run.
4. The output is built with `strings.Builder` and written once.
5. Our sort is `O(n log n)`.
6. Measure before optimizing: `go test -bench`, `go tool pprof`, and on Linux `strace -c`.

---

## 11. Concurrency

**Decision: no goroutines, channels or mutexes.**

- The run is short and dominated by system calls; there is nothing to gain for the audit.
- The output order must be exactly the order of `ls`; concurrency would add a way to get it wrong.
- The audit asks for no concurrency.

---

## 12. Testing

- **Unit tests per file**, table-driven, in `*_test.go` next to the code.
- **Fixtures are built by the test** in `t.TempDir()`: `os.Mkdir`, `os.WriteFile`, `os.Symlink`, `os.Chtimes` (to control modification times). Nothing from the real `ls` and no `os/exec`.
- **Time is injected** through `Env.Now`.
- **`audit.sh`** (Linux only) builds a scratch tree and runs every command of the audit with both `command ls` (with `LC_ALL=C`, `--color=never`) and `./my-ls-1`, then diffs stdout, stderr and the exit status. On the Mac it is run inside a Linux container (section 14).
- **What tests must not assert** (they depend on the file system the test runs on): the link count of a directory, the exact number of blocks, the size of a directory.

**Cases each owner must cover:**

| File | Cases |
|---|---|
| `options` | `-l`, `-lRr`, flags after paths, `--`, a lone `-`, repeated flags, an unknown flag, `-l-`, no arguments |
| `sorting` | empty, one item, duplicates (stable), already sorted, reverse sorted, 100 000 names; `-t` with equal times; `-t -r` with equal times |
| `entry` | regular file, directory, symbolic link (not followed), broken link, hard link count of a file, empty file |
| `list` | no flags, `-a` (with `.` and `..`), `-R` two levels deep, empty directory, directory with only hidden files, header rules, unreadable directory, path typed with `///` |
| `longformat` | modes (644, 755, setuid, setgid, sticky, `S`, `T`), time boundaries with a fixed `Now`, day padded `Jan  5`, link `->`, device `major, minor`, widths, `total` rounding |
| `names` | known uid, unknown uid (prints the number), cache gives the same answer twice |
| `run` | the audit examples built in a temporary folder, errors and statuses of section 9 |

---

## 13. Bonus Features

Audit bonus questions: colors like `ls`; flags beyond the mandatory ones; speed; good practices; a test file that checks each case.

| Feature | Notes | Card |
|---|---|---|
| Columns in a terminal | default `ls` output in a terminal; also the flag `-C`; width from `COLUMNS`, else 80 | LS-17 |
| `-1 -A -d -p -F` | simple flags | LS-18 |
| `-S -h -s -i -n -u` | sort by size, human sizes, block column, inode, numeric ids, access time | LS-19 |
| Colors | only on a terminal (or `--color=always`); default table plus `LS_COLORS` | LS-20 |
| Names with special characters | quoting as `ls` does on a terminal | LS-21 |

---

## 14. Platform Notes

The program is **Linux only**: `stat.go` uses the Linux layout of `syscall.Stat_t`. Both coders therefore build, test and run everything on Linux.

| | npanagopoul | dsakkas |
|---|---|---|
| Computer | Windows 11 | macOS |
| Where Go runs | **WSL2 Ubuntu**. Clone and build inside WSL, never with a Windows `go` | **a Linux Docker container**. He edits files on the Mac and runs `go build`, `go test`, `check.sh` and `audit.sh` inside the container |
| `ls` to compare with | the Ubuntu `ls` (GNU) | the `ls` inside the container (GNU) |

Notes:

- **Keep the repo in the WSL home** (`~/my-ls-1`), **not** under `/mnt/c`. Files on a Windows drive show invented permissions and owners, and `-l` would look wrong.
- Add `.gitattributes` with `* text=auto eol=lf` so Windows line endings never reach the repo.
- **Docker, interactive:** `docker run --rm -it -v "$PWD":/src -w /src golang:latest bash`, then inside: `./check.sh` and `./audit.sh`. **One command:** `docker run --rm -v "$PWD":/src -w /src golang:latest ./audit.sh`. The scratch files of `audit.sh` and of the tests live in the container's `/tmp`, not in the shared folder.
- Check that the `go` line of `go.mod` is not newer than the Go version inside the container (`go version` in both).
- **Never compare with the macOS `ls`.** It is the BSD program: block counts in units of 512 bytes, folders with `0` blocks, an `@` after some permissions, sorting by locale. Those are not bugs in our program.

---

## 15. How We Split the Work

| Part | Owner | Reviewer |
|---|---|---|
| Repo skeleton, `check.sh`, shared types (`Options`, `Env`, `Entry`) | npanagopoul | dsakkas |
| `audit.sh` | dsakkas | npanagopoul |
| `options.go`: flags and paths | npanagopoul | dsakkas |
| `list.go`: paths, directories, hidden, `-R` | npanagopoul | dsakkas |
| `run.go` and `main.go`: wiring, errors, status | npanagopoul | dsakkas |
| `entry.go` and `stat.go`: reading the OS | dsakkas | npanagopoul |
| `sorting.go`: merge sort, `-t`, `-r` | dsakkas | npanagopoul |
| `longformat.go` and `names.go`: `-l` | dsakkas | npanagopoul |
| Performance | dsakkas | npanagopoul |
| Columns | npanagopoul | dsakkas |
| Extra flags | split (cards LS-18, LS-19) | each other |
| Colors | dsakkas | npanagopoul |
| README, audit dry run | TEAM | TEAM |

Reviewer ≠ author. A branch is merged only after its reviewer approves.

**What each coder learns:**

- **Coder A (npanagopoul):** parsing `os.Args`, the shape of an operating-system command, recursion, error messages and exit codes, wiring, terminal layout.
- **Coder B (dsakkas):** what `stat` returns and how Go exposes it, own sorting, exact text formatting, users and groups, performance.

**Order of work:**

1. Coder A pushes the skeleton and the shared types (LS-01, LS-02) on day one. Everyone builds on them.
2. Each coder writes their files against the contracts, with hand-made inputs in tests. Nobody waits for anybody.
3. Coder A wires `Run` when `ParseArgs`, `ListDir` and `Render` exist.
4. `audit.sh` all green, then performance, then the bonuses.

---

## 16. Acceptance Criteria

### Functional (the audit sheet)

- [ ] Only allowed packages used; `os/exec` appears nowhere (`grep -r "os/exec" .` is empty)
- [ ] `ls` with no arguments: same names, same order
- [ ] `ls <file>`: same file; `ls <dir>`: same files, same order
- [ ] `-l`: same display, for no arguments, a file, a directory, and `/usr/bin` (with symbolic links)
- [ ] `-R` in a directory with sub-directories: same output
- [ ] `-a`, `-r`, `-t`, `-la`: same names, same order
- [ ] `-l -t dir`, `-lRr dir`, `-l dir -a file`: same output
- [ ] `-lR dir///sub/// dir/sub/`: same output (the slashes are kept)
- [ ] `-la /dev`: same output (ACL marker ignored)
- [ ] `-alRrt dir` with all modification times equal: same output
- [ ] A directory named `-`, listed with `ls -`: same output
- [ ] `-l link/` and `-l link` for a link to a **file**; and for a link to a **directory**: same output (watch the final `/`)
- [ ] No crash, no empty work, no leaks (every opened file is closed)

### Bonus (audit)

- [ ] Colors like `ls`
- [ ] Other flags besides the mandatory ones
- [ ] `time ./my-ls-1 -R ~` under 1.5 s
- [ ] Good practices: `gofmt -l .` empty, `go vet ./...` clean, no dead code, no global state
- [ ] A test file for the code; tests check each possible case (section 12)

### Social

- [ ] Each coder can explain, without the code in front of them, what `ls` asks the operating system for, and why `-l` of a symbolic link differs with and without a final `/`

### Code quality

- [ ] `go build ./...` and `go test ./...` pass on **both** machines
- [ ] `check.sh` passes from a fresh clone
- [ ] Only `main` prints and calls `os.Exit`

---

## 17. Out of Scope

- Long options (`--all`, `--recursive`, `--help`, `--version`, ...) except `--color`
- Locale-aware sorting (we use byte order)
- ACL and SELinux markers
- Native Windows and macOS support (we build and run on Linux: WSL and Docker)
- Concurrency
- External packages
- Following symbolic links in `-R` (`-L` is not implemented)

---

## 18. Open Decisions

- **Terminal columns:** version 1 prints one name per line. An auditor looking at a terminal will see columns from the real `ls`. We decided to implement columns in LS-17 (Wave 2) because the audit compares by eye. Confirm that the team accepts the extra work.
- **Error prefix:** messages start with `ls:` like the real command (not `my-ls-1:`). Revisit if an auditor objects.
- **`audit.sh` and `check.sh` at the repo root:** the structure the team agreed has only `go.mod`, `main.go`, `README.md`, `internal/` and `docs/`. These two scripts are extra files. Confirm, or move them to `docs/`.
- **Package name:** `ls` in a folder called `internal`. Confirm that the alias in `main.go` is acceptable.
- **Terminal width:** `COLUMNS`, else 80. Asking the OS for the real width (an `ioctl` call) is a stretch.

---

*Draft v1.0 | Team: npanagopoul, dsakkas | Reference: GNU `ls` on Linux*