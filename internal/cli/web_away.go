package cli

import (
	"errors"
	"slices"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/web"
)

// withAway are roots and each project beside them the person is away in: 'jaira away'
// needs no board, and the question whether they are back is about those too.
func withAway(roots []string) []string {
	in, _ := away.In(settings.Home()) // unreadable is said where the state itself is read
	for _, p := range in {
		if !slices.Contains(roots, p) {
			roots = append(slices.Clip(roots), p)
		}
	}
	return roots
}

// awayIn is where the person is for each project at roots.
func awayIn(roots []string) (web.AwayProjects, error) {
	roots = withAway(roots)
	out := web.AwayProjects{Projects: make([]web.AwayProject, len(roots))}
	names := web.ProjectNames(roots)
	for i, root := range roots {
		s, err := away.Of(settings.Home(), root)
		if err != nil {
			return out, err
		}
		out.Projects[i] = web.AwayProject{Key: web.ProjectKey(root), Name: names[i], Stand: s}
	}
	return out, nil
}

// setAwayIn carries out a change the page sent. The absence it ends is told by the
// next session the person writes in, not here.
func setAwayIn(roots []string, c web.AwayChange, isByPerson bool) error {
	if c.Back != nil {
		return away.Answer(settings.Home(), *c.Back)
	}
	roots = withAway(roots)
	if c.All {
		return away.Set(settings.Home(), "", c.State, c.Until, isByPerson)
	}
	i := slices.IndexFunc(roots, func(root string) bool { return web.ProjectKey(root) == c.Key })
	if i < 0 {
		return errors.New("jaira does not know that project on this computer (any more); reload the page")
	}
	if c.Mandate != nil {
		return away.SetMandate(settings.Home(), roots[i], *c.Mandate)
	}
	return away.Set(settings.Home(), roots[i], c.State, c.Until, isByPerson)
}
