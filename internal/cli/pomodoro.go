package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tgr-wjya/timers/internal/ipc"
	"github.com/tgr-wjya/timers/internal/timer"
)

func RunPomodoro(args []string) error {
	client, err := getClient()
	if err != nil {
		return fmt.Errorf("failed to connect to daemon: %w", err)
	}
	defer client.Close()

	if len(args) > 0 && args[0] == "next" {
		resp, err := client.Send(ipc.Request{Action: "pomo_next"})
		if err != nil {
			return err
		}
		if resp.Status != "ok" {
			return fmt.Errorf("error: %s", resp.Message)
		}
		if resp.Timer != nil {
			fmt.Printf("Pomodoro advanced: '%s' [%s] — alerts at %s\n",
				resp.Timer.Title, resp.Timer.Duration.String(), resp.Timer.TargetEnd.Format("15:04:05"))
		} else {
			fmt.Println(resp.Message)
		}
		return nil
	}

	taskName := "Pomodoro"
	var durationSec, breakSec, longBreakSec, rounds int
	var mute bool

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--work" && i+1 < len(args):
			if dur, err := timer.ParseDuration(args[i+1]); err == nil {
				durationSec = int(dur.Seconds())
			}
			i++
		case arg == "--break" && i+1 < len(args):
			if dur, err := timer.ParseDuration(args[i+1]); err == nil {
				breakSec = int(dur.Seconds())
			}
			i++
		case arg == "--long" && i+1 < len(args):
			if dur, err := timer.ParseDuration(args[i+1]); err == nil {
				longBreakSec = int(dur.Seconds())
			}
			i++
		case arg == "--rounds" && i+1 < len(args):
			if r, err := strconv.Atoi(args[i+1]); err == nil && r > 0 {
				rounds = r
			}
			i++
		case arg == "-m" || arg == "--mute":
			mute = true
		case !strings.HasPrefix(arg, "-"):
			taskName = arg
		}
	}

	resp, err := client.Send(ipc.Request{
		Action:       "pomo_start",
		Title:        taskName,
		DurationSec:  durationSec,
		BreakSec:     breakSec,
		LongBreakSec: longBreakSec,
		Rounds:       rounds,
		Mute:         mute,
	})
	if err != nil {
		return err
	}
	if resp.Status != "ok" || resp.Timer == nil {
		return fmt.Errorf("error: %s", resp.Message)
	}

	tm := resp.Timer
	fmt.Printf("Pomodoro started: '%s' [%s] — alerts at %s\n",
		tm.Title, tm.Duration.String(), tm.TargetEnd.Format("15:04:05"))
	fmt.Println("Run 'timer pomodoro next' when finished to advance to the next break/work interval.")

	return nil
}
