package gift

// InvalidCodeError means that a text cannot be a code, whatever gifts exist.
type InvalidCodeError struct{}

func (InvalidCodeError) Error() string { return "invalid code" }

// UnknownCodeError means that no gift opens with a code.
type UnknownCodeError struct{}

func (UnknownCodeError) Error() string { return "unknown code" }

// DamagedError means that a gift is not the one that was wrapped, or cannot be used.
type DamagedError struct{ Cause error }

func (e DamagedError) Error() string { return "damaged gift: " + e.Cause.Error() }
func (e DamagedError) Unwrap() error { return e.Cause }

// NewerError means that only a newer version of Elo knows what a gift is.
type NewerError struct{}

func (NewerError) Error() string { return "the gift needs a newer version" }

// ShelfError means that the gifts could not be reached.
type ShelfError struct{ Cause error }

func (e ShelfError) Error() string { return "cannot reach the gifts: " + e.Cause.Error() }
func (e ShelfError) Unwrap() error { return e.Cause }
