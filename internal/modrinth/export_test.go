package modrinth

import "time"

// WithPatience returns a client that waits less, for tests.
func (c Client) WithPatience(patience time.Duration) Client {
	c.web.Patience = patience
	return c
}
