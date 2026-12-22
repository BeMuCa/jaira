package gitref

import "testing"

func TestRejectionIsTheReasonAndNotTheRemotesAddress(t *testing.T) {
	const status = " ! [remote rejected] x -> x (pre-receive hook declined)\nerror: failed to push some refs to 'u'\n"
	for name, c := range map[string]struct{ in, want string }{
		"a silent hook":        {"To u\n" + status, "[remote rejected] x -> x (pre-receive hook declined)"},
		"a server that speaks": {"remote: \nremote: ======\nremote: GH006: Protected ref        \nTo u\n" + status, "[remote rejected] x -> x (pre-receive hook declined): GH006: Protected ref"},
		"a server that greets first": {"remote: Checking policies...        \nremote: error: read-only for ada        \nTo u\n" + status,
			"[remote rejected] x -> x (pre-receive hook declined): Checking policies...; error: read-only for ada"},
		"a stale lease": {"To u\n ! [rejected] x -> x (stale info)\n", "[rejected] x -> x (stale info)"},
		"neither":       {"\nrejected for no reason\n", "rejected for no reason"},
	} {
		if got := rejection(c.in); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
