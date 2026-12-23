package i18n

type Messages struct {
	Commands     CommandMessages
	Help         HelpMessages
	Flags        FlagMessages
	Prefixes     PrefixMessages
	Confirmation ConfirmationMessages
	Setup        SetupMessages
	Instances    InstanceMessages
	Errors       ErrorMessages
}

type CommandMessages struct {
	Root           CommandHelp
	Help           CommandHelp
	Version        CommandHelp
	Init           CommandHelp
	Instances      CommandHelp
	CreateInstance CommandHelp
	ListInstances  CommandHelp
	RemoveInstance CommandHelp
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
	Help             string
	Version          string
	Yes              string
	MinecraftPath    string
	MinecraftVersion string
	Loader           string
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

type SetupMessages struct {
	Initialized func(minecraftPath string) string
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
	ConfirmRemoval   func(name string) string
	RemovalCancelled string
}

type ErrorMessages struct {
	UnknownCommand      func(name string) string
	UnexpectedArgument  func(argument string) string
	MissingArgument     func(argument string) string
	UnknownFlag         func(flag string) string
	InvalidFlagSyntax   func(flag string) string
	InvalidFlagValue    func(flag, value string) string
	MissingFlagValue    func(flag string) string
	MissingFlag         func(flag string) string
	NewlineInValue      string
	NotInitialized      string
	AlreadyInitialized  func(home string) string
	DirectoryNotFound   func(path string) string
	InvalidInstanceName string
	InstanceExists      func(name string) string
	InstanceNotFound    func(name string) string
	InstanceActive      func(name string) string
}

var catalogs = map[Language]Messages{
	English:             english,
	BrazilianPortuguese: brazilianPortuguese,
}

func MessagesIn(language Language) Messages {
	return catalogs[language]
}
