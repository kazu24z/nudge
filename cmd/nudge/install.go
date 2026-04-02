package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"text/template"

	"github.com/spf13/cobra"
)

// deriveNudgedPath returns the path to nudged from the nudge binary path.
// It simply appends 'd' to the base name.
func deriveNudgedPath(selfPath string) string {
	dir := filepath.Dir(selfPath)
	base := filepath.Base(selfPath)
	return filepath.Join(dir, base+"d")
}

// launchdPlistTemplate is the template for the macOS launchd plist.
const launchdPlistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
    "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.local.nudge</string>
    <key>ProgramArguments</key>
    <array>
        <string>{{.NudgedPath}}</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/tmp/nudge.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/nudge.err.log</string>
</dict>
</plist>
`

// systemdUnitTemplate is the template for the Linux systemd user unit.
const systemdUnitTemplate = `[Unit]
Description=nudge health reminder daemon
After=graphical-session.target

[Service]
ExecStart={{.NudgedPath}}
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=default.target
`

// writeLaunchdPlist writes the launchd plist file to dir/com.local.nudge.plist.
func writeLaunchdPlist(dir, nudgedPath string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("install: failed to create directory %s: %w", dir, err)
	}

	plistPath := filepath.Join(dir, "com.local.nudge.plist")
	f, err := os.Create(plistPath)
	if err != nil {
		return fmt.Errorf("install: failed to create plist %s: %w", plistPath, err)
	}
	defer f.Close()

	tmpl, err := template.New("plist").Parse(launchdPlistTemplate)
	if err != nil {
		return fmt.Errorf("install: failed to parse plist template: %w", err)
	}

	data := struct{ NudgedPath string }{NudgedPath: nudgedPath}
	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("install: failed to write plist: %w", err)
	}

	return nil
}

// writeSystemdUnit writes the systemd unit file to dir/nudge.service.
func writeSystemdUnit(dir, nudgedPath string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("install: failed to create directory %s: %w", dir, err)
	}

	unitPath := filepath.Join(dir, "nudge.service")
	f, err := os.Create(unitPath)
	if err != nil {
		return fmt.Errorf("install: failed to create unit file %s: %w", unitPath, err)
	}
	defer f.Close()

	tmpl, err := template.New("unit").Parse(systemdUnitTemplate)
	if err != nil {
		return fmt.Errorf("install: failed to parse unit template: %w", err)
	}

	data := struct{ NudgedPath string }{NudgedPath: nudgedPath}
	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("install: failed to write unit file: %w", err)
	}

	return nil
}

// newInstallCmd creates the `nudge install` cobra command.
func newInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: "Install nudge as an OS auto-start service",
		RunE: func(cmd *cobra.Command, args []string) error {
			self, err := os.Executable()
			if err != nil {
				return fmt.Errorf("install: failed to determine executable path: %w", err)
			}
			nudgedPath := deriveNudgedPath(self)

			switch runtime.GOOS {
			case "darwin":
				return installDarwin(nudgedPath)
			case "linux":
				return installLinux(nudgedPath)
			default:
				return fmt.Errorf("install: unsupported OS: %s", runtime.GOOS)
			}
		},
	}
}

// newUninstallCmd creates the `nudge uninstall` cobra command.
func newUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "Uninstall the nudge auto-start service",
		RunE: func(cmd *cobra.Command, args []string) error {
			switch runtime.GOOS {
			case "darwin":
				return uninstallDarwin()
			case "linux":
				return uninstallLinux()
			default:
				return fmt.Errorf("uninstall: unsupported OS: %s", runtime.GOOS)
			}
		},
	}
}

func installDarwin(nudgedPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("install: failed to determine home dir: %w", err)
	}

	launchAgentsDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := writeLaunchdPlist(launchAgentsDir, nudgedPath); err != nil {
		return err
	}

	plistPath := filepath.Join(launchAgentsDir, "com.local.nudge.plist")
	if err := exec.Command("launchctl", "load", plistPath).Run(); err != nil {
		return fmt.Errorf("install: launchctl load failed: %w", err)
	}

	fmt.Println("nudge installed and started via launchd")
	return nil
}

func uninstallDarwin() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("uninstall: failed to determine home dir: %w", err)
	}

	plistPath := filepath.Join(home, "Library", "LaunchAgents", "com.local.nudge.plist")

	if err := exec.Command("launchctl", "unload", plistPath).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "uninstall: launchctl unload failed (may not be loaded): %v\n", err)
	}

	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("uninstall: failed to remove plist: %w", err)
	}

	fmt.Println("nudge uninstalled from launchd")
	return nil
}

func installLinux(nudgedPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("install: failed to determine home dir: %w", err)
	}

	systemdUserDir := filepath.Join(home, ".config", "systemd", "user")
	if err := writeSystemdUnit(systemdUserDir, nudgedPath); err != nil {
		return err
	}

	if err := exec.Command("systemctl", "--user", "daemon-reload").Run(); err != nil {
		return fmt.Errorf("install: systemctl daemon-reload failed: %w", err)
	}
	if err := exec.Command("systemctl", "--user", "enable", "--now", "nudge").Run(); err != nil {
		return fmt.Errorf("install: systemctl enable failed: %w", err)
	}

	fmt.Println("nudge installed and started via systemd")
	return nil
}

func uninstallLinux() error {
	if err := exec.Command("systemctl", "--user", "disable", "--now", "nudge").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "uninstall: systemctl disable failed (may not be enabled): %v\n", err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("uninstall: failed to determine home dir: %w", err)
	}

	unitPath := filepath.Join(home, ".config", "systemd", "user", "nudge.service")
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("uninstall: failed to remove unit file: %w", err)
	}

	fmt.Println("nudge uninstalled from systemd")
	return nil
}
