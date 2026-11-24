# Task Cards — my-ls-1
*Team: npanagopoul (Coder A), dsakkas (Coder B) | Zone01 Athens*
*Based on: `prd.md` v1.0 · Contracts: PRD section 8 · Repo: Gitea (URL to fill in)*

---

## 1. How to Use These Cards

**One card = one branch = one pull request.** Cards are small enough to finish and review in one sitting.

**Workflow for every card**

1. **Claim it.** Set the status on the board (section 3) to `In progress`.
2. **Experiment first.** Many cards say *Observe the real `ls`*. Run the commands on a real Linux `ls` and write down what you see. The real `ls` is the specification.
3. **Pseudocode second.** Before writing Go, write a short note (10 to 20 lines, in the PR description) answering the card's *Think about first* questions. The reviewer reads it and asks questions. Only then you write code. This is where the learning happens.
4. **Branch:** `feat/ls-NN-short-name`. Never push to `main` directly.
5. **Code and tests together.** Tests listed on the card are part of the card, not a follow-up.
6. **Run `./check.sh`** (created in LS-01) before opening the PR.
7. **Review.** The reviewer on the card approves. The reviewer is never the author. The author must be able to explain the code without looking at it.
8. **Merge, then tick the box** on the board.

**Size guide (rough):** S under 1 h · M 1–3 h · L 3 h or more.

**Status legend:** `[ ]` To do · `[~]` In progress · `[r]` In review · `[x]` Done

**Platform reminder.** Both coders build and run everything on **Linux**. npanagopoul works in WSL2 Ubuntu (repo in the WSL home, never under `/mnt/c`). dsakkas edits on macOS but runs `go build`, `go test`, `check.sh` and `audit.sh` inside a Linux Docker container (PRD section 14). The program is not built natively on macOS. Never compare our output with the macOS `ls`.

### Definition of Done (applies to every card)

- [ ] Names and signatures match PRD section 8 exactly
- [ ] `gofmt -l .` prints nothing, `go vet ./...` is clean, `go build ./...` passes
- [ ] Tests for the cases on the card are written and pass (`go test ./...`) on **both** machines
- [ ] Every exported name has a doc comment
- [ ] No `panic`, no `log.Fatal`, no `os.Exit` outside `main`; errors are returned
- [ ] No package-level state (only error values and constant tables)
- [ ] Only allowed packages imported (`testing` only in `*_test.go`); no `os/exec` anywhere
- [ ] Every opened file or directory is closed
- [ ] Pseudocode note exists in the PR
- [ ] Reviewer approved

### Reviewer checklist

- Does it do what the card says, and nothing else?
- Can I break it with a name the author did not think of? (Spaces, a leading `-`, non-ASCII letters, a very long name, a name with a newline, an empty directory.)
- Does anything depend on Go `map` iteration order?
- Is each error returned, not swallowed?
- Does it behave the same as the **GNU** `ls`? (Run it in WSL or Docker.)
- Could I explain this function to a third person after reading it?

---

## 2. Delivery Waves

| Wave | Goal | Cards |
|---|---|---|
| 0 | Foundations: everyone can build, and a red board exists | LS-01, 02, 03 |
| 1 | Files in parallel, each tested alone | LS-04 to 13 |
| 2 | Wire together, prove, measure, columns | LS-14 to 17 |
| 3 | Bonus | LS-18 to 21 |
| 4 | Finish | LS-22, 23 |

LS-02 (shared types) is the single blocker. Coder A pushes it first, within the first hour.

---

## 3. Board

| ID | Card | Owner | Reviewer | Depends on | Size | Status |
|---|---|---|---|---|---|---|
| LS-01 | Repo skeleton and tooling | npanagopoul | dsakkas | none | S | `[ ]` |
| LS-02 | Shared types: `Options`, `Env`, `Entry` | npanagopoul | dsakkas | 01 | S | `[ ]` |
| LS-03 | `audit.sh`: the red board | dsakkas | npanagopoul | 01 | M | `[ ]` |
| LS-04 | Options: flags and paths | npanagopoul | dsakkas | 02 | M | `[ ]` |
| LS-05 | Paths: classify, group, headers | npanagopoul | dsakkas | 04, 08, 10 | M | `[ ]` |
| LS-06 | Reading a directory, hidden entries, `-a` | npanagopoul | dsakkas | 08 | M | `[ ]` |
| LS-07 | Recursion `-R` | npanagopoul | dsakkas | 06, 10 | L | `[ ]` |
| LS-08 | `Entry` from the OS, `stat.go` | dsakkas | npanagopoul | 02 | M | `[ ]` |
| LS-09 | Own sort: stable merge sort, order by name | dsakkas | npanagopoul | 02 | M | `[ ]` |
| LS-10 | Order by time `-t` and reverse `-r` | dsakkas | npanagopoul | 09 | M | `[ ]` |
| LS-11 | Long format A: modes, owner and group names | dsakkas | npanagopoul | 08 | M | `[ ]` |
| LS-12 | Long format B: time, links, devices | dsakkas | npanagopoul | 08 | M | `[ ]` |
| LS-13 | Long format C: widths, `total`, line assembly | dsakkas | npanagopoul | 11, 12 | L | `[ ]` |
| LS-14 | `Run`, `main`, error messages and status | npanagopoul | dsakkas | 05, 07, 10, 13 | M | `[ ]` |
| LS-15 | Make `audit.sh` green | TEAM | TEAM | 03, 14 | M | `[ ]` |
| LS-16 | Performance: `-R ~` and big directories | dsakkas | npanagopoul | 14 | M | `[ ]` |
| LS-17 | Terminal columns and `-C` | npanagopoul | dsakkas | 14 | L | `[ ]` |
| LS-18 | Extra flags A: `-1 -A -d -p -F` | npanagopoul | dsakkas | 14 | M | `[ ]` |
| LS-19 | Extra flags B: `-S -h -s -i -n -u` | dsakkas | npanagopoul | 14 | M | `[ ]` |
| LS-20 | Colors | dsakkas | npanagopoul | 14 | L | `[ ]` |
| LS-21 | Stretch: names with special characters | npanagopoul | dsakkas | 17 | M | `[ ]` |
| LS-22 | README | TEAM | TEAM | 15 | M | `[ ]` |
| LS-23 | Audit dry run | TEAM | TEAM | all | M | `[ ]` |

---

## 4. Wave 0: Foundations

### LS-01 · Repo skeleton and tooling
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | none | S |

**Goal:** a repo where both can clone, build and run the checks from minute one, on Linux (WSL on Windows, a Docker container on the Mac).

**Deliverables**
- Both members added as collaborators on the Gitea repo
- `go.mod` with `module my-ls-1`, the current Go version of the `go` line, and no `require` lines
- The folder layout of PRD section 7.1: `main.go`, `internal/doc.go` (package `ls`), `docs/` with `prd.md` and `task_cards.md`
- `.gitignore` for the built binary (`my-ls-1`) and scratch folders
- `.gitattributes` with `* text=auto eol=lf`
- `check.sh`: runs `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...` and fails if any of them does
- Short rule in `README.md`: no direct pushes to `main`, one PR per card
- A note in the PR: where each coder keeps the repo on their computer

**Think about first**
- What does `internal/` stop? Who can import `my-ls-1/internal`?
- Why is the folder called `internal` while the package is called `ls`? What does `main.go` have to write to import it?
- What is the difference between `go build ./...` and `go vet ./...`? What does each catch that the other misses?
- Experiment: in WSL, run `ls -l` in a folder under `/mnt/c` and in a folder in your home. What differs? Why does it matter for this project?

**Acceptance criteria**
- [ ] A fresh `git clone` followed by `./check.sh` passes in WSL **and** in the Linux container on the Mac
- [ ] `go run .` with no arguments compiles and runs (it may print nothing)
- [ ] `go.mod` has no `require` block

**You will learn:** Go modules, the `internal` rule, a review-based git workflow, why the location of files matters on WSL.

---

### LS-02 · Shared types: `Options`, `Env`, `Entry`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-01 | S |

**Goal:** unblock everyone. Push the types and signatures before any logic exists.

**Deliverables**
- `Options`, `Env`, `Entry` with the exact Go types of their fields, and the signatures of PRD 8.4. Bodies may be stubs that return zero values.
- A doc comment on every exported name saying what it holds and who fills it.
- `docs/task_cards.md` section 12 (change log) updated if anything differs from the PRD.

**Think about first**
- Take the line `-rw-r--r-- 1 nikos nikos 6 Nov 24 16:27 file.txt`. For each of its seven parts: which field of `Entry` holds it, and of which type? (Text, number, time?) Why is it better to keep the time as a time value and the permissions as a mode than to keep the text `"Nov 24 16:27"`?
- Which two extra pieces of information are not in those seven but appear in some `-l` lines? (Look at a symbolic link, and at the top of a directory listing.)
- Which `Entry` fields cost an extra system call? Which can be had for free from the directory read? What does that mean for *when* each is filled?
- `Options`: one boolean per flag, or something else? What do you need to know to sort: the key and whether it is reversed?
- Why does `Env` hold `Now`, and not the code call `time.Now()` itself?

**Acceptance criteria**
- [ ] Compiles; every file of `internal/` can use the types
- [ ] Signatures match PRD 8.4 character for character
- [ ] Both coders have read and approved the field list
- [ ] Pushed and announced to the team on day one

**You will learn:** designing a contract before the implementation, deciding what a record must hold.

---

### LS-03 · `audit.sh`: the red board
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-01 | M |

**Goal:** one script that checks, by machine, every command of the audit sheet against the real `ls`. At first everything is red; it turns green as cards land.

**Deliverables**
- `audit.sh` (bash) that:
  - builds the binary
  - creates a scratch tree in a temporary directory: files, directories, a file link and a directory link, a directory named `-`, nested directories with files in them, a directory whose files all share one modification time (use `touch -d`), a hidden file
  - runs each case below with `command ls` (with `LC_ALL=C` and `--color=never`) and with `./my-ls-1`, from the same working directory
  - compares **stdout, stderr and the exit status**, prints `PASS` or `FAIL` and the case name, and exits non-zero if any case fails
- The cases (each is one line in the script): no arguments; `<file>`; `<dir>`; `-l`; `-l <file>`; `-l <dir>`; `-l /usr/bin`; `-R`; `-a`; `-r`; `-t`; `-la`; `-l -t <dir>`; `-lRr <dir>`; `-l <dir> -a <file>`; `-lR <dir>///<sub>/// <dir>/<sub>/`; `-la /dev` (the ACL marker is ignored); `-alRrt <dir>` (equal times); `-`; `-l <filelink>/`; `-l <filelink>`; `-l <dirlink>/`; `-l <dirlink>`; and an unknown flag
- A line at the top of the script with the Docker command for macOS (PRD 14)

**Think about first**
- Why do we set `LC_ALL=C` for the system `ls`? What would happen with `en_US.UTF-8`?
- Why do we write `command ls`, and add `--color=never`? (Hint: look at `type ls` in your terminal.)
- Why must both programs run in the same working directory and see the same files?
- Why do we compare stderr and the exit status as well?
- How do you give many files exactly the same modification time? How do you check it with `ls -l --time-style=full-iso`?
- In Docker on macOS, why should the scratch tree live in the container's `/tmp` and not in the shared folder?

**Acceptance criteria**
- [ ] On the day it is merged, every case runs and reports `FAIL` (the board is red, not broken)
- [ ] Running it against the system `ls` itself (as a sanity check, replacing our binary with `ls`) reports all `PASS`
- [ ] Works in WSL and in Docker on macOS

**You will learn:** shell scripting, `diff`, building a test fixture, Docker for a Linux reference.

---

## 5. Wave 1A: Arguments and Listing (Coder A)

### LS-04 · Options: flags and paths
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-02 | M |

**Goal:** `ParseArgs` splits `os.Args` into an `Options` value and a list of paths, with the rules of PRD 3.2.

**Deliverables**
- `ParseArgs(args []string) (Options, []string, error)` in `options.go`
- `ErrInvalidOption` that carries the offending character, so `run.go` can print `invalid option -- 'z'`
- The paths keep the order the user typed

**Think about first**
- What does the shell give your program for the command `ls -lRr dir`? How many strings? What is `args[0]`, and does your function receive it?
- How do you decide that an argument is a group of flags, a path, the `--` marker, or a lone `-`? Write the decision as a short list.
- Where do flags stop being flags? (Experiment on the real `ls`: `ls dir -l`, `ls -l dir -a file`, `ls -- -l`.)
- What should happen with `-l-` or `-lz`? Does `-l` still count?
- What do you do with a flag you do not know yet (a bonus flag)? How will the bonus cards add flags without rewriting this function?

**Acceptance criteria**
- [ ] Table-driven test with every row of PRD 12 for `options`
- [ ] `-lRr` gives the same `Options` as `-l -R -r`
- [ ] `ParseArgs([]string{})` gives no paths (the default `.` is added by `run.go`)
- [ ] No input makes it panic

**You will learn:** `os.Args`, parsing without a library, designing for extension.

---

### LS-05 · Paths: classify, group, headers
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-04, LS-08, LS-10 | M |

**Goal:** decide what each path is and print the groups in the order and shape of PRD 4.3 and 5.1.

**Deliverables**
- For each path: missing, file, or directory, using the symbolic-link rules of PRD 5.5
- Missing paths: error recorded for stderr, listing continues
- File paths listed first as one group (names as typed), sorted; directory paths after, each with its own block, sorted with the same comparison
- Header rule: `name:` when there is more than one path **or** `-R`; one blank line between blocks
- No path: use `.`

**Think about first**
- Observe the real `ls`: `ls file1 dir1 dir2`, `ls dir2 dir1`, `ls -t dir2 dir1`, `ls -R file1 dir1`. Write down exactly where the blank lines and headers go.
- Does Go pass a final `/` to the operating system when you call `os.Lstat("link/")`? Test it with a link to a directory and a link to a file. What error do you get for the second?
- What do `ls -l link` and `ls link` (without `-l`) print when `link` points to a directory? Why does the final `/` change it?
- A path is typed `a///b///`. Which function must **not** clean it?
- Why are file paths not given a `total` line?

**Acceptance criteria**
- [ ] The `-` case, the `///` case and the four link cases of the audit pass in tests (built in a temp folder)
- [ ] A missing path does not stop the listing of the others
- [ ] No path lists `.` without a header (without `-R`)

**You will learn:** `lstat` versus `stat`, reading a specification from experiments.

---

### LS-06 · Reading a directory, hidden entries, `-a`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-08 | M |

**Goal:** the list of entries of one directory, as `ls` sees it.

**Deliverables**
- Read a directory with `os.ReadDir`, build `Entry` values with `NewEntry`
- Hide names starting with `.` unless `-a`
- With `-a`, add `.` and `..` as entries (built with `NewEntryFromPath` on `dir/.` and `dir/..`)
- An unreadable directory returns an error and no entries

**Think about first**
- Does `os.ReadDir` return `.` and `..`? In which order does it return the names? Why can we **not** rely on that order?
- With `-a`, which path do you stat for `..`, and what does it print for `..` of a directory whose parent you cannot read?
- What does the real `ls -a` show in an empty directory?
- How do you tell hidden from not hidden? What about a file named `..foo`?
- Which function closes the directory, and how do you know?

**Acceptance criteria**
- [ ] Test: directory with a hidden file, with and without `-a`
- [ ] `.` and `..` appear only with `-a` and sort like other entries (by `audit.sh`: `-a`)
- [ ] An empty directory returns no entries (and `.` `..` with `-a`)
- [ ] A directory without read permission returns an error, not a panic (use `os.Chmod` in the test)

**You will learn:** `os.ReadDir`, `fs.DirEntry`, what `.` and `..` really are.

---

### LS-07 · Recursion `-R`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-06, LS-10 | L |

**Goal:** `ListDir` prints a directory and then each of its sub-directories, in `ls` order, with headers and blank lines (PRD 4.4 and 5.4).

**Deliverables**
- `ListDir(path, opts, env)` that renders its own entries, then calls itself for every real sub-directory in the sorted order
- The path of a sub-directory built by the rule of PRD 4.4 (a `/` between parent and name, unless the parent already ends with `/`)
- Symbolic links to directories are not entered; `.` and `..` are never entered; hidden directories only with `-a`
- An unreadable sub-directory: the header is printed, the error goes to stderr with status 1, the walk continues

**Think about first**
- The subject's hint says to design for `-R` from the beginning. What does that mean for the *parameters* of the function that lists one directory?
- Draw the output of `ls -R` for a folder with two sub-folders, one of them with a sub-folder. In which order are the blocks printed? How does `-r` change it? And `-t`?
- Run `ls -R` with no argument, and `ls -R .`, and `ls -R dir/`. What is the header of the first block and of the sub-blocks in each case?
- What does `ls -R` print for a directory that contains a link to its own parent? Why does it not loop?
- How deep can the recursion go before it becomes a problem? What would you do about a path of thousands of levels?

**Acceptance criteria**
- [ ] Test: two levels, with `-a`, with `-r`, with `-t` (times set by `os.Chtimes`)
- [ ] Headers exact for `.`, `dir`, `dir/`, `dir///sub///` (names as typed, no extra slash)
- [ ] A link to a directory is listed but not entered
- [ ] The audit case `-lR <dir>///<sub>/// <dir>/<sub>/` is green in `audit.sh`

**You will learn:** recursion over a file system, building paths with strings, ordering of output.

---

## 6. Wave 1B: The OS, Sorting, Long Format (Coder B)

### LS-08 · `Entry` from the OS, `stat.go`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-02 | M |

**Goal:** `NewEntry` and `NewEntryFromPath` fill an `Entry` with what the OS knows, and only what the flags need (PRD 6.1).

**Deliverables**
- `entry.go`: both constructors; `lstat` only if `opts` need more than name and type; `follow=true` uses `os.Stat`, `false` uses `os.Lstat`
- `stat.go`: a small function that opens `FileInfo.Sys()` and returns link count, uid, gid, blocks (units of 512 bytes), device numbers, and inode (Linux only)
- The link target for symbolic links (through `os.Readlink`)
- A short comment at the top of `stat.go` saying that it is Linux-specific, and why

**Think about first**
- What does `FileInfo.Sys()` return? What does the type assertion `info.Sys().(*syscall.Stat_t)` do, and what happens if it fails?
- Which fields of `Stat_t` do you need, and of which number type is each? Why do we take the time from `ModTime()` and not from a `Stat_t` field?
- What happens if you try to build `stat.go` on Windows or on a Mac? Why do we accept that? Would a `//go:build linux` line at the top of the file help, and what does it do?
- `lstat` or `stat` for a symbolic link: which one gives the link itself?
- What is the unit of `Blocks`? How does it relate to the size of the file and to the 4 KB block of the disk?
- How are device numbers (`rdev`) packed into one number on Linux? (You will need it again in LS-12.)

**Acceptance criteria**
- [ ] Tests (built in a temp folder): regular file (size, mode, link count 1), after `os.Link` the count is 2; directory; symbolic link (link itself, not followed); a broken link; an empty file
- [ ] The tests do **not** assert the link count of a directory, the number of blocks, or the size of a directory (they depend on the file system)
- [ ] Builds and tests pass in WSL and in the Linux container
- [ ] No `lstat` call happens for `NewEntry` with plain `ls` options (check with a test counter or by reading the code with your reviewer)

**You will learn:** `stat`, `syscall.Stat_t`, how Go exposes operating-system data, build constraints.

---

### LS-09 · Own sort: stable merge sort, order by name
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-02 | M |

**Goal:** `SortEntries` orders entries by name in byte order, with our own merge sort.

**Deliverables**
- A merge sort over a list of `Entry` values that takes a comparison function; stable; `O(n log n)`
- The name comparison (byte order: Go's `<` on strings)
- `SortEntries` uses it

**Think about first**
- Why can we not call the `sort` package? Which allowed package could help, and which could not?
- What does *stable* mean? Give an example of two entries where it matters. (Hint: look at LS-10.)
- How many comparisons does a simple sort need for 100 000 names, and a merge sort?
- How does merge sort split and merge? Draw it for eight names. Where does it need extra space?
- How does Go compare two strings with `<`? What would the order be for `Zebra`, `apple`, `.hidden`, `Apple`? Check with the observation of PRD 6.5.
- What happens with names that contain non-ASCII letters? (UTF-8 bytes keep the code point order.)

**Acceptance criteria**
- [ ] Tests: empty list, one entry, two entries, already sorted, reverse sorted, many duplicates, the names of PRD 6.5 observation 1
- [ ] Stability test: entries that compare equal keep their original order
- [ ] A test with 100 000 names finishes in well under a second
- [ ] The list is changed in place, and the function does not panic on nil

**You will learn:** writing a sorting algorithm, stability, `O(n log n)`.

---

### LS-10 · Order by time `-t` and reverse `-r`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-09 | M |

**Goal:** the comparison functions of PRD 5.3.

**Deliverables**
- Comparison for `-t`: newest first by seconds and nanoseconds; equal times by name, ascending
- `-r`: the same comparison with its two arguments swapped (the whole order, ties included)
- `SortEntries` picks the comparison from `Options`

**Think about first**
- Observe the real `ls`: make five files with the **same** modification time (`touch -d`) and run `ls -t`, `ls -tr`, `ls -r`. In which order do equal-time files appear in each?
- Why is "sort, then reverse the output" the same as "sort with swapped arguments"? Is it also the same when there are ties?
- What is the difference between comparing `ModTime()` values with `Before`, `After`, and comparing seconds and nanoseconds yourself?
- A newly created file and one created a nanosecond before: which comes first with `-t`? Does your test need to know?
- How do `.` and `..` fit in with `-a -t`?

**Acceptance criteria**
- [ ] Tests with times set by `os.Chtimes`: distinct times; equal times; mixed
- [ ] `-t -r` with equal times gives name order **descending**
- [ ] The audit case `-alRrt <dir>` with equal times is green in `audit.sh`

**You will learn:** designing comparison functions, ties, why a total order matters.

---

### LS-11 · Long format A: modes, owner and group names
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-08 | M |

**Goal:** the first column of `-l`, and the owner and group columns.

**Deliverables**
- `FormatMode(m fs.FileMode) string`: exactly 10 characters (PRD 5.6): type, three `rwx` groups, with `s`, `S`, `t`, `T` for the special bits
- `names.go`: uid to name and gid to name through `os/user`, with a cache kept for the run, and the number as text if there is no name
- No ACL or SELinux marker

**Think about first**
- How does Go store the type (directory, link, device) and the special bits in `fs.FileMode`? How does it differ from the Unix `st_mode` number?
- Write the table that maps `0644`, `0755`, `0700`, `0777` to text, by hand. Then the special cases: the `/tmp` folder (`drwxrwxrwt`), the program `sudo` (`-rwsr-xr-x`), setuid without `x`, setgid on a folder, sticky without `x`.
- What does `s` versus `S` tell the reader? Why two letters?
- What does `user.LookupId` do, and what does it return if the id does not exist? Why does it matter that it can be slow?
- Why do we look up the **numbers** from the file and not the current user's name?

**Acceptance criteria**
- [ ] Table-driven test for `FormatMode` with all the cases above, a symbolic link, a pipe, a socket, a character device, a block device
- [ ] Test: known uid and gid of the current user; an unknown uid (very large number) prints the number
- [ ] Cache test: two lookups of the same id give the same answer, and the second does not look up again

**You will learn:** permission bits, `fs.FileMode`, users and groups, caching.

---

### LS-12 · Long format B: time, links, devices
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-08 | M |

**Goal:** the time column, the `name -> target` form, and `major, minor` for devices.

**Deliverables**
- The time text of PRD 5.6, with `Env.Now` as "now": `Mon _D HH:MM` inside six months, `Mon _D  YYYY` outside (older, or in the future)
- The name for symbolic links: `name -> target`
- For device files: the `major, minor` text, decoded in `stat.go`
- English month names (not the user's language)

**Think about first**
- Observe the real `ls`: find the exact boundary of the six months with `touch -d` on files a few days either side. How many days is it? What happens for a file dated tomorrow?
- Which Go layout string gives `Nov 24 16:27`, with the day padded by a space (`Nov  5`)? And the year form?
- Why does `ls` show the year for old files instead of the time? What is the cost of getting the boundary wrong?
- In which time zone should the time be shown?
- For `/dev/null`, the OS reports one number. How do you split it into major and minor? (Look up how Linux packs the two numbers into one.)
- What is the size of a symbolic link, and what does the size column show for it?

**Acceptance criteria**
- [ ] Tests with a fixed `Now`: 1 minute ago; 5 months ago; 7 months ago; one hour in the future; a single-digit day; the first of January
- [ ] Test: `name -> target` for a link, including a broken link
- [ ] A device-number test using a known value (document where it comes from)
- [ ] `ls -la /dev` in WSL: the device lines agree (checked by hand now, by `audit.sh` later)

**You will learn:** time formatting in Go, the six-month rule, device numbers.

---

### LS-13 · Long format C: widths, `total`, line assembly
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-11, LS-12 | L |

**Goal:** `Render` for `-l`: the whole text of one listing.

**Deliverables**
- Column widths computed per listing: link count and size right-aligned; owner and group left-aligned
- Device files: the size column holds `major, minor`, with the width rules of the real `ls` *(verify with `ls -la /dev`)*
- The `total` line when `withTotal` is true: sum of blocks, in units of 1 KB, rounded up
- One line per entry, columns separated by one space, no trailing space
- For file paths (no `total`), widths computed among those paths only

**Think about first**
- Observe the real `ls -l` on `/usr/bin` and on `/dev`. Which columns are left-aligned, which right-aligned? Where is the padding put?
- Why is the width computed for **each directory** and not once for the whole run? Try it with `ls -lR` on a tree with a tiny and a big file.
- `total`: what is it the sum of? Why divide the 512-byte units by two? What if the sum is odd? Which entries count, with and without `-a`?
- How would you print a directory that is empty? What does the real `ls -l` show?
- The audit says to ignore the ACL marker. What does the `+` mean, and why do we not print it?

**Acceptance criteria**
- [ ] Test: a folder with files of sizes 1, 100, 100000 bytes: sizes line up; owners with different name lengths line up
- [ ] `total` matches PRD 6.5 observations 4 and 5 for the same kind of files (blocks come from the OS, so test the *rule*: sum, halve, round up, with made-up `Entry` values)
- [ ] Empty directory prints `total 0`
- [ ] Symbolic link lines show `name -> target`
- [ ] Cases `-l`, `-l <dir>`, `-l /usr/bin` of `audit.sh` are green (in WSL or Docker)

**You will learn:** exact text formatting, alignment, why numbers have units.

---

## 7. Wave 2: Integration

### LS-14 · `Run`, `main`, error messages and status
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-05, LS-07, LS-10, LS-13 | M |

**Goal:** wire the pipeline and turn every error into the right text and status (PRD 9).

**Deliverables**
- `Run(args, env) (out, errOut, status)`: `ParseArgs`, default path, classify, list, collect stdout text, stderr text, status
- Mapping from errors to the `ls` messages of PRD 9, with the system's reason text capitalized
- `main.go`: builds `Env` (the current time; stdout is a terminal if the mode of `os.Stdout.Stat()` has the character-device bit; width from `COLUMNS`, else 80; `LS_COLORS`), calls `Run`, writes the two strings once each, and calls `os.Exit(status)`

**Think about first**
- Why does `Run` not print? What does that give you in tests?
- A Go error says `no such file or directory`. The real `ls` says `No such file or directory`. How do you get from one to the other, and which errors can occur? (`errors.Is(err, fs.ErrNotExist)` or the text?)
- Which problem gives status 1, and which gives 2? (Run the real `ls` on a missing path and on an unreadable sub-directory with `-R`, then `echo $?`.)
- Where is it correct to call `os.Exit`, and why?
- If stdout is a pipe and stderr a terminal, what order do the two outputs appear in? Does it matter for the audit?

**Acceptance criteria**
- [ ] `./my-ls-1 nofile` prints `ls: cannot access 'nofile': No such file or directory` on stderr and exits with 2
- [ ] The audit case "link to a file with a final `/`" prints `ls: cannot access 'link/': Not a directory`
- [ ] An unknown flag prints the two lines of PRD 9 and exits with 2
- [ ] Tests in `run_test.go` for each row of the PRD 9 table
- [ ] Only `main` prints and calls `os.Exit`

**You will learn:** wiring, error messages, exit codes, why programs return instead of printing.

---

### LS-15 · Make `audit.sh` green
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| TEAM | TEAM | LS-03, LS-14 | M |

**Goal:** every case of `audit.sh` passes, in WSL and in Docker.

**Deliverables**
- Run `audit.sh`; for each `FAIL`, find the difference, decide which side is wrong, and fix it with a test that would have caught it
- Pair on the hardest failures: one reads the `diff`, the other reads the code
- Every fix is a small PR (or a commit on a card branch) that names the audit case

**Think about first**
- For each failing case: is it the formatting, the order, the data from the OS, or the error text? Which card owns it?
- Which differences are real bugs, and which come from the way the scratch tree was made?
- If the output differs only in one column, which part of the code produces that column?

**Acceptance criteria**
- [ ] All cases of `audit.sh` are `PASS` in WSL
- [ ] All cases are `PASS` in Docker on macOS
- [ ] Every fixed bug has a test in the `internal/` package

**You will learn:** debugging by diff, closing the loop on the audit.

---

### LS-16 · Performance: `-R ~` and big directories
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-14 | M |

**Goal:** meet the targets of PRD 10.

**Deliverables**
- Benchmarks (`go test -bench`) for: a folder of 100 000 empty files with no flags and with `-l`; sorting 100 000 names
- Measurements of `time ./my-ls-1 -R ~` in WSL (on the Linux file system, warm cache)
- A line in `README.md` with the measured times
- If a target is missed: a profile (`go tool pprof`), a fix, and before/after numbers in the PR

**Think about first**
- Where does `-R ~` spend its time? Count the system calls (`strace -c ./my-ls-1 -R ~` on Linux). How many `lstat` calls does the plain `-R` need?
- Why does `-l` cost more than plain `ls`? Which of its costs can be avoided?
- What happens in `-R ~` when a directory cannot be read? Does it slow things down?
- How big is the output string of `-R ~`? Is it a problem to keep it in memory?
- Which part of the work grows faster than the number of files? (Sorting? Name lookups?)

**Acceptance criteria**
- [ ] `time ./my-ls-1 -R ~` under 1.5 s (audit) and under 0.5 s (team target)
- [ ] 100 000 files: under 1 s without flags, under 2 s with `-l`
- [ ] No `lstat` is made for plain `-R` (verified with `strace` or a counter)

**You will learn:** benchmarking, profiling, reading a cost model.

---

### LS-17 · Terminal columns and `-C`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-14 | L |

**Goal:** the default output in a terminal, as the real `ls` prints it, and the flag `-C` that forces it.

**Deliverables**
- `columns.go`: names arranged in columns, **filling down first and then across**, separated by two spaces, as many columns as fit in `Env.Width`
- Used when stdout is a terminal and neither `-l` nor `-1` is given; always with `-C`; not used when output goes to a pipe or a file
- `-1` is supported here (one per line), because `-C` and `-1` override each other

**Think about first**
- Observe the real `ls` in a terminal, and with `ls -C | cat`, and `COLUMNS=40 ls -C`. How do the names flow: along the row or down the column? What changes if you shrink the width?
- How many rows are needed for `n` columns and `N` names? How wide is each column: the longest name in *that* column, plus the separator? When does a layout *fit*?
- How do you find the largest number of columns that fit? What if one name is longer than the width?
- Is the last column padded? Is there a space at the end of the line?
- How does the program know the width? (`COLUMNS`; otherwise 80. The real `ls` asks the terminal, which is a stretch for us.)

**Acceptance criteria**
- [ ] Unit tests for the layout with fixed names and widths (40, 80, 120)
- [ ] `audit.sh` gets cases `COLUMNS=80 ls -C` against ours for a directory of 5, 30 and 200 entries, and for widths 40, 80, 120
- [ ] Output to a pipe is still one name per line

**You will learn:** layout algorithms, why output depends on where it goes.

---

## 8. Wave 3: Bonus

### LS-18 · Extra flags A: `-1 -A -d -p -F`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-14 | M |

**Goal:** the simple extra flags, each with a test and a case in `audit.sh`.

**Deliverables**
- `-1`: one name per line even on a terminal (shared with LS-17)
- `-A`: like `-a` but without `.` and `..`
- `-d`: list directories themselves, not their contents
- `-p`: add `/` after directory names
- `-F`: add `*` for executables, `/` for directories, `@` for links, `|` for pipes, `=` for sockets

**Think about first**
- Observe each on the real `ls`. What does `-d` do together with `-l`? With `-R`? With a path that ends in `/`?
- `-a` and `-A` together: which wins?
- Do `-p` and `-F` change the width of the columns in `-l` mode? Where does the extra character go for a symbolic link in `-lF`?
- How does `ParseArgs` learn the new flags without breaking old tests?

**Acceptance criteria**
- [ ] Test and `audit.sh` case for each flag, and for two combinations
- [ ] Old tests still pass unchanged

**You will learn:** extending a design without breaking it.

---

### LS-19 · Extra flags B: `-S -h -s -i -n -u`
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-14 | M |

**Goal:** the flags that need more data from `Entry`.

**Deliverables**
- `-S`: sort by size, largest first (ties by name)
- `-h`: with `-l`, sizes as `1.5K`, `23M` (how `ls` rounds)
- `-s`: a column of disk blocks (1 KB units) before the name
- `-i`: the inode number before the name
- `-n`: numbers instead of names for owner and group
- `-u`: use the access time (for `-l` and `-t`); needs a new field in `stat.go`

**Think about first**
- Observe each on the real `ls`. How are the columns aligned with `-s` and `-i`?
- What are the rules of `-h`: when is a decimal printed, and how does it round?
- Which flags need a new `Entry` field, and so a change in `stat.go`? How do you change a contract with your teammate without breaking their code?
- Do `-i` and `-s` affect the `total` line? The widths?

**Acceptance criteria**
- [ ] Test and `audit.sh` case for each flag
- [ ] `-u` works on both OSes (field names differ) and tests only check relative order, not absolute times
- [ ] Contract change log (section 12) updated

**You will learn:** carrying new data through a pipeline, size units.

---

### LS-20 · Colors
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| dsakkas | npanagopoul | LS-14 | L |

**Goal:** colored names like the real `ls` (the audit asks "does the program run with colors as in the `ls` command?").

**Deliverables**
- Colors only when stdout is a terminal, or with `--color=always`; never with `--color=never`
- Default colors for: directory, symbolic link, executable, setuid, setgid, sticky directory, character and block device, pipe, socket
- If `LS_COLORS` is set, it overrides the defaults, including patterns like `*.tar=01;31`
- In `-l` mode only the name is colored (and the target of a link)
- Widths and alignment ignore the color codes

**Think about first**
- Observe the real thing: `ls --color=always | cat -v` shows the escape codes. Write down the exact sequence before and after a name.
- What is `LS_COLORS`? Print it with `echo $LS_COLORS` and read the first entries (`di=`, `ln=`, `ex=`). What is the rule when both a type and a pattern match?
- Which function decides the "kind" of an entry, and does it need data that `Entry` already holds?
- If you pad a colored name with spaces, are the spaces counted correctly?
- How does the program know it is writing to a terminal and not to a file?

**Acceptance criteria**
- [ ] Unit tests of the color choice for each kind, with the default table and with a custom `LS_COLORS`
- [ ] `audit.sh` case: `ls --color=always` against ours with `--color=always`, plain and with `-l`
- [ ] Piped output has no escape codes

**You will learn:** terminal escape codes, reading configuration from the environment.

---

### LS-21 · Stretch: names with special characters
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| npanagopoul | dsakkas | LS-17 | M |

**Goal:** names with spaces and other special characters, printed like `ls` does in a terminal.

**Deliverables**
- A file named `my file` is shown as `'my file'` when stdout is a terminal, and without quotes in a pipe
- Names with a single quote, a newline, or non-printable characters follow the rules of the real `ls`
- Column widths take the quotes into account

**Think about first**
- Observe the real `ls` for `my file`, `it's`, a name with a tab, and a name with a newline: once in a terminal, once piped.
- Which characters trigger the quotes? What does `ls` do in the *columns* when only some names have quotes?
- Does the quoting change in `-l` mode?

**Acceptance criteria**
- [ ] Tests for each kind of name, terminal and pipe
- [ ] Nothing changes for ordinary names

**You will learn:** quoting, why file names are harder than they look.

---

## 9. Wave 4: Finish

### LS-22 · README
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| TEAM | TEAM | LS-15 | M |

**Goal:** a README that lets a stranger build, run, understand and test the project.

**Deliverables** (each coder writes their own section; the other reviews it)
- What it is, how to build and run (including the WSL and Docker notes), examples
- The flags: mandatory and bonus
- What the program asks the operating system for, in your own words (one diagram of the flow for one directory)
- The files of `internal/` and what each promises
- How to run `check.sh`, `audit.sh` and the benchmarks, with the measured times
- The team

**Think about first**
- Can a reader who has never seen the subject follow the "what `ls` does" section?
- Which part could *you* not explain in a README? That is the part to revisit.

**Acceptance criteria**
- [ ] A person who did not write it follows it from clone to a working run
- [ ] The README matches the code

---

### LS-23 · Audit dry run
| Owner | Reviewer | Depends on | Size |
|---|---|---|---|
| TEAM | TEAM | all | M |

**Goal:** run the audit before the audit.

**Deliverables**
- One team member plays the auditor and asks every question of the audit sheet; the other answers and shows it on the screen, **in a real terminal** (not only through `audit.sh`)
- `grep -rn "os/exec" .` is empty; imports checked against the allowed list
- Each coder is asked to explain their own files without looking at the code
- Every failed line becomes a new card

**Checklist** (from the audit sheet)

- [ ] Allowed packages only; `os/exec` not used
- [ ] `ls` with no arguments, with a file, with a directory: same output
- [ ] `-l` (no arguments, file, directory, `/usr/bin`): same display
- [ ] `-R` in a directory with folders: same
- [ ] `-a`, `-r`, `-t`, `-la`: same order
- [ ] `-l -t <dir>`, `-lRr <dir>`, `-l <dir> -a <file>`: same
- [ ] `-lR <dir>///<sub>/// <dir>/<sub>/`: same, with the same number of `/`
- [ ] `-la /dev`: same (ACL marker ignored)
- [ ] `-alRrt <dir>` with equal times: same
- [ ] `ls -` with a directory named `-`: same
- [ ] Link to a file with and without `/`, and link to a directory with and without `/`: same
- [ ] No empty work, incomplete work, invalid compilation, cheating, crashing, or leaks
- [ ] Bonus: colors like `ls`
- [ ] Bonus: other flags than the mandatory ones
- [ ] Bonus: `time ./my-ls-1 -R ~` under 1.5 s
- [ ] Bonus: good practices followed
- [ ] Bonus: a test file exists and the tests check each case
- [ ] Social: each coder can explain what `ls` asks the OS for, and what they learned

---

## 10. Risks and Watch-outs

| Risk | Where it bites | What to do |
|---|---|---|
| Comparing with the macOS `ls` (BSD) | LS-03, 13, 15 | Compare only with GNU `ls` (WSL or Docker) |
| The system `ls` is an alias with colors | LS-03 | Use `command ls --color=never` in scripts |
| Sort order depends on the locale | LS-03, 09 | `LC_ALL=C` for the system `ls`; our order is byte order |
| Repo under `/mnt/c` shows invented permissions and owners | all | Keep the repo in the WSL home |
| Directory link counts depend on the file system | LS-08 tests | Never assert them in unit tests |
| Block numbers depend on the file system and the unit (512 bytes vs 1 KB) | LS-08, 13 | Test the rule with made-up values, compare the real thing only on Linux |
| `sort`, `bufio`, `io`, `path/filepath` are not allowed | LS-09, 05, 07 | Own sort, paths joined as strings |
| `os/exec` in a test file | all tests | Forbidden too: build fixtures with `os` calls |
| Go's error text is lowercase, `ls` is capitalized | LS-14 | Convert in one place, test every error row |
| `os.Lstat("link/")` behavior with a final slash | LS-05 | Experiment first; test the file-link and dir-link cases |
| Cleaning the path (`path.Clean`) destroys `///` | LS-05, 07 | Never clean user-typed paths |
| Reading `/etc/passwd` for every line is slow | LS-11, 16 | Cache uid/gid names |
| `-R ~` stops on an unreadable folder | LS-07 | Print the error to stderr and continue |
| Output differs only by a space at the end of a line | LS-13, 17 | Test for trailing spaces |
| Opened directories not closed (a "leak" in the audit) | LS-06 | Close what you open; review it |
| One coder blocks the other | all | LS-02 on day one; code against contracts with hand-made inputs |

---

## 11. Study Order for Each Coder

**Coder A (npanagopoul):** LS-01, 02, then 04 (arguments) → 06 (reading a directory) → 05 (paths) → 07 (recursion) → 14 (wiring) → 17 (columns) → 18, 21.

**Coder B (dsakkas):** LS-03 (audit script, on day one), then 08 (the OS data) → 09, 10 (sorting) → 11, 12 (long format) → 13 (assembly) → 16 (speed) → 19, 20.

Each coder does one *Observe the real `ls`* experiment before coding and brings the result to the review.

---

## 12. Contract Change Log

Any change to a signature or field list in PRD section 8 needs both coders. Record it here.

| Date | Change | Agreed by |
|---|---|---|
| | *(none yet)* | |

---

*Draft v1.0 · Matches `prd.md` v1.0 · Team: npanagopoul, dsakkas*