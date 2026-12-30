package i18n

type Messages struct {
	Commands     CommandMessages
	Help         HelpMessages
	Flags        FlagMessages
	Prefixes     PrefixMessages
	Confirmation ConfirmationMessages
	Program      ProgramMessages
	Shortcut     ShortcutMessages
	Setup        SetupMessages
	Instances    InstanceMessages
	Addons       AddonMessages
	Modpacks     ModpackMessages
	Switch       SwitchMessages
	Migration    MigrationMessages
	Updates      UpdateMessages
	Problems     ProblemMessages
	History      HistoryMessages
	Status       StatusMessages
	Files        FileMessages
	Gifts        GiftMessages
	Replicas     ReplicaMessages
	Exports      ExportMessages
	Interface    InterfaceMessages
	Workshop     WorkshopMessages
	Tips         TipMessages
	Settings     SettingsMessages
	Guide        GuideMessages
	Browser      BrowserMessages
	Launchers    LauncherMessages
	Folders      FolderMessages
	Sorting      SortingMessages
	Errors       ErrorMessages
	Pages        PageMessages
}

type CommandMessages struct {
	Root              CommandHelp
	Help              CommandHelp
	Version           CommandHelp
	Init              CommandHelp
	Instances         CommandHelp
	CreateInstance    CommandHelp
	ListInstances     CommandHelp
	RemoveInstance    CommandHelp
	InstanceIcon      CommandHelp
	CaptureMinecraft  CommandHelp
	DuplicateInstance CommandHelp
	ExportInstance    CommandHelp
	ActivateInstance  CommandHelp
	PlayInstance      CommandHelp
	ResetInstances    CommandHelp
	Status            CommandHelp
	Files             CommandHelp
	SeparateFile      CommandHelp
	ShareFile         CommandHelp
	Addons            CommandHelp
	SearchAddons      CommandHelp
	InstallAddon      CommandHelp
	ListAddons        CommandHelp
	AdoptAddon        CommandHelp
	RemoveAddon       CommandHelp
	UpdateAddons      CommandHelp
	PinAddon          CommandHelp
	UnpinAddon        CommandHelp
	DisableAddon      CommandHelp
	EnableAddon       CommandHelp
	CheckAddons       CommandHelp
	UndoChange        CommandHelp
	ListChanges       CommandHelp
	Channel           CommandHelp
	UpdateModpack     CommandHelp
	Provider          CommandHelp
	ShowProvider      CommandHelp
	ListProviders     CommandHelp
	SetProvider       CommandHelp
	ImportInstance    CommandHelp
	ChangeVersion     CommandHelp
	Update            CommandHelp
	Uninstall         CommandHelp
	Setup             CommandHelp
	Launch            CommandHelp
	Shortcut          CommandHelp
	ListTerminals     CommandHelp
	SetTerminal       CommandHelp
	TestTerminal      CommandHelp
	RemoveShortcut    CommandHelp
	Look              CommandHelp
	Unlock            CommandHelp
}

// CommandHelp has the line shown in lists of commands and the full explanation.
type CommandHelp struct {
	Summary string
	Details string
}

type HelpMessages struct {
	Usage       string
	Commands    string
	Examples    string
	Flags       string
	GlobalFlags string
	MoreAbout   string
	SeeCommands func(command string) string
}

// FlagMessages mark the name of the expected value with backquotes.
type FlagMessages struct {
	Help               string
	Version            string
	Yes                string
	MinecraftPath      string
	WithoutMinecraft   string
	MinecraftVersion   string
	Loader             string
	Mode               string
	ResetFirst         string
	AddonType          string
	Instance           string
	Provider           string
	Limit              string
	Platform           string
	DryRun             string
	File               string
	KeepDependencies   string
	AllAddons          string
	IncludeModpack     string
	Channel            string
	Changelog          string
	AcceptProblems     string
	OtherPackVersion   string
	ReplaceChanged     string
	RemoveIcon         string
	Force              string
	Migrate            string
	RemoveIncompatible string
	ReleaseVersion     string
	Purge              string
	InstallFolder      string
	CommandFolder      string
	Repository         string
	InstalledVersion   string
	Terminal           string
	ConfigureShortcut  string
	NoShortcut         string
	Launcher           string
	DefaultSettings    string
	IncludeUnknown     string
	PackVersion        string
	LoaderVersion      string
	Share              string
	IncludeWorlds      string
	IncludePersonal    string
	WithoutSettings    string
}

type PrefixMessages struct {
	Info    string
	Warning string
	Error   string
}

type ConfirmationMessages struct {
	Hint     string
	Accepted []string
	NeedsYes func(question string) string
}

// ShortcutMessages are about the terminal that the shortcut opens.
type ShortcutMessages struct {
	Title     string
	Opens     func(terminal string) string
	OpensOnly func(terminal string) string
	None      string
	NoneFound string
	Removed   string
	// Lost says that the terminal of the shortcut is no longer installed.
	Lost func(terminal string) string
	// HowToChoose and WhereToChoose follow Lost: one for commands, and one for the interface.
	HowToChoose   string
	WhereToChoose string
	HowToTest     string

	Another     string
	Test        string
	Field       string
	HowToWrite  string
	Testing     string
	TestingIn   func(terminal string) string
	InTheWindow string
	Question    func(terminal string) string
	// QuestionOfElo is for a terminal that can only open Elo itself.
	QuestionOfElo func(terminal string) string
	Works         string
	TryAnother    string
	// ByHand explains what is left when no way of opening Elo worked.
	ByHand   func(terminal string) string
	Unproven string
}

// ProgramMessages are about Elo itself: how it is installed, updated, and removed.
type ProgramMessages struct {
	ChooseTerminal  string
	ChoiceHint      string
	OtherTerminal   string
	TerminalCommand string
	WithoutShortcut string
	Installed       func(version, command string) string
	ShortcutCreated func(path string) string
	ShortcutFailed  func(cause string) string
	NotInSearchPath func(folder string) string
	// NewTerminalNeeded is for the terminals that were open before the installation.
	NewTerminalNeeded string

	UpToDate        func(version string) string
	ConfirmUpdate   func(current, version string) string
	UpdateCancelled string
	Downloading     func(version string) string

	Update           string
	LookForUpdate    string
	RestartsAfter    string
	WhereToUpdate    string
	Uninstall        string
	DeleteEverything string
	UpdateTo         func(version string) string
	Available        func(version string) string
	HowToUpdate      func(version string) string

	NoDataFound        func(home string) string
	ConfirmUninstall   func(home string) string
	ConfirmPurge       func(home string) string
	UninstallCancelled string
	Uninstalled        func(home string) string
	Purged             string
	LeftBehind         func(folder string) string
}

type SetupMessages struct {
	Initialized func(minecraftPath string) string
	// WithoutMinecraft tells what works and how to go on.
	WithoutMinecraft string
}

type InstanceMessages struct {
	NameColumn       string
	VersionColumn    string
	LoaderColumn     string
	StatusColumn     string
	Active           string
	None             string
	Created          func(name string) string
	Removed          func(name string) string
	IconChosen       func(name string) string
	IconRemoved      func(name string) string
	ConfirmRemoval   func(name string) string
	RemovalCancelled string

	Activated           func(name string) string
	ConfirmActivation   func(name string) string
	ConfirmSwitch       func(previous, name string) string
	ConfirmReplacement  func(name string, paths []string) string
	ActivationCancelled string
	IgnoredPaths        func(paths []string) string

	Reset          string
	NothingToReset string
	ConfirmReset   string
	ResetCancelled string
}

type AddonMessages struct {
	IDColumn        string
	SlugColumn      string
	TypeColumn      string
	NameColumn      string
	DownloadsColumn string
	SourceColumn    string
	VersionColumn   string
	StateColumn     string
	FileColumn      string
	KindColumn      string
	ActionColumn    string
	NoneFound       string
	NoneInstalled   string

	Managed  string
	Modified string
	Missing  string
	External string

	Requested  string
	Dependency string
	Download   string
	Keep       string
	Reuse      string
	Collide    string
	Replace    string
	Pinned     string

	Plan             func(addon, instance string) string
	ConfirmInstall   func(addon, instance string) string
	InstallCancelled string
	LacksLoader      func(instance string) string
	Downloading      ProgressText
	Reused           func(file string) string
	Installed        func(name, file string) string

	ConfirmAdoption   func(file string) string
	AdoptionCancelled string
	Adopted           func(file string) string
	Recognized        func(count int) string
	NoneRecognized    string
	ConfirmRecognized func(count int) string
	NotRecognized     func(names []string) string
	RepeatedFiles     func(files []string) string
	RecognizedDone    func(count int) string

	Dependents        func(name string) string
	ConfirmDependents string
	ConfirmRemoval    func(name string) string
	RemovalCancelled  string
	Removed           func(name string) string
	ConfirmRemovalOf  func(names []string) string
	OnlyCopies        func(names []string) string
	RemovedAll        func(names []string) string
	RemovedTogether   func(names []string) string
	AlsoLeave         func(names []string) string
	StillUsed         func(name string, users []string) string
	KeptOrphan        func(reason string) string
	NoOrphans         string
	Orphans           string
	OrphansRemoved    func(count int) string
	// MayNeed warns about mods whose requirements are not known.
	MayNeed func(names []string) string
	CanUndo string

	Preferred         func(provider string) string
	Providers         string
	ModpacksOnly      func(provider string) string
	ConfirmProvider   func(provider string) string
	ProviderCancelled string
}

// ProgressText describes one of several downloads.
type ProgressText func(name string, number, total, percent int) string

type ModpackMessages struct {
	Plan           string
	PackLabel      string
	InstanceLabel  string
	MinecraftLabel string
	LoaderLabel    string
	DownloadsLabel string
	OptionalLabel  string

	Fetching func(name string) string
	Confirm  func(instance string) string
	Progress ProgressText
	NotEmpty func(instance string) string
	// Kept has the names of what the instance and the modpack both have.
	Kept               func(names string) string
	Extras             func(paths []string) string
	Ignored            func(paths []string) string
	ServerFilesIgnored string
	ActivateAgain      func(instance string) string
	Installed          func(instance string) string
	LoaderNotInstalled func(loader, minecraft string) string
	// LoaderWithPlay is about the loaders that Elo installs.
	LoaderWithPlay func(loader string) string
}

// SwitchMessages is about turning addons off and on, without removing them.
type SwitchMessages struct {
	TurnOff string
	TurnOn  string

	Off string
	// OffFor is the state of an addon that Elo turned off, because of a version of the game.
	OffFor       func(version string) string
	OffByYou     string
	WaitsForGame func(version string) string
	ActionOff    string
	ActionOn     string

	ConfirmOff   func(names []string) string
	AlsoOff      func(names []string) string
	WorldWarning string
	TurnedOff    func(names []string) string
	AlreadyOff   func(names []string) string

	Plan        func(instance string) string
	ConfirmOn   func(names []string) string
	Unsupported func(names []string) string
	TurnedOn    func(names []string) string
	AlreadyOn   func(names []string) string
	Cancelled   string
}

type MigrationMessages struct {
	Upgrade   string
	Downgrade string
	Change    string

	Update      string
	Restore     string
	Add         string
	Keep        string
	Unavailable string
	Blocked     string
	Unmanaged   string
	Modified    string
	Collision   string
	External    string
	TurnOn      string
	Off         string

	StateColumn   string
	CurrentColumn string
	TargetColumn  string
	Analysis      string

	AlreadyThere               func(version string) string
	Warning                    func(relation, from, to string) string
	ConfirmChange              func(instance, version string) string
	ChangeCancelled            string
	OnlyVersionChanged         func(version string) string
	ConfirmMigration           func(instance, version string) string
	ConfirmMigrationAndRemoval func(instance, version string) string
	ConfirmMigrationTurningOff func(instance, version string) string
	TurnsOff                   func(names []string, version string) string
	MigrationCancelled         string
	Migrated                   func(version string) string
}

// UpdateMessages are about newer versions of addons and modpacks.
type UpdateMessages struct {
	Searching string
	Checking  ProgressText
	Available func(instance string, count int) string
	UpToDate  string

	CurrentColumn string
	NewColumn     string
	ResultColumn  string
	Safe          string
	NeedsOthers   string
	Breaks        string
	// NotChecked is for a file that does not tell what it needs.
	NotChecked string

	With         func(name string, others []string) string
	Pinned       func(names []string) string
	Modified     func(names []string) string
	Off          func(names []string) string
	TurnsOn      func(name string) string
	LeftToPack   func(names []string) string
	LeftOut      func(names []string) string
	Unverified   func(names []string) string
	Suggestions  func(names []string) string
	HowToUpdate  func(instance string) string
	NothingSafe  string
	WhatsNew     func(name, version string) string
	NoNews       string
	Plan         func(instance string) string
	Confirm      func(count int, instance string) string
	Cancelled    string
	Updated      func(name, version string) string
	SettingsKept string
	PinnedNow    func(name, version string) string
	UnpinnedNow  func(name string) string

	Channel func(name string) string
	Stable  string
	Beta    string
	Alpha   string

	PackPlan      func(modpack, from, to string) string
	PackUpToDate  func(modpack, version string) string
	PackAdded     string
	PackReplaced  string
	PackRemoved   string
	PackStaysOut  string
	PackTurnedOn  string
	PackSettings  func(count int) string
	PackUnknown   string
	PackKeepsAll  string
	PackReplaces  string
	PackGame      func(minecraft, loader string) string
	PackConfirm   func(instance, version string) string
	PackUpdated   func(modpack, version string) string
	PackHowToKeep string
}

// ProblemMessages explain what may keep the game from opening, and how to solve it.
type ProblemMessages struct {
	None      string
	Title     func(count int) string
	WouldHave string

	Damaged      func(name string) string
	WrongLoader  func(name string) string
	WrongGame    func(name, accepts string) string
	Missing      func(name, needed, accepts string) string
	IsOff        func(name, needed, accepts string) string
	WrongVersion func(name, needed, accepts, found string) string
	Incompatible func(name, other, found string) string
	Repeated     func(name, first, second string) string
	FileMissing  func(name string) string
	FileModified func(name string) string

	OrNewer   func(version string) string
	NewerThan func(version string) string
	OrOlder   func(version string) string
	OlderThan func(version string) string
	// And joins two limits.
	And string

	Update  func(name string) string
	Install func(name string) string
	Remove  func(file string) string
	Restore func(name string) string
	TurnOn  func(name string) string
	// Newest is for an update that does not exist.
	Newest func(name string) string
	// TurnOffOrRemove is the only way out, and the other two come after another one.
	TurnOffOrRemove   func(file string) string
	OrTurnOffOrRemove func(file string) string
	OrRemove          func(name string) string
	HowToLeave        func(instance string) string

	// The buttons name what they act on, because a problem may be about two addons.
	UpdateButton   func(name string) string
	InstallButton  func(name string) string
	DownloadButton func(name string) string
	TurnOnButton   func(name string) string
	TurnOffButton  func(names []string) string
	RemoveButton   func(names []string) string
	All            string
	MarkAll        string
	NoneLeft       string

	ConfirmAnyway string
	BeforeOpening func(count int, instance string) string
	HowToCheck    func(instance string) string
	InShort       ShortProblemMessages
}

// ShortProblemMessages name each kind of problem in a table.
type ShortProblemMessages struct {
	Damaged      string
	WrongLoader  string
	WrongGame    string
	Missing      string
	WrongVersion string
	Incompatible string
	Repeated     string
}

// HistoryMessages are about the changes that can be undone.
type HistoryMessages struct {
	WhenColumn   string
	ChangeColumn string
	SizeColumn   string
	None         string
	DateLayout   string

	Installed      func(names []string) string
	Updated        func(names []string) string
	Removed        func(names []string) string
	TurnedOff      func(names []string) string
	TurnedOn       func(names []string) string
	VersionChanged func(from, to string) string
	ModpackUpdated func(modpack, from, to string) string

	Confirm     func(change, when string) string
	Restored    func(files []string) string
	Aside       func(files []string) string
	Worlds      string
	Cancelled   string
	Undone      func(change string) string
	Interrupted func(instance string) string
}

type StatusMessages struct {
	Minecraft      func(path string) string
	ActiveInstance func(name string) string
	FolderColumn   string
	LinkColumn     string
	OriginalColumn string
	StateColumn    string
	Originals      OriginalMessages
	States         StateMessages
}

// FileMessages are about what each instance has for itself beside the standard folders.
type FileMessages struct {
	FileColumn  string
	OwnerColumn string
	None        string

	EachInstance string
	AllInstances string
	NotChosen    string
	Chosen       func(path, owner string) string
}

// ReplicaMessages are about instances made from .minecraft or from another instance.
type ReplicaMessages struct {
	// MyMinecraft is short, because it is beside other buttons.
	FromMinecraft string
	Copy          string
	Duplicate     string
	Copying       string

	UnknownField string
	LeaveUnknown string
	CopyUnknown  string

	Contents      string
	Files         func(count int) string
	Size          func(bytes int64) string
	Unknown       func(paths []string) string
	Shared        func(paths []string) string
	OriginalsStay string

	Confirm   func(instance, size string) string
	Progress  ProgressText
	Cancelled string
}

// ExportMessages are about files that take an instance somewhere else, and back.
type ExportMessages struct {
	Export     string
	Import     string
	Complete   string
	Friends    string
	Modpack    string
	Exporting  string
	Extracting string

	PathField          string
	PackVersionField   string
	LoaderVersionField string
	WorldsField        string
	SettingsField      string
	PersonalField      string
	LeaveOut           string
	Include            string

	Contents      string
	NothingInside string
	Linked        func(count int) string
	Copied        func(paths []string) string
	LeftOut       func(paths []string) string
	// WithSettings appears when the settings of the game go in the file.
	WithSettings    string
	CompleteWarning string
	SettingsWarning string

	Confirm        func(path, size string) string
	Done           func(path string) string
	Cancelled      string
	ConfirmImport  func(instance, size string) string
	ImportProgress ProgressText
	Progress       ProgressText
}

type OriginalMessages struct {
	BackedUp string
	Absent   string
	Removed  string
}

type StateMessages struct {
	Linked           string
	BrokenLink       string
	DivergentLink    string
	MissingLink      string
	InstanceMismatch string
	ExternalLink     string
	RealDirectory    string
	Unmanaged        string
	Rewritten        string
	Shared           string
}

// TipMessages explain what is not clear by its name alone.
type TipMessages struct {
	Play           string
	Activate       string
	Deactivate     string
	Import         string
	AddModpackFile string
	ChangeVersion  string
	CleanUp        string
	UpdateAddons   string
	UpdateModpack  string
	CheckProblems  string
	Recognize      string
	UndoLast       string
	Channels       string
	TestVersions   string
	ImageFile      string
	AddonStates    string
	Relations      string
	// Companions is about the tree of an addon that is not installed.
	Companions     string
	Recommended    string
	NewInstance    string
	AddHere        string
	StatusTable    string
	Files          string
	GameSettings   string
	FromMinecraft  string
	Unknown        string
	Duplicate      string
	Export         string
	ExportPath     string
	LoaderVersion  string
	Worlds         string
	Personal       string
	SharedSettings string
	Name           string
	Version        string
	Loader         string
	PackFile       string
	Platform       string
	Policy         string
	MinecraftPath  string
	SecretCode     string
}

// GiftMessages are about what a secret code opens.
type GiftMessages struct {
	Code     string
	Purpose  string
	Unlock   string
	Unlocked string
	NewTheme func(name string) string
	HowToUse string
}

// SettingsMessages are the texts of the window with the choices of the user.
type SettingsMessages struct {
	Appearance string
	Files      string
	Minecraft  string
	System     string
	About      string

	Theme             string
	ThemePurpose      string
	Language          string
	LanguagePurpose   string
	SystemLanguage    string
	Animations        string
	AnimationsPurpose string
	Icons             string
	IconsPurpose      string
	TitleBar          string
	TitleBarPurpose   string
	TitleBarStays     func(terminal string) string
	AfterPlay         string
	AfterPlayPurpose  string
	StaysOpen         string
	Closes            string
	ShortcutPurpose   string
	NoShortcut        string
	TestVersions      string
	// TestVersionsPurpose is about versions of Elo, and not of addons.
	TestVersionsPurpose string
	// OpenAgainQuestion comes after a choice that this window cannot follow.
	OpenAgainQuestion string
	OpenAgain         string
	Later             string
	On                string
	Off               string
	Channel           string
	ChannelPurpose    string

	ChangeDirectory  string
	DirectoryField   string
	DirectoryChanged func(path string) string

	Separate         string
	SeparatePurpose  string
	Shared           string
	SharedPurpose    string
	NotChosen        string
	NotChosenPurpose string

	AboutText string
}

// GuideMessages are the questions of the first start. The language and the theme use the
// texts of the settings.
type GuideMessages struct {
	Title                string
	Terminal             string
	TerminalPurpose      string
	OtherTerminal        string
	OtherTerminalPurpose string
	// TerminalMissing also answers when nothing was typed.
	TerminalMissing  func(command string) string
	Launcher         string
	LauncherPurpose  string
	Program          string
	Minecraft        string
	MinecraftPurpose string
	Folder           string
	// NothingTyped answers who goes on without a path.
	NothingTyped string
	Next         string
	Back         string
	Skip         string
	Finish       string
	Saved        string
}

// WorkshopMessages are the texts of the window of an instance.
type WorkshopMessages struct {
	Selected string
	Addons   func(count int) string
	NoAddons string

	AddAddons      string
	AddModpackFile string
	ChangeVersion  string
	CleanUp        string
	UpdateAddons   string
	UpdateModpack  string
	CheckProblems  string
	Recognize      string
	UndoLast       string
	ChangeIcon     string
	AnotherImage   string
	DefaultIcon    string
	ImageField     string
	Adopt          string
	DownloadAgain  string
	Continue       string

	AddedByHand string
	FromModpack string
	ChosenByYou string
	NotNeeded   string
	NeededBy    func(names string) string
	// CameWithAnother is for an addon whose tree already shows who uses it.
	CameWithAnother string
	// Relations names the tree, and Needs and UsedBy are its branches.
	Relations string
	Needs     string
	UsedBy    func(count int) string

	ConfirmAdoption string
	ModifiedWarning string
	OnlyCopyWarning string

	Update       string
	UpdateChosen func(count int) string
	Updated      func(count int) string
	WhatsNew     string
	// WaitsForModpack explains why an addon is not chosen.
	WaitsForModpack string
	Unverified      string
	UsePackFiles    string
	Pin             string
	Unpin           string
	Undo            string
	CanUndo         string
	OnlyThis        string
	SeeProblems     string

	PathField        string
	ImportField      string
	NewVersionField  string
	PolicyField      string
	MigrateAddons    string
	MigrateAndRemove string
	KeepAddons       string
}

// BrowserMessages are the texts of the search for addons.
type BrowserMessages struct {
	Search        string
	Provider      string
	Target        string
	PlatformField string

	Mods          string
	ResourcePacks string
	Shaders       string
	Modpacks      string
	Mod           string
	ResourcePack  string
	Shader        string
	AnyVersion    string

	Searching    string
	Downloads    func(count string) string
	ChooseTarget string

	Install        string
	NewInstance    string
	AddHere        string
	ConfirmInstall func(instance string) string
	Installed      func(name, instance string) string
	// AlreadyInstalled marks what the instance has, and InPlace explains it.
	AlreadyInstalled string
	// Recommended marks a row, and RecommendedByElo says by whom where there is space.
	Recommended      string
	RecommendedByElo string
	InPlace          func(kind, name, version, instance string) string
	// Includes is above what comes inside a modpack.
	Includes        func(count int) string
	IncludesUnknown string
	Foreseeing      string
}

// LauncherMessages are about the program that starts the game.
type LauncherMessages struct {
	Which     string
	Another   string
	Later     string
	NoneFound string
	Field     string
	FieldTip  string
	// WhatToLookFor helps who has to find the file.
	WhatToLookFor BySystem
	Change        string
	Current       func(name string) string
	NotChosen     string
	Chosen        func(name string) string

	// Starts is about a launcher that starts the game by itself. The version is as in WhatToChoose.
	Starts func(name, version string) string
	// Opens is about the user who starts the game, and what to do in the launcher follows it.
	Opens func(name string) string
	// StartsLater ends the text of a launcher that could start the game, but does not have the version.
	StartsLater string
	// WhatToChoose has the version, such as "Minecraft 1.21.1 with Fabric".
	WhatToChoose func(version string) string
	// InProfile is for the launchers with one folder for each profile.
	InProfile  func(profile, version string) string
	WithLoader func(version, loader string) string
	AnyVersion string
	// InstallsLoader is about what Play does before it opens a launcher that lacks the loader.
	InstallsLoader  func(loader, minecraft string) string
	ConfirmLoader   func(loader, minecraft string) string
	LoaderInstalled func(loader, minecraft string) string
	// RunsInstaller follows the two above, for the loaders that come with a program of their own.
	RunsInstaller     func(loader string) string
	InstallingLoader  func(loader string) string
	DownloadingLoader string
	RunningInstaller  string
	SavingLoader      string
	// WhatToStart has the name in the launcher of what Elo installed.
	WhatToStart func(name string) string
	// StillActive follows the reason why a launcher did not open.
	StillActive string

	Permission string
	// CannotSee ends with the question of whether to run a command that gives the permission.
	CannotSee  func(name, command string) string
	Allow      string
	NotAllowed string
}

// BySystem has a text for each system, because files and folders look different in them.
type BySystem struct{ Linux, MacOS, Windows string }

// In uses the names of runtime.GOOS.
func (b BySystem) In(system string) string {
	switch system {
	case "darwin":
		return b.MacOS
	case "windows":
		return b.Windows
	}
	return b.Linux
}

// FolderMessages are about where the game is.
type FolderMessages struct {
	Which string
	// Usual is the folder of the official launcher.
	Usual   string
	Of      func(launcher, profile string) string
	Another string
	None    string
	// NoneFound comes before a path that the user has to type.
	NoneFound     string
	WhatToLookFor BySystem
	// OfLauncher explains why a launcher needs another folder.
	OfLauncher func(launcher string) string
	// Choose is the button of who has no folder yet.
	Choose string
	// Waiting is the situation of who has no Minecraft yet.
	Waiting        string
	WaitingPurpose string
}

// SortingMessages say what comes first in a list.
type SortingMessages struct {
	Name    BothWays
	Used    BothWays
	Created BothWays
	Version BothWays
	Mods    BothWays
	Date    BothWays
	Size    BothWays
	Kind    BothWays
	State   BothWays

	Relevance string
	Downloads string
	Followers string
	Newest    string
	Updated   string
}

type BothWays struct{ Natural, Reversed string }

// PageMessages has the words of the sections, of the hotbar, and of the help.
type PageMessages struct {
	Home     string
	Settings string
	Continue string
	Played   func(days int) string
	// PlayedToday and NeverPlayed are the ones without a number of days.
	PlayedToday string
	NeverPlayed string
	Switch      string

	Start          string
	StartPurpose   string
	PackPurpose    string
	CapturePurpose string
	CreatePurpose  string

	// The short names are for buttons in narrow terminals.
	ShortCreate  string
	ShortPack    string
	ShortCapture string
	ShortImport  string
	// ShortGiveBack is to have the original files again.
	ShortGiveBack string
	Activate      string
	Deactivate    string

	More        string
	MoreOptions string
	Repair      string
	Organize    string

	Addons       func(count int) string
	SearchHere   string
	Found        func(count int) string
	NeedsNothing string
	SeeInstance  string
	// Gallery has the pictures of the page of an addon.
	Gallery   string
	PictureOf func(position, total int) string
	// PictureComing and PictureMissing are in the place of a picture.
	PictureComing  string
	PictureMissing string

	// HotbarNames is the setting that shows or hides the names below the icons.
	HotbarNames        string
	HotbarNamesPurpose string
	HotbarNamesTip     string

	HowItWorks string
	Steps      []string
	Keyboard   string
	KeyUses    [][2]string
	Mouse      string
	MouseUses  [][2]string

	About AboutMessages
	Hints HintMessages
}

// AboutMessages is what every open project tells about itself.
type AboutMessages struct {
	Code    string
	Site    string
	News    string
	Problem string
	Opens   func(address string) string
	// Address is the title of an address that Elo could not open.
	Address string
	People  string
	Creator string
	// Places are the ones of the podium of the site, from the first.
	Places   [3]string
	MadeWith string
	Promises []string
	Notice   string
}

// HintMessages are the keys at the bottom of a window, from the most to the least useful.
type HintMessages struct {
	Move    string
	Choose  string
	Open    string
	Play    string
	Change  string
	Type    string
	Sort    string
	Explain string
	Back    string
}

// InterfaceMessages has the text that only the interactive interface shows.
type InterfaceMessages struct {
	Instances string
	Addons    string
	Help      string

	// TooSmall asks for a larger terminal, in columns and rows.
	TooSmall func(neededWidth, neededHeight, width, height int) string
	// DeleteMine activates without keeping the files that are in the way.
	DeleteMine         string
	ConfirmReplacement func(name string, paths []string) string
	Browse             string
	Attention          func(name string) string

	Working     string
	Downloading string
	Cancelled   string

	UpdatePurpose string

	Done    string
	Problem string

	Play           string
	Activate       string
	Create         string
	Open           string
	Import         string
	RemoveInstance string
	Deactivate     string
	Remove         string
	Cancel         string
	Accept         string
	Save           string

	RestoreOriginals string
	Activated        func(name string) string

	Active             string
	Inactive           string
	ModsLabel          string
	ResourcePacksLabel string
	ShadersLabel       string
	WorldsLabel        string

	NewInstance  string
	NameField    string
	VersionField string
	LoaderField  string

	GameSettingsField string
	CurrentSettings   string
	DefaultSettings   string

	Library             func(count int) string
	FindModpack         string
	ConfirmRemoval      func(name string) string
	ConfirmRemovalInUse func(name string) string
}

type ErrorMessages struct {
	NotInstalled          string
	OccupiedPath          func(path string) string
	TerminalNotFound      func(command string) string
	WindowNotOpened       func(terminal string) string
	LauncherNotFound      func(text string) string
	MinecraftOrNone       string
	LauncherNotProgram    func(path string) string
	LauncherNotExecutable func(path string) string
	LauncherNotOpened     func(name, cause string) string
	HiddenInstances       func(name, command string) string
	LoaderNotInstalled    func(loader, cause string) string
	// NoLoaderRelease has the release in the loader when the instance asks for one.
	NoLoaderRelease   func(loader, minecraft string) string
	LoaderTooOld      func(loader, minecraft string) string
	LoaderNeedsJava   func(loader, minecraft string) string
	InstallerFailed   func(cause string) string
	InvalidLoaderFile func(loader string) string
	LauncherNeeded    string
	JavaMissing       string
	RightsKept        string
	InvalidVersion    func(text string) string
	InvalidRepository func(text string) string
	ReleaseNotFound   func(version string) string
	CorruptRelease    func(file string) string
	ReleasesFailed    func(cause string) string
	InvalidCode       string
	UnknownCode       string
	DamagedGift       string
	NewerGift         string
	GiftsFailed       func(cause string) string
	UpdateFailed      func(cause string) string
	UnsafeHome        func(path string) string
	DataInside        func(path string) string

	UnknownCommand          func(name string) string
	UnexpectedArgument      func(argument string) string
	MissingArgument         func(argument string) string
	UnknownFlag             func(flag string) string
	InvalidFlagSyntax       func(flag string) string
	InvalidFlagValue        func(flag, value string) string
	MissingFlagValue        func(flag string) string
	MissingFlag             func(flag string) string
	NewlineInValue          string
	TerminalNeeded          string
	TestNeedsTerminal       string
	NotInitialized          string
	AlreadyInitialized      func(home string) string
	DirectoryNotFound       func(path string) string
	InvalidInstanceName     string
	InvalidMinecraftVersion string
	ReservedInstanceName    func(name string) string
	InstanceExists          func(name string) string
	InstanceNotFound        func(name string) string
	InstanceActive          func(name string) string

	NoMinecraftPath    string
	InvalidManagedPath func(path string) string
	NotChoosable       func(path string) string
	MinecraftInUse     func(instance string) string
	NothingToCopy      func(path string) string
	VersionNeeded      string
	FileExists         func(path string) string
	FolderMissing      func(path string) string
	UnknownFormat      func(path string) string
	ExportOption       string
	InvalidParcel      func(path string) string
	NewerParcel        string
	PackNeedsVersion   string
	PackNeedsLoader    func(loader string) string
	PackWithoutLoader  func(loader string) string
	InvalidMode        string
	ForeignLink        func(path, target string) string
	ReplacedLink       func(path string) string
	UnexpectedFile     func(path string) string
	BlockedParent      func(path string) string
	BackupExists       func(path, backup string) string
	BackupMissing      func(path, backup string) string
	UnknownOriginal    func(path, original string) string
	ChangedMeanwhile   func(path string) string
	Overlap            func(path, other string) string
	MinecraftChanged   func(recorded, configured string) string
	InterruptedMove    func(path, aside string) string
	LinksUnsupported   func(directory, cause string) string
	LinksForbidden     string
	InUse              func(path string) string
	StillManaging      string
	Busy               string
	PartialReset       string
	Incomplete         func(cause string) string
	Inconsistent       string

	InvalidAddonType     string
	InvalidPlatform      string
	InvalidLimit         string
	InvalidAddonPath     string
	UnknownProvider      func(name string) string
	NotPreferable        func(provider string) string
	ProviderFailed       func(provider, cause string) string
	ProjectNotFound      func(text string) string
	NoCompatibleRelease  func(name string) string
	ShaderPlatformNeeded string
	PlatformNotAllowed   string
	UnsupportedAddonType func(name, kind string) string
	Collision            func(files []string) string
	CorruptDownload      func(name string) string
	AddonChanged         func(file string) string
	AddonNotInstalled    func(text string) string
	NotRegularFile       func(file string) string
	AlreadyManaged       func(file string) string
	AddonModified        func(file string) string
	InvalidRegistryEntry func(key string) string
	StillRequired        string
	AddonOrFile          string
	Interrupted          string
	// Crashed follows the technical details that the interface prints.
	Crashed string

	FileNotFound           func(path string) string
	NotAnImage             func(path string) string
	ImageTooLarge          func(path string, side int) string
	InvalidModpack         func(path string) string
	InvalidModpackIndex    string
	InvalidListing         string
	UnsafeModpackPath      func(path string) string
	UnsupportedModpackPath func(path string) string
	UntrustedAddress       func(address string) string
	NotAModpack            func(name string) string
	IncompatibleModpack    func(required, instance, current string) string
	MigrateNeeded          string
	ProviderNotAllowed     string

	InvalidChannel     string
	NothingToUndo      func(instance string) string
	HistoryChanged     string
	ChangeInterrupted  func(instance string) string
	NoRelease          func(name, version string) string
	NoUpdate           func(name string) string
	AddonsOrAll        string
	ProblemsFound      func(count int) string
	WouldBreak         string
	NoModpack          func(instance string) string
	ModpackFromFile    func(modpack string) string
	OtherModpack       func(installed, found string) string
	NotAFile           func(path string) string
	ModpackFilesChange func(instance string) string
}

var catalogs = map[Language]Messages{
	English:             english,
	BrazilianPortuguese: brazilianPortuguese,
}

func MessagesIn(language Language) Messages {
	return catalogs[language]
}
