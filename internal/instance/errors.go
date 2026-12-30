package instance

type InvalidVersionError struct{}

func (InvalidVersionError) Error() string { return "invalid Minecraft version" }

type InvalidNameError struct {
	Text string
}

func (e InvalidNameError) Error() string { return "invalid instance name: " + e.Text }

// ReservedNameError refuses a new instance with a name that Windows keeps for devices.
type ReservedNameError struct {
	Name Name
}

func (e ReservedNameError) Error() string { return "reserved by Windows: " + string(e.Name) }

type AlreadyExistsError struct {
	Name Name
}

func (e AlreadyExistsError) Error() string { return "instance already exists: " + string(e.Name) }

type NotFoundError struct {
	Name Name
}

func (e NotFoundError) Error() string { return "instance not found: " + string(e.Name) }

type ActiveError struct {
	Name Name
}

func (e ActiveError) Error() string { return "instance is active: " + string(e.Name) }
