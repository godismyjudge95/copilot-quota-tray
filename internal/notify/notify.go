package notify

import (
	"fmt"
	"os/exec"
	"strings"
)

// Send sends a Windows balloon notification using PowerShell.
func Send(title, message string) error {
	psScript := fmt.Sprintf(`
Add-Type -AssemblyName System.Windows.Forms
$notify = New-Object System.Windows.Forms.NotifyIcon
$notify.Icon = [System.Drawing.SystemIcons]::Information
$notify.BalloonTipTitle = '%s'
$notify.BalloonTipText = '%s'
$notify.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Info
$notify.Visible = $true
$notify.ShowBalloonTip(5000)
Start-Sleep -Seconds 6
$notify.Dispose()
`, escapePowerShell(title), escapePowerShell(message))

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	_, err := cmd.CombinedOutput()
	return err
}

func escapePowerShell(s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	s = strings.ReplaceAll(s, "`", "``")
	s = strings.ReplaceAll(s, "\r\n", "' + [char]13 + [char]10 + '")
	s = strings.ReplaceAll(s, "\n", "' + [char]10 + '")
	return s
}
