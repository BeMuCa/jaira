package phone

const (
	SignedFor = signedFor
	CodeTries = codeTries
)

// Write puts a file into the store past every check, as another program could.
func (s *Store) Write(v any, name ...string) error { return s.write(v, name...) }
