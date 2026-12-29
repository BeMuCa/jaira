//go:build !linux

package queue

import "os/exec"

// firstToDie and the limit of a run are Linux's.
func firstToDie() (back func()) { return func() {} }

type scope struct{}

func limiting(int) []string { return nil }

func limit(*exec.Cmd, []string, int) *scope { return nil }

func (s *scope) spent(int) float64 { return 0 }

func (s *scope) ended() OutOfMemory { return "" }
