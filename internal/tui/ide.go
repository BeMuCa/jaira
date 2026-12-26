package tui

import "os/exec"

// knownIDE is a program o can open a file at a line in, and the template that
// does it. Terminal editors are not here: o does not wait for the program, and a
// terminal editor would take over the screen.
type knownIDE struct {
	name, template string
}

// knownIDEs is the list the IDE picker offers, in this order, each only when its
// program is on PATH. Only programs whose line syntax is documented are here: zed
// is not, as no path:line form is documented for it. Under WSL jaira appends
// nothing to these: the VS Code family adds its own remote option.
var knownIDEs = []knownIDE{
	{"code", "code -g {file}:{line}"},
	{"code-insiders", "code-insiders -g {file}:{line}"},
	{"cursor", "cursor -g {file}:{line}"},
	{"windsurf", "windsurf -g {file}:{line}"},
	{"subl", "subl {file}:{line}"},
	{"idea", "idea --line {line} {file}"},
	{"goland", "goland --line {line} {file}"},
	{"pycharm", "pycharm --line {line} {file}"},
	{"webstorm", "webstorm --line {line} {file}"},
}

// lookPath finds a program on PATH. A package variable so tests can say which
// programs the machine has.
var lookPath = exec.LookPath

// installedIDEs is the part of knownIDEs whose program lookPath finds, in table
// order.
func installedIDEs() []knownIDE {
	var found []knownIDE
	for _, k := range knownIDEs {
		if _, err := lookPath(k.name); err == nil {
			found = append(found, k)
		}
	}
	return found
}
