package addon

import (
	"cmp"
	"slices"
)

// Channel tells how finished a release is.
type Channel string

const (
	Stable Channel = "release"
	Beta   Channel = "beta"
	Alpha  Channel = "alpha"
)

// Channels goes from the most to the least finished.
func Channels() []Channel { return []Channel{Stable, Beta, Alpha} }

// ParseChannel accepts an empty text, which is the preferred channel.
func ParseChannel(text string) (Channel, error) {
	channel := Channel(text)
	if channel != "" && !slices.Contains(Channels(), channel) {
		return "", InvalidChannelError{Text: text}
	}
	return channel, nil
}

func (c Channel) rank() int { return slices.Index(Channels(), cmp.Or(c, Stable)) }

// Included returns the channel and the ones that are more finished.
func (c Channel) Included() []Channel { return Channels()[:c.rank()+1] }

// with keeps an addon that is already less finished on its own channel.
func (c Channel) with(installed Channel) Channel {
	if installed.rank() > c.rank() {
		return installed
	}
	return cmp.Or(c, Stable)
}

func (c Channel) accepts(release Release) bool { return release.Channel.rank() <= c.rank() }

// firstOf returns the newest release in the channel. Some projects have only betas, so any
// is better than none.
func (c Channel) firstOf(releases []Release) Release {
	if at := slices.IndexFunc(releases, c.accepts); at >= 0 {
		return releases[at]
	}
	return releases[0]
}
