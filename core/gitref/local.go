package gitref

import (
	"errors"
	"fmt"
	"strings"
)

// LocalRoot is where the states of a ticket live that the remote has not taken
// yet. Every working tree of a clone shares its refs, so a change made in one
// shows in all of them at once, network or not.
//
// It lies outside Root on purpose. Every jaira so far fetches with
// '--prune +refs/jaira/*:refs/jaira/*', which puts each ref under Root back to
// what the remote has and deletes what the remote does not know, without a
// word. A ref out here none of them touches.
const LocalRoot = "refs/jaira-local/"

const (
	// localPrefix holds a ticket's newest state here: a chain with one commit
	// per write, on top of the state of the remote it was made on.
	localPrefix = LocalRoot + "tickets/"
	// basePrefix holds that state of the remote. A ticket that was never on
	// the remote has none, which is what tells it from one deleted there.
	basePrefix = LocalRoot + "ticket-bases/"
	// refusedPrefix holds the chains that lost to somebody else's write, or that
	// went because the remote has their last text, though not every write before
	// it. A file or a queued write in any working tree can be told to be of them.
	refusedPrefix = LocalRoot + "refused/"
)

// Local is what this clone knows of one ticket's refs, each "" when it is not
// there.
type Local struct {
	// Tip is the newest state here that the remote may not have.
	Tip string
	// Base is the state of the remote Tip's chain was made on.
	Base string
	// Confirmed is the ticket's own ref: what the remote was last seen to have.
	Confirmed string
	// Refused has every chain in its history that is gone from here with writes the
	// remote never had (RefuseLocal).
	Refused string
}

// Newest is the commit a reader takes the ticket from.
func (l Local) Newest() string {
	if l.Tip != "" {
		return l.Tip
	}
	return l.Confirmed
}

// Gone reports that the remote had the ticket and has it no more, while a state
// it never took is still here.
func (l Local) Gone() bool { return l.Tip != "" && l.Base != "" && l.Confirmed == "" }

func (l *Local) set(ref, sha string) (id string) {
	for _, f := range []struct {
		prefix string
		dst    *string
	}{{localPrefix, &l.Tip}, {basePrefix, &l.Base}, {Prefix, &l.Confirmed}, {refusedPrefix, &l.Refused}} {
		if id, ok := strings.CutPrefix(ref, f.prefix); ok {
			*f.dst = sha
			return id
		}
	}
	return ""
}

// Local reads one ticket's refs, in one git invocation.
func (r *Repo) Local(id string) (Local, error) {
	var l Local
	refs, err := r.refs(localPrefix+id, basePrefix+id, Prefix+id, refusedPrefix+id)
	for _, ref := range refs {
		l.set(ref[1], ref[0])
	}
	return l, err
}

// Locals reads the refs of every ticket that has one under LocalRoot.
func (r *Repo) Locals() (map[string]Local, error) {
	refs, err := r.refs(LocalRoot)
	if err != nil || len(refs) == 0 {
		return nil, err // the usual case: nothing waits here
	}
	out, err := r.States()
	for id, l := range out {
		if l.Tip == "" && l.Refused == "" {
			delete(out, id)
		}
	}
	return out, err
}

// States reads the refs of every ticket this clone knows, in one git
// invocation.
func (r *Repo) States() (map[string]Local, error) {
	all, err := r.refs(LocalRoot, Prefix)
	if err != nil {
		return nil, err
	}
	out := map[string]Local{}
	for _, ref := range all {
		var l Local
		id := l.set(ref[1], ref[0])
		l = out[id]
		l.set(ref[1], ref[0])
		out[id] = l
	}
	return out, nil
}

// refs lists the refs under the patterns as {commit, name}.
func (r *Repo) refs(patterns ...string) ([][2]string, error) {
	out, err := r.value(append([]string{"for-each-ref", "--format=%(objectname) %(refname)"}, patterns...)...)
	if err != nil {
		return nil, err
	}
	var refs [][2]string
	for line := range strings.Lines(out) {
		if sha, ref, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			refs = append(refs, [2]string{sha, ref})
		}
	}
	return refs, nil
}

// ReadNewest returns the ticket file in its newest state here, and that state's
// commit. ErrNoRef means there is no ref, or the newest state is a deletion.
func (r *Repo) ReadNewest(id string) ([]byte, string, error) {
	l, err := r.Local(id)
	if err != nil {
		return nil, "", err
	}
	sha := l.Newest()
	if sha == "" || r.IsDeletion(sha) {
		return nil, "", ErrNoRef
	}
	content, err := r.ReadAt(id, sha)
	return content, sha, err
}

// HadNewest is Had over the newest state here and everything it was made on.
func (r *Repo) HadNewest(id string, content []byte) bool {
	l, err := r.Local(id)
	return err == nil && r.HadAt(l.Newest(), content)
}

// HadAt is Had over one commit and everything it was made on.
func (r *Repo) HadAt(sha string, content []byte) bool { return sha != "" && r.had(sha, content) }

// IsDeletion reports whether a state is the ticket's deletion: a commit with
// nothing in it. It asks for the size of the tree and not for a list of names:
// an empty list is also what git answers for a folder the commit does not have.
// A state that cannot be read is no deletion.
func (r *Repo) IsDeletion(sha string) bool {
	out, _, err := r.run("", "cat-file", "-s", sha+"^{tree}")
	return err == nil && strings.TrimSpace(out) == "0"
}

// ErrMoved means a ref under LocalRoot is no longer where the caller read it.
var ErrMoved = errors.New("gitref: another process wrote the ticket here in between")

// NewState makes the commit of a new state on top of the one was names, on no ref
// yet; nil content is the ticket's deletion. beside are further states content was
// made from (Beside), part of the ref's history once the commit is.
func (r *Repo) NewState(id string, content []byte, was Local, beside ...string) (string, error) {
	return r.localCommit(id, content, append([]string{was.Newest()}, beside...)...)
}

// Beside puts a state no ref has into git, for NewState to take along.
func (r *Repo) Beside(id string, content []byte) (string, error) { return r.localCommit(id, content) }

// MergeLocal is NewState and PutLocal for content that brings the state here and the one
// the remote has together. Both are its parents, the remote's first: that is the
// line the ref's history is read along.
func (r *Repo) MergeLocal(id string, content []byte, was Local) (string, error) {
	commit, err := r.localCommit(id, content, was.Confirmed, was.Tip)
	if err != nil {
		return "", err
	}
	return commit, r.PutLocal(id, commit, was, was.Confirmed)
}

func (r *Repo) localCommit(id string, content []byte, parents ...string) (string, error) {
	var tree string
	var err error
	if content == nil {
		tree, err = r.Tree(nil)
	} else {
		var blob string
		if blob, err = r.hashObject(content); err == nil {
			tree, err = r.mktree(id+".md", blob)
		}
	}
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree, "-m", "jaira: " + id}
	for _, p := range parents {
		if p != "" {
			args = append(args, "-p", p)
		}
	}
	return r.value(args...)
}

// PutLocal makes a commit of NewState the newest state here, for every working tree
// of this clone to see. base is the state of the remote the chain stands on from now
// on. ErrMoved when somebody else here wrote since was was read; nothing is written
// then.
func (r *Repo) PutLocal(id, commit string, was Local, base string) error {
	cmds := []string{"create " + localPrefix + id + " " + commit}
	if was.Tip != "" {
		cmds[0] = "update " + localPrefix + id + " " + commit + " " + was.Tip
	}
	switch {
	case base == was.Base:
	case base == "":
		cmds = append(cmds, "delete "+basePrefix+id)
	default:
		cmds = append(cmds, "update "+basePrefix+id+" "+base)
	}
	return r.updateRefs(id, was, cmds)
}

// DropLocal takes the state here away, because the remote has it or because
// nobody wants it. ErrMoved when it is no longer the one was names.
func (r *Repo) DropLocal(id string, was Local) error {
	if was.Tip == "" {
		return nil
	}
	return r.updateRefs(id, was, dropCmds(id, was))
}

// RefuseLocal is DropLocal for a chain with writes the remote never had. It stays
// readable beside those before it, so a file or a queued write of it is known as
// one that lost.
func (r *Repo) RefuseLocal(id string, was Local) error {
	refused := was.Tip
	if was.Refused != "" && !r.Contains(was.Tip, was.Refused) {
		var err error
		if refused, err = r.value("commit-tree", was.Tip+"^{tree}", "-m", "jaira: "+id, "-p", was.Tip, "-p", was.Refused); err != nil {
			return err
		}
	}
	return r.updateRefs(id, was, append(dropCmds(id, was), "update "+refusedPrefix+id+" "+refused))
}

func dropCmds(id string, was Local) []string {
	cmds := []string{"delete " + localPrefix + id + " " + was.Tip}
	if was.Base != "" {
		cmds = append(cmds, "delete "+basePrefix+id)
	}
	return cmds
}

// updateRefs runs ref changes as one: all of them or none.
func (r *Repo) updateRefs(id string, was Local, cmds []string) error {
	_, errb, err := r.run(strings.Join(cmds, "\n")+"\n", "-c", "core.filesRefLockTimeout=1000", "update-ref", "--stdin")
	if err == nil || errors.Is(err, ErrNoGit) {
		return err
	}
	if now, lerr := r.Local(id); lerr == nil && now.Tip != was.Tip {
		return ErrMoved
	}
	return fmt.Errorf("gitref: update-ref: %s", strings.TrimSpace(errb))
}

// SendLocal pushes the state here, leased on the state of the remote it was
// made on: l.Confirmed, which the caller has found to be part of l.Tip's chain.
// On success the ticket's own ref says what the remote took, and the state here
// goes, unless somebody wrote on top of it during the push.
func (r *Repo) SendLocal(id string, l Local) error {
	if r.IsDeletion(l.Tip) {
		if err := r.Delete(id, l.Confirmed); err != nil {
			return err
		}
	} else if _, err := r.publish(RefName(id), l.Tip, l.Confirmed); err != nil {
		return err
	}
	err := r.DropLocal(id, l)
	if errors.Is(err, ErrMoved) {
		// What came on top was made on the state just sent.
		_, err = r.value("update-ref", basePrefix+id, l.Tip)
	}
	return err
}

// Contains reports whether the state tip was made on the state sha, or is it.
func (r *Repo) Contains(tip, sha string) bool {
	if tip == "" || sha == "" {
		return false
	}
	_, _, err := r.run("", "merge-base", "--is-ancestor", sha, tip)
	return err == nil
}

// Took reports whether the history of sha has every write up to the state commit that
// changed a byte. It is Contains, but for a write that changed nothing, as filing a
// ticket: tidyLocal takes that one away unsent. An earlier write that is missing
// counts, for it was not sent either, and so does a state that cannot be read.
func (r *Repo) Took(id, sha, commit string) bool {
	if sha == "" || commit == "" {
		return false
	}
	out, _, err := r.run("", "rev-list", commit, "^"+sha)
	if err != nil {
		return false
	}
	for _, c := range strings.Fields(out) {
		if now := r.blobAt(id, c); now == "" || now != r.blobAt(id, c+"^") {
			return false
		}
	}
	return true
}

// SharedState is the last state both the chain here and the remote's ref come
// from, "" when there is none. A state here whose bytes are the remote's counts:
// an older jaira sends what waits as a commit of its own.
func (r *Repo) SharedState(id string, l Local) string {
	rng := l.Tip
	if l.Base != "" {
		rng = l.Base + ".." + l.Tip
	}
	if theirs := r.blobAt(id, l.Confirmed); theirs != "" {
		out, _, err := r.run("", "rev-list", rng)
		if err == nil {
			for _, c := range strings.Fields(out) {
				if r.blobAt(id, c) == theirs {
					return c
				}
			}
		}
	}
	out, _, err := r.run("", "merge-base", l.Tip, l.Confirmed)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Holding is the newest state in the history of sha with exactly this content,
// "" when there is none.
func (r *Repo) Holding(id, sha string, content []byte) string {
	want, err := r.hashObject(content)
	if err != nil {
		return ""
	}
	out, _, _ := r.run("", "rev-list", "--topo-order", sha)
	for _, c := range strings.Fields(out) {
		if r.blobAt(id, c) == want {
			return c
		}
	}
	return ""
}

// WritesBeside lists the writes in the history of sha that the state ours was not
// made on, newest first. A merge is nobody's write: it says who wrote last on
// either side.
func (r *Repo) WritesBeside(sha, ours string) []string {
	args := []string{"rev-list", "--topo-order", "--no-merges", sha}
	if ours != "" {
		args = append(args, "^"+ours)
	}
	out, _, _ := r.run("", args...)
	return strings.Fields(out)
}

func (r *Repo) blobAt(id, sha string) string {
	if sha == "" {
		return ""
	}
	return r.Rev(sha + ":" + id + ".md")
}

// tidyLocal takes away the states here that the remote has, or that nothing is
// left to be said about. It runs before a fetch as well as after it: a fetch
// that prunes the ticket's ref takes the proof along that the remote had it. It
// reports whether there was anything to look at.
func (r *Repo) tidyLocal() bool {
	locals, err := r.Locals()
	if err != nil {
		return false // the next fetch looks again
	}
	for id, l := range locals {
		switch {
		case l.Tip == "":
			if l.Confirmed == "" {
				_, _, _ = r.run("", "update-ref", "-d", refusedPrefix+id, l.Refused)
			}
		case l.Confirmed == "":
			if l.Base != "" && r.IsDeletion(l.Tip) {
				_ = r.DropLocal(id, l)
			}
		default:
			if r.Took(id, l.Confirmed, l.Tip) {
				_ = r.DropLocal(id, l)
			} else if ours := r.blobAt(id, l.Tip); ours != "" && ours == r.blobAt(id, l.Confirmed) {
				// A write before the last may wait in another tree, and must not go
				// out by itself over the newer text.
				_ = r.RefuseLocal(id, l)
			}
		}
	}
	return len(locals) > 0
}
