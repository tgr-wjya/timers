package cli

import (
	"fmt"
	"strconv"
	"github.com/tgr-wjya/timers/internal/ipc"
)

func parseID(args []string, cmdName string) (int, error) {
	if len(args) == 0 {
		return 0, fmt.Errorf("timer ID required (e.g. 'timer %s 1')", cmdName)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid timer ID %q: must be integer", args[0])
	}
	return id, nil
}

func sendAction(action string, id int) (*ipc.Response, error) {
	client, err := getClient()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %w", err)
	}
	defer client.Close()

	resp, err := client.Send(ipc.Request{Action: action, ID: id})
	if err != nil {
		return nil, err
	}
	if resp.Status != "ok" {
		return nil, fmt.Errorf("error: %s", resp.Message)
	}
	return &resp, nil
}

func RunPause(args []string) error {
	id, err := parseID(args, "pause")
	if err != nil {
		return err
	}
	resp, err := sendAction("pause", id)
	if err != nil {
		return err
	}
	fmt.Printf("Timer #%d '%s' paused.\n", id, resp.Timer.Title)
	return nil
}

func RunResume(args []string) error {
	id, err := parseID(args, "resume")
	if err != nil {
		return err
	}
	resp, err := sendAction("resume", id)
	if err != nil {
		return err
	}
	fmt.Printf("Timer #%d '%s' resumed.\n", id, resp.Timer.Title)
	return nil
}

func RunCancel(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("timer ID or 'all' required (e.g. 'timer cancel 1' or 'timer cancel all')")
	}

	if args[0] == "all" {
		if _, err := sendAction("cancel_all", 0); err != nil {
			return err
		}
		fmt.Println("All active timers cancelled.")
		return nil
	}

	id, err := parseID(args, "cancel")
	if err != nil {
		return err
	}
	if _, err := sendAction("cancel", id); err != nil {
		return err
	}
	fmt.Printf("Timer #%d cancelled.\n", id)
	return nil
}
