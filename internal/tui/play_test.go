package tui

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/3nderXP/elo/internal/launcher"
)

// computer has the launchers that a test installs.
type computer struct {
	installed []launcher.Launcher
	folders   []launcher.Folder
	opened    []string
	// started has the games that Elo asked for.
	started []string
	failure error
	// isHidden is true while the sandbox of a launcher does not show the instances to it.
	isHidden bool
}

func (c *computer) Installed() []launcher.Launcher { return slices.Clone(c.installed) }

func (c *computer) Folders() []launcher.Folder { return slices.Clone(c.folders) }

func (c *computer) Find(text string) (launcher.Launcher, error) {
	index := slices.IndexFunc(c.installed, func(found launcher.Launcher) bool { return found.Path == text })
	if index < 0 {
		return launcher.Launcher{}, launcher.NotFoundError{Text: text}
	}
	return c.installed[index], nil
}

func (c *computer) Open(chosen launcher.Launcher) error {
	c.opened = append(c.opened, chosen.Name)
	return c.failure
}

func (c *computer) Shows(launcher.Launcher, launcher.Game, string) bool { return true }

func (c *computer) Start(_ launcher.Launcher, game launcher.Game) error {
	c.started = append(c.started, game.Name)
	return c.failure
}

func (c *computer) MissingPermission(chosen launcher.Launcher, folder string) launcher.Permission {
	if chosen.Flatpak == "" || !c.isHidden {
		return launcher.Permission{}
	}
	return launcher.Permission{Launcher: chosen, Folder: folder, Command: "flatpak override"}
}

func (c *computer) Grant(launcher.Permission) error {
	c.isHidden = false
	return nil
}

var (
	legacy   = launcher.Launcher{Name: "Legacy Launcher", Path: "/bin/legacy"}
	official = launcher.Launcher{Name: "Minecraft Launcher", Path: "/bin/official"}
	prism    = launcher.Launcher{Name: "Prism Launcher", Path: "/menu/prism.desktop", Product: "Prism Launcher", HasProfiles: true, IsInMenu: true}
)

// tells looks for a sentence in the open dialog, or in the last notice.
func (u *user) tells(sentence string) bool {
	told := ""
	if u.app.toast != nil {
		told = u.app.toast.Heading + u.app.toast.Message
	}
	if u.app.overlay != nil {
		told = ansi.Strip(u.app.drawOverlay().Block.Text)
	}
	return strings.Contains(withoutBreaks(told), withoutBreaks(sentence))
}

func (u *user) mustShow(sentences ...string) {
	u.Helper()
	for _, sentence := range sentences {
		if !u.tells(sentence) {
			u.Fatalf("%q is not on the screen:\n%s", sentence, u.screen())
		}
	}
}

// addProfile returns the folder of the game of a new profile of Prism Launcher.
func (u *user) addProfile(name string) string {
	u.Helper()
	folder := filepath.Join(realFolder(u.T), "PrismLauncher", name)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		u.Fatal(err)
	}
	u.computer.folders = append(u.computer.folders, launcher.Folder{Path: folder, Product: prism.Product, Profile: name})
	return folder
}

func TestPlayActivatesAndOpensTheLauncher(t *testing.T) {
	u := newUserWith(t, "first", "second")
	u.computer.installed = []launcher.Launcher{legacy}
	u.press("2", "p")
	u.mustShow("Activate 'first'?", "Play opens Legacy Launcher", "1.21.1 with Fabric")
	if len(u.computer.opened) > 0 {
		t.Fatal("the launcher opened before the answer")
	}
	u.press("enter")
	if u.active() != "first" || len(u.computer.opened) != 1 {
		t.Errorf("active: %q, opened: %v", u.active(), u.computer.opened)
	}
	if u.left {
		t.Error("Elo closed, and nobody chose it")
	}
	if u.app.overlay != nil || u.app.toast != nil {
		t.Errorf("something waits for the user behind the launcher:\n%s", u.screen())
	}
}

func TestPlayClosesEloWhenTheUserChoseIt(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed, u.computer.failure = []launcher.Launcher{legacy}, errors.New("exit status 1")
	u.openGroup(systemGroup)
	u.change(optionRow, 0, "Close")
	u.press("2", "p", "enter")
	u.mustShow("Legacy Launcher did not open")
	if u.left {
		t.Fatal("Elo closed, and nobody read the problem")
	}
	u.computer.failure = nil
	u.press("esc", "p", "enter")
	if !u.left || len(u.computer.opened) != 2 || u.active() != "first" {
		t.Errorf("left: %t, opened: %v, active: %q", u.left, u.computer.opened, u.active())
	}
}

func TestPlayExplainsTheSameWhenTheInstanceIsActive(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy}
	u.press("2", "p", "enter", "p")
	u.mustShow("Play opens Legacy Launcher", "1.21.1 with Fabric")
	if u.tells("Activate 'first'?") || len(u.computer.opened) != 1 {
		t.Errorf("opened: %v, with this on the screen:\n%s", u.computer.opened, u.screen())
	}
	u.press("esc")
	if len(u.computer.opened) != 1 {
		t.Error("the launcher opened after a refusal")
	}
	u.press("p", "enter")
	if len(u.computer.opened) != 2 {
		t.Errorf("opened: %v", u.computer.opened)
	}
}

func TestPlayAsksBeforeLettingALauncherSeeTheInstances(t *testing.T) {
	sandboxed := legacy
	sandboxed.Flatpak = "ch.tlaun.TL"
	u := newUserWith(t, "first")
	u.computer.installed, u.computer.isHidden = []launcher.Launcher{sandboxed}, true
	u.press("2", "p")
	u.mustShow("Legacy Launcher came from Flatpak", "flatpak override", "Allow it?")
	u.press("esc")
	if !u.computer.isHidden || u.active() != "" {
		t.Fatal("a refusal changed something")
	}
	u.press("p", "enter")
	u.mustShow("Activate 'first'?", "Play opens Legacy Launcher")
	u.press("enter")
	if u.computer.isHidden || len(u.computer.opened) != 1 {
		t.Errorf("hidden: %v, opened: %v", u.computer.isHidden, u.computer.opened)
	}
	u.press("p")
	u.mustShow("Play opens Legacy Launcher")
}

func TestPlayAsksForTheLauncherOnlyOnce(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy, official}
	u.press("2", "p")
	u.mustShow("Which launcher do you use?", "Legacy Launcher", "Minecraft Launcher", "Another program")
	u.press("down", "enter")
	u.mustShow("Play opens Minecraft Launcher")
	u.press("enter", "p", "enter")
	if !slices.Equal(u.computer.opened, []string{official.Name, official.Name}) {
		t.Errorf("opened: %v", u.computer.opened)
	}
}

func TestPlayWithoutAKnownLauncherAsksForAProgram(t *testing.T) {
	u := newUserWith(t, "first")
	u.press("2", "p")
	u.mustShow("Elo found no Minecraft launcher")
	u.write("/bin/mine")
	accept := func() {
		u.press("enter")
		for range 3 {
			if u.tells("Launcher not found") || u.tells("Activate 'first'?") {
				return
			}
			u.press("enter")
		}
	}
	accept()
	u.mustShow("Launcher not found: /bin/mine")
	if u.active() != "" {
		t.Error("a mistake in the launcher activated the instance")
	}
	u.computer.installed = []launcher.Launcher{{Name: "mine", Path: "/bin/mine"}}
	accept()
	u.mustShow("Play opens mine")
}

func TestALauncherThatFailsLeavesTheInstanceActive(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed, u.computer.failure = []launcher.Launcher{legacy}, errors.New("exit status 1")
	u.press("2", "p", "enter")
	u.mustShow("Legacy Launcher did not open: exit status 1", "The instance is active")
	if u.active() != "first" {
		t.Errorf("active: %q", u.active())
	}
}

func TestTheSettingsChangeTheLauncher(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy, official}
	u.openGroup(minecraftGroup)
	u.use(launcherButton)
	u.mustShow("Which launcher do you use?")
	u.press("down", "enter")
	u.mustShow("Play now opens Minecraft Launcher")
	if usual, isKnown := u.core.Launchers.Usual(); !isKnown || usual != official {
		t.Errorf("got %v, %v", usual, isKnown)
	}
}

func TestALauncherWithProfilesAsksForTheFolder(t *testing.T) {
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{prism, legacy}
	folder := u.addProfile("mine")
	u.do(u.app.run.changeLauncher)
	u.press("down", "enter")
	u.mustShow("Prism Launcher keeps the game in folders of its own", "▸ Prism Launcher · mine", "Usual folder of Minecraft")
	u.press("enter")
	u.mustShow("Play now opens Prism Launcher")
	if status, err := u.core.Links.Status(); err != nil || status.Minecraft != folder {
		t.Errorf("got %q, %v, want %q", status.Minecraft, err, folder)
	}
	u.do(u.app.run.play("first"))
	u.mustShow("Start the profile mine. It has to use", "Minecraft 1.21.1 with Fabric")
}

func TestPlayTellsWhoStartsTheGame(t *testing.T) {
	const byUser, later = "Play opens Legacy Launcher, and you start", "Next time, if this launcher"
	direct := legacy
	direct.StartsGame = true
	u := newUserWith(t, "first")
	u.computer.installed = []launcher.Launcher{legacy}
	u.press("2", "p")
	u.mustShow(byUser)
	if u.tells(later) {
		t.Errorf("it promises what this launcher cannot do:\n%s", u.screen())
	}
	u.computer.installed = []launcher.Launcher{direct}
	u.press("esc", "p")
	u.mustShow(byUser, later)
	version := filepath.Join(u.minecraft, "versions", "Fabric 1.21.1", "Fabric 1.21.1.json")
	content := []byte(`{"id":"Fabric 1.21.1","jar":"1.21.1","libraries":[{"name":"net.fabricmc:fabric-loader:0.20.1"}]}`)
	if err := errors.Join(os.MkdirAll(filepath.Dir(version), 0o755), os.WriteFile(version, content, 0o600)); err != nil {
		t.Fatal(err)
	}
	u.press("esc", "p")
	u.mustShow("Play opens Legacy Launcher, which starts", "by itself. You do not have to", "such as your account")
	if len(u.computer.started) > 0 {
		t.Fatal("the game started before the answer")
	}
	u.press("enter")
	if u.active() != "first" || len(u.computer.opened) > 0 || !slices.Equal(u.computer.started, []string{"Fabric 1.21.1"}) {
		t.Errorf("active: %q, opened: %v, started: %v", u.active(), u.computer.opened, u.computer.started)
	}
}
