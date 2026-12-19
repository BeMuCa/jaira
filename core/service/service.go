// Package service installs 'jaira web' as a background service of the person
// who runs it: a systemd user unit on Linux, a launchd agent on macOS and a
// scheduled task that starts at logon on Windows. It listens on loopback like
// the foreground command and needs no administrator rights anywhere.
//
// Everything that touches the machine goes through a Manager: the files it
// writes live under its Home, and the commands it runs go through its Run, so a
// test can point both at a fake and never touch the real service manager.
package service

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/BeMuCa/jaira/core/ticket"
)

// What the service is called to each service manager.
const (
	UnitName = "jaira-web.service"
	Label    = "dev.jaira.web"
	TaskName = "jaira-web"
)

// Runner runs a command and returns its combined output.
type Runner func(name string, args ...string) ([]byte, error)

// ExecRunner is the Runner that starts real processes.
func ExecRunner(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// Spec is what the service runs.
type Spec struct {
	Exe  string // absolute path of the jaira binary
	Port int
	// Env is extra environment, "KEY=value". A service manager hands a thin
	// environment to what it starts, so the PATH git is found on goes here.
	// Windows runs the task with the user's own environment and ignores it.
	Env []string
}

// Manager installs, restarts and removes the service for one user.
type Manager struct {
	GOOS string
	Home string
	// ConfigHome is where systemd looks for user units; empty is Home/.config.
	ConfigHome string
	// StateDir is where the service's own files go; empty is Home/.jaira.
	StateDir string
	UID      int
	User     string // DOMAIN\name, for the Windows task
	Run      Runner
}

// Validate refuses what a service file cannot carry, before anything is written.
func (s Spec) Validate(goos string) error {
	if goos != "linux" && goos != "darwin" && goos != "windows" {
		return fmt.Errorf("--install-service supports linux, darwin and windows, not %s", goos)
	}
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("--install-service needs a fixed port between 1 and 65535, not %d", s.Port)
	}
	if s.Exe == "" {
		return errors.New("no executable to run")
	}
	for _, v := range append([]string{s.Exe}, s.Env...) {
		if strings.ContainsFunc(v, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			return fmt.Errorf("%q has a control character; a service file cannot carry it", v)
		}
	}
	if goos == "windows" && strings.Contains(s.Exe, `"`) {
		return fmt.Errorf("%q has a double quote; a Windows path cannot", s.Exe)
	}
	return nil
}

func (m Manager) configHome() string {
	if m.ConfigHome != "" {
		return m.ConfigHome
	}
	return filepath.Join(m.Home, ".config")
}

func (m Manager) stateDir() string {
	if m.StateDir != "" {
		return m.StateDir
	}
	return filepath.Join(m.Home, ".jaira")
}

// LogPath is where the service's own output (what the command prints, not its
// log) goes where the manager does not keep it itself.
func (m Manager) LogPath() string { return filepath.Join(m.stateDir(), "web-service.log") }

// File is the unit or plist the service is installed as; empty on Windows,
// where the task lives in the Task Scheduler.
func (m Manager) File() string {
	switch m.GOOS {
	case "linux":
		return filepath.Join(m.configHome(), "systemd", "user", UnitName)
	case "darwin":
		return filepath.Join(m.Home, "Library", "LaunchAgents", Label+".plist")
	}
	return ""
}

// taskFile is the task definition the Windows install last handed to schtasks.
func (m Manager) taskFile() string { return filepath.Join(m.stateDir(), "web-task.xml") }

func (m Manager) domain() string { return "gui/" + strconv.Itoa(m.UID) }

func (m Manager) sh(name string, args ...string) error {
	out, err := m.Run(name, args...)
	if err != nil {
		if o := strings.TrimSpace(string(out)); o != "" {
			return fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, o)
		}
		return fmt.Errorf("%s %s: %v", name, strings.Join(args, " "), err)
	}
	return nil
}

// Installed says whether the service is set up.
func (m Manager) Installed() bool {
	if f := m.File(); f != "" {
		_, err := os.Stat(f)
		return err == nil
	}
	return m.GOOS == "windows" && m.sh("schtasks", "/Query", "/TN", TaskName) == nil
}

// Install writes the service and starts it, replacing one that is there. A
// step that fails puts back what was there before (nothing, on a first
// install) and returns the error.
func (m Manager) Install(s Spec) error {
	if err := s.Validate(m.GOOS); err != nil {
		return err
	}
	if m.GOOS == "windows" {
		return m.installTask(s)
	}
	f := m.File()
	prev, perr := os.ReadFile(f)
	hadPrev := perr == nil
	var body string
	if m.GOOS == "linux" {
		body = Unit(s)
	} else {
		body = Plist(s, m.LogPath())
		if err := os.MkdirAll(m.stateDir(), 0o755); err != nil {
			return err
		}
	}
	if err := writeFileAtomic(f, []byte(body)); err != nil {
		return err
	}
	var err error
	if m.GOOS == "linux" {
		if err = m.sh("systemctl", "--user", "daemon-reload"); err == nil {
			if err = m.sh("systemctl", "--user", "enable", UnitName); err == nil {
				err = m.sh("systemctl", "--user", "restart", UnitName)
			}
		}
	} else {
		// A loaded agent is replaced, not kept: bootout first, whether or not
		// it was there.
		_ = m.sh("launchctl", "bootout", m.domain()+"/"+Label)
		err = m.sh("launchctl", "bootstrap", m.domain(), f)
	}
	if err != nil {
		m.rollback(f, prev, hadPrev)
		return err
	}
	return nil
}

// rollback puts the machine back as it was before a failed Install: the file
// and the service manager's state both. Every step is best effort; the error
// that matters is the one Install returns.
func (m Manager) rollback(f string, prev []byte, hadPrev bool) {
	switch {
	case m.GOOS == "linux" && !hadPrev:
		// enable may have gone through before restart failed; it left a symlink
		// that names a unit that is about to be gone.
		_ = m.sh("systemctl", "--user", "disable", "--now", UnitName)
		_ = os.Remove(f)
		_ = m.sh("systemctl", "--user", "daemon-reload")
	case m.GOOS == "linux":
		_ = writeFileAtomic(f, prev)
		_ = m.sh("systemctl", "--user", "daemon-reload")
		_ = m.sh("systemctl", "--user", "restart", UnitName) // the old service may be stopped by now
	case !hadPrev:
		_ = m.sh("launchctl", "bootout", m.domain()+"/"+Label)
		_ = os.Remove(f)
	default:
		// the old agent was booted out before the new one failed to load
		_ = writeFileAtomic(f, prev)
		_ = m.sh("launchctl", "bootstrap", m.domain(), f)
	}
}

func (m Manager) installTask(s Spec) error {
	// The file stays: it is what a failed reinstall goes back to and what Port
	// reads, bytes this code wrote with a known encoding.
	xmlFile := m.taskFile()
	prev, perr := os.ReadFile(xmlFile)
	if err := writeFileAtomic(xmlFile, TaskXML(s, m.User)); err != nil {
		return err
	}
	create := func() error { return m.sh("schtasks", "/Create", "/TN", TaskName, "/XML", xmlFile, "/F") }
	if err := create(); err != nil {
		if perr == nil {
			_ = writeFileAtomic(xmlFile, prev)
		} else {
			_ = os.Remove(xmlFile)
		}
		return err
	}
	_ = m.sh("schtasks", "/End", "/TN", TaskName)
	err := m.sh("schtasks", "/Run", "/TN", TaskName)
	if err == nil {
		return nil
	}
	// /Create /F already replaced the old task: put its definition back and
	// start it, or when that cannot be done leave no task at all.
	if perr == nil && writeFileAtomic(xmlFile, prev) == nil && create() == nil {
		_ = m.sh("schtasks", "/Run", "/TN", TaskName)
	} else {
		_ = m.sh("schtasks", "/Delete", "/TN", TaskName, "/F")
		_ = os.Remove(xmlFile)
	}
	return err
}

// Restart restarts the installed service on the binary now on disk. The
// caller has checked Installed.
func (m Manager) Restart() error {
	switch m.GOOS {
	case "linux":
		return m.sh("systemctl", "--user", "try-restart", UnitName)
	case "darwin":
		return m.sh("launchctl", "kickstart", "-k", m.domain()+"/"+Label)
	}
	_ = m.sh("schtasks", "/End", "/TN", TaskName)
	return m.sh("schtasks", "/Run", "/TN", TaskName)
}

// Stop stops the installed service without removing it; stopping one that is
// not running may be an error (bootout, /End), which the caller ignores. The
// caller has checked Installed.
func (m Manager) Stop() error {
	switch m.GOOS {
	case "linux":
		return m.sh("systemctl", "--user", "stop", UnitName)
	case "darwin":
		return m.sh("launchctl", "bootout", m.domain()+"/"+Label)
	}
	return m.sh("schtasks", "/End", "/TN", TaskName)
}

// Start starts the installed service that Stop stopped.
func (m Manager) Start() error {
	switch m.GOOS {
	case "linux":
		return m.sh("systemctl", "--user", "start", UnitName)
	case "darwin":
		return m.sh("launchctl", "bootstrap", m.domain(), m.File())
	}
	return m.sh("schtasks", "/Run", "/TN", TaskName)
}

// Uninstall stops the service and removes it; it reports false, and does
// nothing, when none is installed. Stopping a service that is not running is
// not an error.
func (m Manager) Uninstall() (bool, error) {
	if !m.Installed() {
		return false, nil
	}
	switch m.GOOS {
	case "linux":
		_ = m.sh("systemctl", "--user", "disable", "--now", UnitName)
	case "darwin":
		_ = m.sh("launchctl", "bootout", m.domain()+"/"+Label)
	default:
		_ = m.sh("schtasks", "/End", "/TN", TaskName)
		err := m.sh("schtasks", "/Delete", "/TN", TaskName, "/F")
		_ = os.Remove(m.taskFile())
		return true, err
	}
	if err := os.Remove(m.File()); err != nil && !os.IsNotExist(err) {
		return true, err
	}
	if m.GOOS == "linux" {
		_ = m.sh("systemctl", "--user", "daemon-reload")
	}
	return true, nil
}

var portRE = regexp.MustCompile(`--port(?:</string>\s*<string>|[ "]+)(\d+)`)

// Port is the port the installed service was set up with; 0 when it cannot
// be told.
func (m Manager) Port() int {
	var def []byte
	if f := m.File(); f != "" {
		def, _ = os.ReadFile(f)
	} else if m.GOOS == "windows" {
		// UTF-16LE, as TaskXML wrote it: the digits and flags are ASCII, so
		// dropping the zero bytes leaves them readable.
		def, _ = os.ReadFile(m.taskFile())
		def = bytes.ReplaceAll(def, []byte{0}, nil)
	}
	if g := portRE.FindSubmatch(def); g != nil {
		n, _ := strconv.Atoi(string(g[1]))
		return n
	}
	return 0
}

// writeFileAtomic writes beside the file and renames over it, so a reader (the
// service manager, a crash) never sees half a file.
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(path, data)
}

// sdQuote quotes one word of a systemd unit. Inside double quotes systemd
// still reads backslash escapes and %-specifiers, and in ExecStart also $VAR,
// so each of those is doubled or escaped.
func sdQuote(s string, execLine bool) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`).Replace(s)
	if execLine {
		s = strings.ReplaceAll(s, "$", "$$")
	}
	return `"` + s + `"`
}

// Unit is the systemd user unit that runs the board.
func Unit(s Spec) string {
	var b strings.Builder
	b.WriteString("[Unit]\nDescription=jaira web board\n\n[Service]\n")
	fmt.Fprintf(&b, "ExecStart=%s web --no-open --port %d\n", sdQuote(s.Exe, true), s.Port)
	for _, e := range s.Env {
		fmt.Fprintf(&b, "Environment=%s\n", sdQuote(e, false))
	}
	b.WriteString("Restart=on-failure\nRestartSec=5\n\n[Install]\nWantedBy=default.target\n")
	return b.String()
}

func xmlText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Plist is the launchd agent that runs the board. It starts at login and is
// started again only when it fails, not when it was stopped on purpose.
func Plist(s Spec, logPath string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + Label + `</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, a := range []string{s.Exe, "web", "--no-open", "--port", strconv.Itoa(s.Port)} {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", xmlText(a))
	}
	b.WriteString("\t</array>\n")
	if len(s.Env) > 0 {
		b.WriteString("\t<key>EnvironmentVariables</key>\n\t<dict>\n")
		for _, e := range s.Env {
			k, v, _ := strings.Cut(e, "=")
			fmt.Fprintf(&b, "\t\t<key>%s</key>\n\t\t<string>%s</string>\n", xmlText(k), xmlText(v))
		}
		b.WriteString("\t</dict>\n")
	}
	fmt.Fprintf(&b, `	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>StandardOutPath</key>
	<string>%[1]s</string>
	<key>StandardErrorPath</key>
	<string>%[1]s</string>
</dict>
</plist>
`, xmlText(logPath))
	return b.String()
}

// TaskXML is the Task Scheduler definition, as the UTF-16 file schtasks reads.
// It starts the board at the user's logon through conhost --headless, which is
// what keeps a console window from opening. The path is quoted as a Windows
// command line; a % in it is passed on as it is.
func TaskXML(s Spec, user string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
`)
	if user != "" {
		fmt.Fprintf(&b, "      <UserId>%s</UserId>\n", xmlText(user))
	}
	b.WriteString("    </LogonTrigger>\n  </Triggers>\n  <Principals>\n    <Principal id=\"Author\">\n")
	if user != "" {
		fmt.Fprintf(&b, "      <UserId>%s</UserId>\n", xmlText(user))
	}
	b.WriteString(`      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <RestartOnFailure>
      <Interval>PT1M</Interval>
      <Count>3</Count>
    </RestartOnFailure>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>conhost.exe</Command>
`)
	fmt.Fprintf(&b, "      <Arguments>%s</Arguments>\n", xmlText(fmt.Sprintf(`--headless "%s" web --no-open --port %d`, s.Exe, s.Port)))
	b.WriteString("    </Exec>\n  </Actions>\n</Task>\n")
	u := utf16.Encode([]rune(b.String()))
	out := []byte{0xFF, 0xFE}
	for _, c := range u {
		out = append(out, byte(c), byte(c>>8))
	}
	return out
}
