//go:build unix

package platform

// FollowPerson does nothing: whoever runs Elo with other rights here chose to.
func FollowPerson() error { return nil }
