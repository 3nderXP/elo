package cli

import (
	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
)

func toneOfLink(state link.State) tone {
	switch state {
	case link.Linked:
		return good
	case link.Unmanaged, link.Shared:
		return faint
	case link.BrokenLink, link.DivergentLink, link.MissingLink, link.InstanceMismatch:
		return bad
	}
	return doubtful
}

func toneOfOwnership(owner instance.Ownership) tone {
	switch owner {
	case instance.Own:
		return good
	case instance.Common:
		return news
	}
	return doubtful
}

func toneOfInstalled(installed addon.Installed) tone {
	switch {
	case installed.State == addon.Missing:
		return bad
	case installed.File.IsOff():
		return faint
	case installed.State == addon.Modified:
		return doubtful
	case installed.State == addon.External || installed.IsPinned:
		return naming
	}
	return good
}

func toneOfAction(action addon.Action) tone {
	switch action {
	case addon.Download, addon.Replace, addon.TurnOn:
		return good
	case addon.Collide:
		return bad
	case addon.TurnOff:
		return doubtful
	}
	return faint
}

func toneOfUpgrade(update addon.Upgrade) tone {
	switch {
	case update.Verdict == addon.Breaks:
		return bad
	case update.IsUnverified:
		return doubtful
	case update.Verdict == addon.NeedsOthers:
		return news
	}
	return good
}

func toneOfFate(fate addon.Fate) tone {
	switch fate {
	case addon.Update, addon.Restore, addon.Added, addon.Returning:
		return good
	case addon.Unavailable, addon.Blocked, addon.Occupied:
		return bad
	case addon.Changed, addon.Unmanaged, addon.Foreign:
		return doubtful
	}
	return faint
}
