package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tgr-wjya/timers/internal/daemon"
	"github.com/tgr-wjya/timers/internal/ipc"
	"github.com/tgr-wjya/timers/internal/storage"
	"github.com/tgr-wjya/timers/internal/timer"
)

var Version = "dev"

const HelpText = `Usage:
  timer <duration> [title] [flags]       Start a new timer (e.g. timer 25m "Work", timer 1h30m)
  timer list                             List all running and paused timers (alias: ls)
  timer pause <id>                       Pause a running timer
  timer resume <id>                      Resume a paused timer
  timer cancel <id|all>                  Cancel an active timer or all timers
  timer watch <id>                       Watch live timer countdown in terminal
  timer pomodoro [task] [flags]          Start a Pomodoro cycle (alias: pomo)
  timer log [flags]                      View completed timer sessions (alias: history)
  timer stats [flags]                    View focus time summary and statistics
  timer daemon [start|stop|status]       Manage background timer daemon
  timer version                          Print version information

Timer flags:
  -t, --title <text>   Custom title for the timer
  -m, --mute           Disable audio chime for this timer
  -f, --watch          Attach and watch live countdown in foreground
      --tag <csv>      Add comma-separated tags (e.g. --tag coding,client)

Pomodoro flags:
      --work <dur>     Focus block duration (default: 25m)
      --break <dur>    Short break duration (default: 5m)
      --long <dur>     Long break duration (default: 15m)
      --rounds <n>     Rounds before long break (default: 4)
  -m, --mute           Disable audio chime for the focus block

Log & stats flags:
  -l, --limit <n>      Maximum number of log entries to display (default: 30)
      --today          Entries since start of today
      --yesterday      Entries since start of yesterday
      --week           Entries from the last 7 days
      --since <dur>    Entries from the last duration (e.g. --since 12h)

General flags:
  -h, --help           Show this help message
  -v, --version        Show version information
`

func Execute(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Print(HelpText)
		return nil
	}

	cmd := args[0]

	switch cmd {
	case "version", "-v", "--version":
		fmt.Printf("timer %s\n", Version)
		return nil
	case "list", "ls":
		return RunList(args[1:])
	case "pause":
		return RunPause(args[1:])
	case "resume":
		return RunResume(args[1:])
	case "cancel":
		return RunCancel(args[1:])
	case "watch":
		return RunWatch(args[1:])
	case "pomodoro", "pomo":
		return RunPomodoro(args[1:])
	case "log", "history":
		return RunLog(args[1:])
	case "stats":
		return RunStats(args[1:])
	case "daemon":
		return RunDaemon(args[1:])
	default:
		_, err := timer.ParseDuration(cmd)
		if err == nil {
			return RunStart(args)
		}
		if strings.IndexAny(cmd, "0123456789") == 0 {
			return err
		}
		return fmt.Errorf("unknown command %q\nRun 'timer --help' for usage.", cmd)
	}
}

func getClient() (*ipc.Client, error) {
	return daemon.EnsureDaemonRunning("", "")
}

func getStore() (*storage.Store, error) {
	dbPath := daemon.DefaultDBPath()
	return storage.NewStore(dbPath)
}

func parseTimeFilter(args []string) (time.Time, int) {
	since := time.Now().Add(-24 * time.Hour)
	limit := 30

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--today":
			now := time.Now()
			since = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		case "--yesterday":
			now := time.Now().Add(-24 * time.Hour)
			since = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		case "--week":
			since = time.Now().Add(-7 * 24 * time.Hour)
		case "--since":
			if i+1 < len(args) {
				if dur, err := timer.ParseDuration(args[i+1]); err == nil {
					since = time.Now().Add(-dur)
				}
				i++
			}
		case "-l", "--limit":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
					limit = n
				}
				i++
			}
		}
	}

	return since, limit
}
