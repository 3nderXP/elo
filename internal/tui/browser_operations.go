package tui

import tea "charm.land/bubbletea/v2"

// Browser opens an address outside of the terminal.
type Browser interface{ Open(address string) error }

// openAddress still tells the address where there is no browser, such as in another computer.
func (o operations) openAddress(address string) tea.Cmd {
	return func() tea.Msg {
		text := o.text.Pages.About
		if err := o.core.Browser.Open("https://" + address); err != nil {
			return told{heading: text.Address, advice: "https://" + address}
		}
		return finished{notice: text.Opens(address)}
	}
}
