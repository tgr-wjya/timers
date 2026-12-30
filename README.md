[![CI](https://github.com/tgr-wjya/timers/actions/workflows/ci.yml/badge.svg)](https://github.com/tgr-wjya/timers/actions/workflows/ci.yml)

# timers

zero-drift cross-platform cli timer in go with an auto-spawning background daemon, cgo-free sqlite history, pomodoro workflow, and native desktop alerts.

no electron bloat, no drifting `time.Sleep` counters after laptop sleep, and zero cgo dependencies to cross-compile for linux, macos, and windows.

## cross-platform support

| platform | ipc transport | database path | notifications | audio fallback |
| --- | --- | --- | --- | --- |
| linux | unix domain socket (`$XDG_RUNTIME_DIR/timer.sock`) | `$XDG_DATA_HOME/timer/timers.db` (`~/.local/share/timer/timers.db`) | `notify-send` | freedesktop / embedded wav via `pw-play`, `paplay`, `aplay` |
| macos | unix domain socket | `~/Library/Application Support/timer/timers.db` | `osascript` (argv-safe) | `afplay` (`Ping.aiff`/`Glass.aiff` or embedded wav) |
| windows | named pipe (`\\.\pipe\timers-<user>`) | `%AppData%\timer\timers.db` | toast notification (hidden powershell, registered AUMID, XML-escaped) | embedded wav via `Media.SoundPlayer` (hidden powershell) |

override paths explicitly with `TIMER_SOCKET` and `TIMER_DB`.

## install

via go install:

```sh
go install github.com/tgr-wjya/timers/cmd/timer@latest
```

or download prebuilt archives (`linux`/`darwin`/`windows`, `amd64`/`arm64`) from [github releases](https://github.com/tgr-wjya/timers/releases), or build from source:

```sh
git clone https://github.com/tgr-wjya/timers.git
cd timers
CGO_ENABLED=0 go build -o timer ./cmd/timer
```

## quickstart

```sh
# start a 25-minute focus session
timer 25m

# start a named timer with -t / --title (or positional title)
timer 1h30m -t "deep work"
timer 10m "quick sprint" -m

# watch a running timer live in the foreground
timer 25m -t "coding" -f

# start a custom pomodoro cycle
timer pomodoro "refactoring" --work 25m --break 5m --long 15m --rounds 4
```

## commands

| command | what it does | example |
| --- | --- | --- |
| `timer <duration>` | start a new timer (`25m`, `1h30m`, `45s`, `1.5h`, `1d`) | `timer 25m -t "deep work"` |
| `timer list` (`ls`) | list active and paused timers | `timer list` |
| `timer pause <id>` | pause a running timer | `timer pause 1` |
| `timer resume <id>` | resume a paused timer without clock drift | `timer resume 1` |
| `timer cancel <id\|all>` | cancel one or all active timers | `timer cancel all` |
| `timer watch <id>` | attach live countdown progress bar | `timer watch 1` |
| `timer pomodoro [task]` (`pomo`) | start a pomodoro cycle (`next` advances stage) | `timer pomodoro "docs" --rounds 4` |
| `timer log` (`history`) | view session history from sqlite | `timer log --today -l 10` |
| `timer stats` | view focus time summary and completion rate | `timer stats --week` |
| `timer daemon [status\|stop]` | inspect or stop background daemon | `timer daemon status` |
| `timer version` | print binary version | `timer --version` |

## flags

```text
timer flags:
  -t, --title <text>   custom title for the timer
  -m, --mute           disable audio chime for this timer
  -f, --watch          attach and watch live countdown in foreground
      --tag <csv>      comma-separated tags (e.g. --tag coding,client)

pomodoro flags:
      --work <dur>     focus block duration (default: 25m)
      --break <dur>    short break duration (default: 5m)
      --long <dur>     long break duration (default: 15m)
      --rounds <n>     rounds before long break (default: 4)
  -m, --mute           disable audio chime for the focus block

log & stats flags:
  -l, --limit <n>      maximum number of log entries (default: 30)
      --today          entries since start of today
      --yesterday      entries since start of yesterday
      --week           entries from the last 7 days
      --since <dur>    entries from the last duration (e.g. --since 12h)

general flags:
  -h, --help           show help message
  -v, --version        show version information
```

## how it works

- **auto-spawning daemon:** any client command pings the local unix socket or windows named pipe. if the daemon is missing, it spawns a detached hidden background process (`Setsid` on unix, `HideWindow` + `CREATE_NO_WINDOW` on windows) and waits until ready.
- **zero-drift wall-clock engine:** tracks `TargetEnd = StartedAt + Duration` instead of `time.Sleep` increments. pausing captures remaining duration and shifts `TargetEnd` on resume, so system suspend never causes drift.
- **cgo-free sqlite:** uses `modernc.org/sqlite` in wal mode for session history and analytics with zero c toolchain required.
- **terminal-aware output:** enables `ENABLE_VIRTUAL_TERMINAL_PROCESSING` on windows consoles, renders unicode clock glyphs and osc 2 tab titles on ttys, and strips escape sequences when piped.

## find me

[portfolio](https://tegarwk.dev) · [linkedin](https://linkedin.com/in/tegar-wijaya-kusuma-591a881b9) · [email](mailto:tgrwjya6371@gmail.com)

---
made with ◉‿◉
