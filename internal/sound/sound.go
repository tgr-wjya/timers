package sound

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/mattn/go-isatty"
	"github.com/tgr-wjya/timers/assets/sounds"
)

type SoundKind string

const (
	SoundComplete SoundKind = "complete"
	SoundAlarm    SoundKind = "alarm"
)

func ensureChimeFile() (string, error) {
	if len(sounds.ChimeWAV) == 0 {
		return "", fmt.Errorf("embedded chime unavailable")
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil || cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), fmt.Sprintf("timer-%d", os.Getuid()))
	}
	dir := filepath.Join(cacheDir, "timer")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	target := filepath.Join(dir, "chime.wav")
	if info, err := os.Stat(target); err == nil && info.Size() == int64(len(sounds.ChimeWAV)) {
		return target, nil
	}
	tmp, err := os.CreateTemp(dir, "chime-*.wav")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(sounds.ChimeWAV); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	return target, nil
}

func Play(kind SoundKind) {
	if isatty.IsTerminal(os.Stderr.Fd()) || isatty.IsCygwinTerminal(os.Stderr.Fd()) {
		fmt.Fprint(os.Stderr, "\a")
	}

	go func() {
		switch runtime.GOOS {
		case "darwin":
			file := "/System/Library/Sounds/Glass.aiff"
			if kind == SoundAlarm {
				file = "/System/Library/Sounds/Ping.aiff"
			}
			if _, err := os.Stat(file); err != nil {
				if chime, cErr := ensureChimeFile(); cErr == nil {
					file = chime
				}
			}
			_ = exec.Command("afplay", file).Run()

		case "windows":
			if chime, err := ensureChimeFile(); err == nil {
				cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command",
					"(New-Object Media.SoundPlayer $env:TIMER_SOUND_FILE).PlaySync()")
				cmd.Env = append(os.Environ(), "TIMER_SOUND_FILE="+chime)
				hideWindow(cmd)
				if err := cmd.Run(); err == nil {
					return
				}
			}
			cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command",
				"[System.Media.SystemSounds]::Exclamation.Play()")
			hideWindow(cmd)
			_ = cmd.Run()

		default: // Linux / Unix
			file := "/usr/share/sounds/freedesktop/stereo/complete.oga"
			if kind == SoundAlarm {
				file = "/usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga"
			}
			if _, err := os.Stat(file); err != nil {
				if chime, cErr := ensureChimeFile(); cErr == nil {
					file = chime
				}
			}
			for _, bin := range []string{"pw-play", "paplay", "aplay"} {
				if path, err := exec.LookPath(bin); err == nil {
					if err := exec.Command(path, file).Run(); err == nil {
						return
					}
				}
			}
		}
	}()
}
