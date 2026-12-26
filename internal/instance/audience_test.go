package instance

import "testing"

func TestAudience(t *testing.T) {
	friends, reserved := Audience{}, Audience{LeavesOutSettings: true}
	tests := []struct {
		audience Audience
		root     string
		want     bool
	}{
		{friends, "mods", true},
		{friends, "config", true},
		{friends, "options.txt", true},
		{friends, "optionsshaders.txt", true},
		{friends, "OPTIONS.TXT", true},
		{friends, "servers.dat", false},
		{friends, "xaero", false},
		{friends, "saves", false},
		{reserved, "options.txt", false},
		{reserved, "mods", true},
		{Audience{IncludesPersonal: true}, "servers.dat", true},
		{Audience{IncludesPersonal: true}, "saves", false},
		{Everything, "saves", true},
		{Everything, "options.txt", true},
	}
	for _, test := range tests {
		if got := test.audience.Includes(test.root, nil); got != test.want {
			t.Errorf("%+v includes %s: %v", test.audience, test.root, got)
		}
	}
}

func TestTheLastServerIsTakenOut(t *testing.T) {
	const settings = "key_a:1\r\nlastServer:play.example.org\r\nfov:0.5"
	if got := string(Audience{}.Redact([]byte(settings))); got != "key_a:1\r\nlastServer:\r\nfov:0.5" {
		t.Errorf("got %q", got)
	}
	if got := string(Everything.Redact([]byte(settings))); got != settings {
		t.Errorf("got %q", got)
	}
}
