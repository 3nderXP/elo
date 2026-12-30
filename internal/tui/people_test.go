package tui

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// crowded has the longest name that GitHub accepts, with and without a role.
func crowded(count int) []contributor {
	longest := strings.Repeat("long-", 7) + "name"
	people := []contributor{{"first", creator}, {longest, first}, {"other-" + longest[6:], helper}}
	for i := len(people); i < count; i++ {
		people = append(people, contributor{"helper-" + strconv.Itoa(i), helper})
	}
	return people
}

// Both come from scripts/gen-contributors.py. Nobody may be in only one of them.
func TestProgramHasThePeopleOfTheSite(t *testing.T) {
	page, err := os.ReadFile("../../site/index.html")
	if err != nil {
		t.Fatal(err)
	}
	var wall []contributor
	for _, found := range regexp.MustCompile(`data-person><a class="portrait([^"]*)" href="https://github.com/([^"]+)"`).FindAllSubmatch(page, -1) {
		one := contributor{name: string(found[2])}
		for class, role := range map[string]role{"synthwave": creator, "place-1": first, "place-2": second, "place-3": third} {
			if strings.Contains(string(found[1]), class) {
				one.role = role
			}
		}
		wall = append(wall, one)
	}
	byName := func(a, b contributor) int { return strings.Compare(a.name, b.name) }
	if program := slices.SortedFunc(slices.Values(contributors), byName); len(wall) == 0 || !slices.Equal(program, slices.SortedFunc(slices.Values(wall), byName)) {
		t.Errorf("the program has %v, and the site has %v: run scripts/gen-contributors.py", program, wall)
	}
}

func TestAboutHasEveryoneWhileTheyFit(t *testing.T) {
	u := newUserWith(t)
	u.app.settings.contributors = crowded(9)
	u.openGroup(aboutGroup)
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 200, Height: 60}} {
		u.send(size)
		u.requireSees("first", "created Elo", "helper-3", "helper-8")
	}
}

func TestAboutOfACrowdStartsWithWhoHelpedTheMost(t *testing.T) {
	u := newUserWithIcons(t)
	u.app.settings.contributors = crowded(40)
	u.send(tea.WindowSizeMsg{Width: 180, Height: 50})
	u.openGroup(aboutGroup)
	u.requireSees("first", "created Elo", "helper-3", "…")
	if faces := u.app.settings.everyone().faces; len(faces) != 2 {
		t.Errorf("%d photos would be downloaded", len(faces))
	}
}

func TestNamesAreNeverDivided(t *testing.T) {
	got := inLines([]string{"one-name", "another-name", "a", "much-longer-than-the-line"}, 14)
	if want := []string{"one-name,", "another-name,", "a,", "much-longer-t…"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
