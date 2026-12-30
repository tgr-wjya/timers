package notify

import (
	"os"
	"os/exec"
	"runtime"
)

const windowsToastScript = `
$title = [Security.SecurityElement]::Escape($env:TIMER_NOTIFY_TITLE)
$msg = [Security.SecurityElement]::Escape($env:TIMER_NOTIFY_MSG)
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] > $null
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml("<toast><visual><binding template='ToastGeneric'><text>$title</text><text>$msg</text></binding></visual></toast>")
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe').Show($toast)
`

const macOSNotifyScript = `on run argv
display notification (item 2 of argv) with title (item 1 of argv)
end run`

func Send(title, message string, critical bool) {
	go func() {
		switch runtime.GOOS {
		case "darwin":
			cmd := exec.Command("osascript", "-e", macOSNotifyScript, "--", title, message)
			_ = cmd.Run()
		case "windows":
			cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", windowsToastScript)
			cmd.Env = append(os.Environ(),
				"TIMER_NOTIFY_TITLE="+title,
				"TIMER_NOTIFY_MSG="+message,
			)
			hideWindow(cmd)
			_ = cmd.Run()
		default:
			if path, err := exec.LookPath("notify-send"); err == nil {
				args := []string{"--app-name=timer", "--icon=alarm-symbolic"}
				if critical {
					args = append(args, "--urgency=critical")
				}
				args = append(args, title, message)
				_ = exec.Command(path, args...).Run()
			}
		}
	}()
}
