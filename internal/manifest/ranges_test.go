package manifest

import (
	"slices"
	"testing"
)

func TestSemanticRanges(t *testing.T) {
	for _, test := range []struct {
		text    string
		version string
		want    Answer
	}{
		{"*", "anything", Yes},
		{"", "1.0", Yes},
		{">=0.90.0", "0.116.13+1.21.1", Yes},
		{">=1.21 <1.21.2", "1.21.1", Yes},
		{">=1.21 <1.21.2", "1.21.2", No},
		{"1.21", "1.21.0", Yes},
		{"1.21", "1.21.1", No},
		{"~1.21", "1.21.11", Yes},
		{"~1.21", "1.22", No},
		{"~1.21-", "1.21-beta.1", Yes},
		{"^1.2.3", "1.9", Yes},
		{"^1.2.3", "2.0-beta.1", No},
		{"1.21.x", "1.21-rc.1", Yes},
		{"1.21.x", "1.21.4", Yes},
		{"1.21.*", "1.22", No},
		{"1.x", "2", No},
		{">1.0", "1.0.0.1", Yes},
		{"<2.0-", "2.0-alpha", No},
		{"<2.0", "2.0-alpha", Yes},
		{">=1.0-beta.2", "1.0-beta.11", Yes},
		{">=1.0-beta.2", "1.0-alpha.9", No},
		{">=1.0", "mc1.21-0.6", Unknown},
		{"=mc1.21-0.6", "mc1.21-0.6", Yes},
		{"^mc1", "1.0", Unknown},
	} {
		if got := semanticRange([]string{test.text}, exactly).Accepts(test.version); got != test.want {
			t.Errorf("%q accepts %q: %s, want %s", test.text, test.version, got, test.want)
		}
	}
}

func TestAnyTextOfAListIsEnough(t *testing.T) {
	accepts := semanticRange([]string{"1.20.1", ">=1.21"}, exactly)
	for version, want := range map[string]Answer{"1.20.1": Yes, "1.20.4": No, "1.21.8": Yes} {
		if got := accepts.Accepts(version); got != want {
			t.Errorf("%s: %s, want %s", version, got, want)
		}
	}
}

func TestMavenRanges(t *testing.T) {
	for _, test := range []struct {
		text    string
		version string
		want    Answer
	}{
		{"", "1", Yes},
		{"*", "1", Yes},
		{"1.5", "1.0", Yes},
		{"[1.5]", "1.5.0", Yes},
		{"[1.5]", "1.6", No},
		{"[47,)", "47.2.0", Yes},
		{"[47,)", "46.9", No},
		{"[1.20.1,1.21)", "1.20.4", Yes},
		{"[1.20.1,1.21)", "1.21", No},
		{"(,1.0],[1.2,)", "1.1", No},
		{"(,1.0],[1.2,)", "1.3", Yes},
		{"[1.0,)", "1.0-beta", No},
		{"[1.0-beta,)", "1.0-rc1", Yes},
		{"[1.0-rc.1,)", "1.0", Yes},
		{"[21.1.90-beta,)", "21.1.100", Yes},
		{"(1.0,)", "1.0-sp", Yes},
		{"[0.5.1,)", "0.5.1.f", Yes},
		{"[0.5.1,0.5.2)", "0.5.1.j", Yes},
		{"(,0.5.1]", "0.5.1.f", No},
		{"[0.5.1.b,)", "0.5.1.a", No},
		{"[1.2,)", "1.2b", Yes},
		{"[1.2,)", "1.2b1", No},
		{"[1.2.3,)", "1.2.3a", Yes},
		{"[1.0,)", "1.0.RELEASE", Yes},
		{"[1.0,2.0", "1.5", Unknown},
		{"1.0]", "1.5", Yes},
	} {
		if got := mavenRange(test.text).Accepts(test.version); got != test.want {
			t.Errorf("%q accepts %q: %s, want %s", test.text, test.version, got, test.want)
		}
	}
}

func TestRangeInWords(t *testing.T) {
	limits, isSimple := semanticRange([]string{">=2.0- <3.0-"}, exactly).Limits()
	if !isSimple || !slices.Equal(limits, []Limit{{">=", "2.0"}, {"<", "3.0"}}) {
		t.Errorf("limits are %+v, %v", limits, isSimple)
	}
	if _, isSimple := semanticRange([]string{"1.0", "2.0"}, exactly).Limits(); isSimple {
		t.Error("it has alternatives")
	}
}

func TestRangeIsBehindANewerVersion(t *testing.T) {
	for _, test := range []struct {
		accepts string
		version string
		want    bool
	}{
		{">=0.6 <0.7", "0.8", true},
		{">=0.6 <0.7", "0.5", false},
		{">=0.6 <0.7", "0.7", true},
		{">=0.6", "0.5", false},
		{"1.0", "1.1", true},
		{"1.0", "0.9", false},
		{"*", "3.0", false},
	} {
		if got := semanticRange([]string{test.accepts}, exactly).IsBehind(test.version); got != test.want {
			t.Errorf("%s is behind %s: %v, want %v", test.accepts, test.version, got, test.want)
		}
	}
	if semanticRange([]string{"0.5", "0.9"}, exactly).IsBehind("0.8") {
		t.Error("one of the alternatives is newer")
	}
}

func TestLimitsLeaveOutTheUselessOnes(t *testing.T) {
	for accepts, want := range map[string][]Limit{
		"~1.21 <1.21.2":    {{">=", "1.21"}, {"<", "1.21.2"}},
		">=1 >1":           {{">", "1"}},
		"<2 <2":            {{"<", "2"}},
		">=1.2 >=1.10 <=3": {{">=", "1.10"}, {"<=", "3"}},
		"=1.5":             {{"=", "1.5"}},
	} {
		if got, isSimple := semanticRange([]string{accepts}, exactly).Limits(); !isSimple || !slices.Equal(got, want) {
			t.Errorf("limits of %q are %v, want %v", accepts, got, want)
		}
	}
}
