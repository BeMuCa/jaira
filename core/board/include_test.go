package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func blockOf(body string) string {
	return jairaMarkerStart + "\n" + body + "\n" + jairaMarkerEnd + "\n"
}

// TestTheBlockStandsOnlyInTheIncludedFile: either file may include the other,
// however the line is spelt, and a doubled block is cleaned up.
func TestTheBlockStandsOnlyInTheIncludedFile(t *testing.T) {
	for _, tc := range []struct{ name, includer, included, line string }{
		{"claude includes agents", "CLAUDE.md", "AGENTS.md", "@AGENTS.md"},
		{"relative spelling", "CLAUDE.md", "AGENTS.md", "@./AGENTS.md"},
		{"after a comment", "CLAUDE.md", "AGENTS.md", "<!-- rules -->\n@AGENTS.md"},
		{"agents includes claude", "AGENTS.md", "CLAUDE.md", "@CLAUDE.md"},
	} {
		for _, start := range []string{"both", "none", "includer only"} {
			for _, nl := range []string{"\n", "\r\n"} {
				root := t.TempDir()
				own := tc.line + "\n\nOwn rules.\n"
				in, out := own, "# Rules\n"
				if start != "none" {
					in += "\n" + blockOf("old") + "\nAfter.\n"
				}
				if start == "both" {
					out += "\n" + blockOf("old")
				}
				writeFile(t, root, tc.includer, strings.ReplaceAll(in, "\n", nl))
				writeFile(t, root, tc.included, out)
				if _, err := AnnounceInAgentFiles(root, nil); err != nil {
					t.Fatal(err)
				}
				got, _ := readFile(t, root, tc.includer)
				want := in
				if start != "none" {
					want = own + "\nAfter.\n"
				}
				if want = strings.ReplaceAll(want, "\n", nl); got != want {
					t.Errorf("%s, %s: %s =\n%q\nwant\n%q", tc.name, start, tc.includer, got, want)
				}
				if !hasBlock(t, root, tc.included) {
					t.Errorf("%s, %s: %s has no block", tc.name, start, tc.included)
				}
				if again, err := AnnounceInAgentFiles(root, nil); err != nil || len(again) != 0 {
					t.Errorf("%s, %s: a second run wrote %v, %v", tc.name, start, again, err)
				}
			}
		}
	}
}

// TestNoIncludeLeavesBothFiles: a mention is not an include.
func TestNoIncludeLeavesBothFiles(t *testing.T) {
	for _, text := range []string{
		"See AGENTS.md.\n", "Write `@AGENTS.md` here.\n", "```\n@AGENTS.md\n```\n",
		"<!-- @AGENTS.md -->\n", "mail@AGENTS.md\n", "@AGENTS.md.bak\n", "[x](AGENTS.md)\n",
		"Text.\n\n    @AGENTS.md\n", "````\n```\n@AGENTS.md\n````\n", "~~~\n@AGENTS.md\n", "`` a ` @AGENTS.md ``\n",
		"- ex:\n    ~~~\n    @AGENTS.md\n    ~~~\n", "## Title\n    @AGENTS.md\n", "```\ncode\n```\n    @AGENTS.md\n",
		"<!--\n```\n-->\n```\n@AGENTS.md\n```\n", "<!--\n@AGENTS.md\n-->\n", "Type <!-- to open.\n@AGENTS.md\n",
	} {
		root := t.TempDir()
		writeFile(t, root, "CLAUDE.md", text+"\n"+blockOf("old"))
		writeFile(t, root, "AGENTS.md", blockOf("old"))
		if _, err := AnnounceInAgentFiles(root, nil); err != nil {
			t.Fatal(err)
		}
		if !hasBlock(t, root, "CLAUDE.md") || !hasBlock(t, root, "AGENTS.md") {
			t.Errorf("%q counted as an include", text)
		}
	}
}

// TestTheSecondBlocksLocalAreaStays: what a person wrote behind jaira:local in
// the block that goes stays as text, unless the other block says the same.
func TestTheSecondBlocksLocalAreaStays(t *testing.T) {
	for _, tc := range []struct{ name, kept, want string }{
		{"different", "other", "@AGENTS.md\n\nBefore.\n\nmine\n\nAfter.\n"},
		{"the same", "mine", "@AGENTS.md\n\nBefore.\n\nAfter.\n"},
		{"only a part of it", "Never: mine (old)", "@AGENTS.md\n\nBefore.\n\nmine\n\nAfter.\n"},
	} {
		root := t.TempDir()
		writeFile(t, root, "CLAUDE.md", "@AGENTS.md\n\nBefore.\n\n"+blockOf("old\n\n"+jairaMarkerLocal+"\n\nmine")+"\nAfter.\n")
		writeFile(t, root, "AGENTS.md", "Top.\n\n"+blockOf("old\n"+jairaMarkerLocal+"\n"+tc.kept)+"End.\n")
		if _, err := AnnounceInAgentFiles(root, nil); err != nil {
			t.Fatal(err)
		}
		if got, _ := readFile(t, root, "CLAUDE.md"); got != tc.want {
			t.Errorf("%s: CLAUDE.md =\n%q\nwant\n%q", tc.name, got, tc.want)
		}
		got, _ := readFile(t, root, "AGENTS.md")
		for _, keep := range []string{"Top.\n\n", jairaMarkerLocal + "\n" + tc.kept, "End.\n"} {
			if !strings.Contains(got, keep) {
				t.Errorf("%s: AGENTS.md lost %q:\n%s", tc.name, keep, got)
			}
		}
	}
}

// TestNoClaudeFileIsMadeBesideAgents: a project that keeps every rule in
// AGENTS.md gets no CLAUDE.md, which would hide AGENTS.md from Claude Code.
func TestNoClaudeFileIsMadeBesideAgents(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", blockOf("old"))
	if _, err := AnnounceInAgentFiles(root, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RenewInAgentFiles(root, []LaneFact{{ID: "todo"}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := readFile(t, root, "CLAUDE.md"); ok {
		t.Error("CLAUDE.md was made beside an AGENTS.md carrying the block")
	}
}

// TestRenewAndDryRunFollowTheInclude: the unasked refresh cleans up too, and a
// preview names the same files without writing.
func TestRenewAndDryRunFollowTheInclude(t *testing.T) {
	root := t.TempDir()
	in := "@AGENTS.md\n\n" + blockOf("old")
	writeFile(t, root, "CLAUDE.md", in)
	writeFile(t, root, "AGENTS.md", blockOf("old"))
	dry, err := PreviewAgentFiles(root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := readFile(t, root, "CLAUDE.md"); got != in {
		t.Error("the preview wrote")
	}
	written, _, err := RenewInAgentFiles(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(dry, ";") != strings.Join(written, ";") {
		t.Errorf("preview %v, run %v", dry, written)
	}
	if hasBlock(t, root, "CLAUDE.md") {
		t.Error("CLAUDE.md still carries the block")
	}
}

// TestChoiceUnderAnInclude: no choice can double the block under an include
// somebody wrote.
func TestChoiceUnderAnInclude(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "CLAUDE.md", "@AGENTS.md\n")
	writeFile(t, root, "AGENTS.md", "# Rules\n")
	if _, err := ChooseAgentFiles(root, AgentFileClaude, nil); err == nil {
		t.Error("want a refusal for claude")
	}
	for _, choice := range []string{AgentFileBoth, AgentFileAgents} {
		if _, err := ChooseAgentFiles(root, choice, nil); err != nil {
			t.Fatal(err)
		}
		if hasBlock(t, root, "CLAUDE.md") || !hasBlock(t, root, "AGENTS.md") {
			t.Errorf("%s: the block is not in AGENTS.md alone", choice)
		}
	}
}

// TestALinkedAgentFileKeepsItsBlock: one file under two names has one block,
// and no choice takes it out.
func TestALinkedAgentFileKeepsItsBlock(t *testing.T) {
	for _, choice := range []string{"", AgentFileAgents, AgentFileClaude} {
		root := t.TempDir()
		writeFile(t, root, "AGENTS.md", "# Rules\n")
		if err := os.Symlink("AGENTS.md", filepath.Join(root, "CLAUDE.md")); err != nil {
			t.Skip(err)
		}
		var err error
		if choice == "" {
			_, err = AnnounceInAgentFiles(root, nil)
		} else {
			_, err = ChooseAgentFiles(root, choice, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		got, _ := readFile(t, root, "AGENTS.md")
		if strings.Count(got, jairaMarkerStart) != 1 || strings.Contains(got, "@AGENTS.md") {
			t.Errorf("choice %q: AGENTS.md =\n%s", choice, got)
		}
	}
}

// TestTheBlockIsShort: it goes to every agent with every request. The count is
// the whole block on a board with every kind of lane, however it arrives.
func TestTheBlockIsShort(t *testing.T) {
	var lanes []LaneFact
	for _, id := range []string{"ideas", "backlog", "brainstorm", "todo", "pre-process", "in-progress",
		"critique", "optimize", "testing", "human", "review", "signoff", "done", "blocked"} {
		f := LaneFact{ID: id, Agentic: true, Description: strings.Repeat("word ", 40)}
		switch id {
		case "human":
			f.Agentic, f.Question = false, true
		case "signoff":
			f.Agentic, f.HumanExit = false, true
		case "review":
			f.Fresh = true
		}
		lanes = append(lanes, f)
	}
	for _, mode := range []string{PRPerson, PRAgent, PRNone} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, root, filepath.Join(".jaira", PRFileName), mode+"\n")
		block := blockOf(noteFor(root, lanes))
		if n := len(strings.Fields(block)); n > 600 {
			t.Errorf("%s: the block has %d words", mode, n)
		}
		for _, want := range []string{"`jaira guide`", "`fix(A3K9QP): ...`", "`.jaira/tickets/`", "pull request", "`signoff`", "`review`", "`human`"} {
			if !strings.Contains(block, want) {
				t.Errorf("%s: the block does not say %s", mode, want)
			}
		}
		if mode == PRPerson {
			t.Logf("block: %d words; guide: %d words", len(strings.Fields(block)), len(strings.Fields(Guide(root, lanes))))
		}
	}
}

// TestAnIncludeThatCouldBeReadOtherwiseIsMissed: two blocks stay, rather
// than one being taken out on a guess.
func TestAnIncludeThatCouldBeReadOtherwiseIsMissed(t *testing.T) {
	for _, text := range []string{
		"Read @AGENTS.md.\n", "Text\n@AGENTS.md\n", "```\n    ```\n\n@AGENTS.md\n```\n",
		"> ```\n> @AGENTS.md\n> ```\n", "- ```sh\n  ```\n\n```\n\n@AGENTS.md\n```\n",
		"Type `` <!-- `` here.\n```\n-->\n\n@AGENTS.md\n```\n", "> quoted\n@AGENTS.md\n", "`\n@AGENTS.md\n`\n", "x `a -->\n@AGENTS.md\n`\n",
	} {
		if includes(text, "AGENTS.md") {
			t.Errorf("%q counted as an include", text)
		}
	}
	for _, text := range []string{
		"@AGENTS.md", "# T\n\n@AGENTS.md\n\n```\ncode\n```\n", claudeImport,
		blockOf("x\n" + jairaMarkerLocal + "\n@AGENTS.md"),
	} {
		if !includes(text, "AGENTS.md") {
			t.Errorf("%q: the include was not seen", text)
		}
	}
}

// TestAnImportOfAFileAboutToBeWritten: the run that creates the included file
// does not give the including one a block too.
func TestAnImportOfAFileAboutToBeWritten(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "CLAUDE.md", "@AGENTS.md\n")
	if _, err := AnnounceInAgentFiles(root, nil); err != nil {
		t.Fatal(err)
	}
	if hasBlock(t, root, "CLAUDE.md") || !hasBlock(t, root, "AGENTS.md") {
		t.Error("the block is not in AGENTS.md alone")
	}
}

// TestJairasOwnImportInCRLF: a CRLF checkout of jaira's import is still
// jaira's, so a later choice works and takes it out.
func TestJairasOwnImportInCRLF(t *testing.T) {
	for _, choice := range []string{AgentFileClaude, AgentFileBoth} {
		root := t.TempDir()
		writeFile(t, root, "CLAUDE.md", "# Project\r\n\r\nOwn.\r\n")
		for _, c := range []string{AgentFileBoth, AgentFileAgents} {
			if _, err := ChooseAgentFiles(root, c, nil); err != nil {
				t.Fatal(err)
			}
		}
		s, _ := readFile(t, root, "CLAUDE.md")
		writeFile(t, root, "CLAUDE.md", strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
		if _, err := ChooseAgentFiles(root, choice, nil); err != nil {
			t.Fatalf("%s: %v", choice, err)
		}
		if got, _ := readFile(t, root, "CLAUDE.md"); !hasBlock(t, root, "CLAUDE.md") || strings.Contains(got, "@AGENTS.md\r\n") {
			t.Errorf("%s: CLAUDE.md =\n%q", choice, got)
		}
	}
}
