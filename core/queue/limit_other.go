//go:build !linux

package queue

import "os/exec"

// firstToDie and the limit of a run are Linux's.
func firstToDie() (back func()) { return func() {} }

type scope struct{}

func limiting(int) ([]string, string) { return nil, "" }

func limit(*exec.Cmd, []string, int) *scope { return nil }

func (s *scope) spent() float64 { return 0 }

func (s *scope) launched() {}

func (s *scope) failed() bool { return false }

func (s *scope) ended() OutOfMemory { return "" }
