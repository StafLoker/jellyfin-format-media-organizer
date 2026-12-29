package batch

// Change is one planned file operation and what came of it. A nil Err after Apply means it was
// done, or would be in a dry run.
type Change struct {
	From string
	// Empty when no destination could be planned.
	To  string
	Err error
}
