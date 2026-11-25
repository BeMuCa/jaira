package ticket

import "testing"

// assignedByStore is a store with one ticket, created by "berkc" and assigned
// to nobody, so each test starts from the same state and only the writer
// changes.
func assignedByStore(t *testing.T) *Store {
	t.Helper()
	s := &Store{Root: t.TempDir(), Actor: "berkc"}
	if _, err := s.Create(map[string]string{FieldID: "AAAAAA", FieldTitle: "t", FieldStatus: "todo", FieldCreator: "berkc"}, nil, "body\n"); err != nil {
		t.Fatal(err)
	}
	return s
}

// A change of assignee to a non-empty name records who made it, beside the
// assignee itself, so the receiver can read "alex -> berkc".
func TestMutateStampsAssignedByWhenAssigneeIsSet(t *testing.T) {
	s := assignedByStore(t)
	if _, err := s.Mutate("AAAAAA", func(t *Ticket) error {
		return t.Doc().SetScalar(FieldAssignee, "alex")
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	if got.Assignee != "alex" || got.AssignedBy != "berkc" {
		t.Errorf("assignee %q assigned-by %q, want alex / berkc", got.Assignee, got.AssignedBy)
	}
}

// Writing other fields does not re-stamp who assigned the ticket: the stamp
// follows the assignee, not the latest writer.
func TestMutateKeepsAssignedByWhenOnlyOtherFieldsChange(t *testing.T) {
	s := assignedByStore(t)
	if _, err := s.Mutate("AAAAAA", func(t *Ticket) error {
		return t.Doc().SetScalar(FieldAssignee, "alex")
	}); err != nil {
		t.Fatal(err)
	}
	s.Actor = "carol"
	if _, err := s.Mutate("AAAAAA", func(t *Ticket) error {
		return t.Doc().SetScalar(FieldGoal, "something else")
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	if got.AssignedBy != "berkc" {
		t.Errorf("assigned-by %q after an unrelated write by carol, want berkc", got.AssignedBy)
	}
}

// Clearing the assignee is not an assignment, so it does not stamp anyone.
func TestMutateDoesNotStampAssignedByWhenAssigneeIsCleared(t *testing.T) {
	s := assignedByStore(t)
	if _, err := s.Mutate("AAAAAA", func(t *Ticket) error {
		return t.Doc().SetScalar(FieldAssignee, "alex")
	}); err != nil {
		t.Fatal(err)
	}
	s.Actor = "carol"
	if _, err := s.Mutate("AAAAAA", func(t *Ticket) error {
		return t.Doc().SetScalar(FieldAssignee, "")
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	if got.AssignedBy != "berkc" {
		t.Errorf("assigned-by %q after clearing the assignee, want the earlier berkc", got.AssignedBy)
	}
}

// Create with someone other than the creator as assignee records the creator
// as the one who assigned it; a ticket the creator keeps does not.
func TestCreateStampsAssignedByOnlyWhenAssigneeIsSomeoneElse(t *testing.T) {
	s := assignedByStore(t)
	other, err := s.Create(map[string]string{FieldID: "BBBBBB", FieldTitle: "t", FieldStatus: "todo", FieldCreator: "berkc", FieldAssignee: "alex"}, nil, "body\n")
	if err != nil {
		t.Fatal(err)
	}
	if other.AssignedBy != "berkc" {
		t.Errorf("assigned-by %q on a ticket created for alex, want berkc", other.AssignedBy)
	}
	mine, err := s.Create(map[string]string{FieldID: "CCCCCC", FieldTitle: "t", FieldStatus: "todo", FieldCreator: "berkc", FieldAssignee: "berkc"}, nil, "body\n")
	if err != nil {
		t.Fatal(err)
	}
	if mine.AssignedBy != "" {
		t.Errorf("assigned-by %q on a ticket the creator keeps, want empty", mine.AssignedBy)
	}
}

// The handover fields are read back as written, so pull and show can use them.
func TestHandoverFieldsDecode(t *testing.T) {
	d, err := ParseDoc([]byte("---\nid: 01M7WWZWSDHK37DGGHJFDF0YD6\ntitle: t\nstatus: todo\nassignee: alex\nassigned-by: berkc\nhandover-branch: feat/x\nhandover-commit: abc1234\n---\n"))
	if err != nil {
		t.Fatal(err)
	}
	tk, err := Decode(d, "x.md")
	if err != nil {
		t.Fatal(err)
	}
	if tk.AssignedBy != "berkc" || tk.HandoverBranch != "feat/x" || tk.HandoverCommit != "abc1234" {
		t.Errorf("got assigned-by %q branch %q commit %q", tk.AssignedBy, tk.HandoverBranch, tk.HandoverCommit)
	}
}
