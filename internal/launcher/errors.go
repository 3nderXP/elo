package launcher

type NotFoundError struct {
	Text string
}

func (e NotFoundError) Error() string { return "launcher not found: " + e.Text }

type NotOpenedError struct {
	Name  string
	Cause error
}

func (e NotOpenedError) Error() string { return e.Name + " did not open: " + e.Cause.Error() }

func (e NotOpenedError) Unwrap() error { return e.Cause }

// JavaMissingError is about launchers that are only a .jar file.
type JavaMissingError struct{}

func (JavaMissingError) Error() string { return "java not found" }
