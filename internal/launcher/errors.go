package launcher

type NotFoundError struct {
	Text string
}

func (e NotFoundError) Error() string { return "launcher not found: " + e.Text }

// NotProgramError is about a file or a folder that opens nothing.
type NotProgramError struct{ Path string }

func (e NotProgramError) Error() string { return "not a program: " + e.Path }

// NotExecutableError is about a program that the system does not let anybody start yet.
type NotExecutableError struct{ Path string }

func (e NotExecutableError) Error() string { return "not executable: " + e.Path }

type NotOpenedError struct {
	Name  string
	Cause error
}

func (e NotOpenedError) Error() string { return e.Name + " did not open: " + e.Cause.Error() }

func (e NotOpenedError) Unwrap() error { return e.Cause }

// HiddenInstancesError is about a launcher whose sandbox does not show the instances to it.
type HiddenInstancesError struct {
	Name string
	// Command is what lets the launcher see them.
	Command string
	Cause   error
}

func (e HiddenInstancesError) Error() string { return e.Name + " cannot see the instances" }

func (e HiddenInstancesError) Unwrap() error { return e.Cause }

// RightsKeptError means that a program did not open, because it would have the rights of an
// administrator, as Elo has on Windows.
type RightsKeptError struct{ Cause error }

func (e RightsKeptError) Error() string { return "cannot drop the rights: " + e.Cause.Error() }

func (e RightsKeptError) Unwrap() error { return e.Cause }

// JavaMissingError is about launchers that are only a .jar file.
type JavaMissingError struct{}

func (JavaMissingError) Error() string { return "java not found" }
