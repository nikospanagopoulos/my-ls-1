# my-ls-1

A clone of the Unix `ls` command, written in Go for the Zone01 Athens curriculum.
The output is meant to be identical to GNU `ls` on Linux (C locale).

## Requirements

- Linux (the program reads Linux-specific file information)
- Go 1.21 or newer (the code uses the built-in `max` and `min`)

## Build

```
go build -o my-ls-1 .
```

## Usage

```
./my-ls-1 [OPTION]... [FILE]...
```

With no `FILE`, the current directory is listed.

| Option | Meaning |
|--------|---------|
| `-l` | long listing format (permissions, links, owner, group, size, time) |
| `-R` | list sub-directories recursively |
| `-a` | show hidden entries, including `.` and `..` |
| `-A` | show hidden entries, but not `.` and `..` |
| `-r` | reverse the order of the sort |
| `-t` | sort by modification time, newest first |
| `-h` | with `-l`, print sizes like `1.5K`, `12M`, `2.0G` (powers of 1024, rounded up) |
| `-1` | one name per line |
| `-C` | names in columns (this is the default on a terminal) |
| `--color[=WHEN]` | color the names; `WHEN` is `always`, `never` or `auto` (default `auto`, colors only on a terminal) |

Options can be grouped (`-lRa`). When two options conflict (`-a`/`-A`, or
`-l`/`-1`/`-C`), the last one wins, like in GNU `ls`. `--` ends the options.

Colors follow the `LS_COLORS` environment variable when it is set, and sensible
defaults otherwise. The width of the columns comes from `COLUMNS` (80 if unset).

## Behaviour that matches GNU ls

- Files given on the command line are listed first, then the directories,
  with a `dir:` header when there is more than one operand or with `-R`.
- Names are sorted in byte order (like `LC_ALL=C`), `-t` breaks ties by name.
- `-l` prints a `total` line, device numbers as `major, minor`, and the year
  instead of the time for files older than six months.
- Errors are written to the standard error in the format of GNU `ls`
  (`ls: cannot access 'x': No such file or directory`), and the exit status is
  1 for a problem inside a directory and 2 for a serious one.

Known differences: `-l` or `-t` on a directory that can be read but not
searched (`r--`) prints only the error.

## Project layout

```
my-ls-1/
├── main.go                 connects the program to the OS: arguments, terminal, output, exit code
├── go.mod
├── check.sh                compares my-ls-1 with the real ls (all cases of the audit sheet)
├── audit.sh                checks the machine-checkable points of the audit sheet
├── README.md
├── docs/
│   ├── PRD.md
│   └── TASK_CARDS.md
└── internal/               package ls (the whole program, apart from main)
    ├── doc.go              package comment
    ├── options.go          command-line parsing
    ├── entry.go            Entry: one file and its information (lstat/stat)
    ├── stat.go             Linux-specific fields (owner, links, blocks, device numbers)
    ├── list.go             reads the entries of a directory
    ├── sorting.go          name / time sorting and reversing
    ├── names.go            user and group names, with a cache
    ├── longformat.go       the -l format
    ├── human.go            sizes for -h
    ├── columns.go          the column layout
    ├── color.go            LS_COLORS and the escape codes
    ├── terminal.go         is the output a terminal?
    ├── run.go              the whole program: Run(args, env) returns the output, errors, status
    └── *_test.go           unit tests, one file for each file above
```

Only `main` prints and exits; everything else is a pure function of its
arguments, which makes it easy to test.

## Tests and checks

```
gofmt -l .          # must print nothing
go vet ./...
go test -cover ./...
./check.sh          # compares with the real ls, case by case, on a tree it builds itself
./audit.sh          # the machine-checkable points of the audit sheet
```

### Speed (`time ./my-ls-1 -R ~`)

The target is less than 1.5 seconds. The first run after a long pause can take
about 10 seconds on WSL2, and so does the real `ls -R ~`: the disk cache of the
operating system is cold, and the time goes to reading the directories from the
disk. To warm the cache before measuring, read the tree once with the real `ls`:

```
ls -R ~ > /dev/null 2>&1                   # warm-up: not measured
time ./my-ls-1 -R ~ > /dev/null 2>&1       # the measured run
```

On a warm cache, `-R ~` (about 270 000 lines) takes under one second.

Only the allowed standard packages are used: `fmt`, `os`, `os/user`,
`strconv`, `strings`, `syscall`, `time`, `errors`, `io/fs` (and `testing` in tests).
`os/exec` is never used.

A Zone01 Athens team project.

| Zone01 login | GitHub 
|---|---|
| **npanagopoul** | [nikospanagopoulos (Nikolaos Panagopoulos)](https://github.com/nikospanagopoulos) |
| **dsakkas** | [dimsakkas](https://github.com/dimsakkas) |