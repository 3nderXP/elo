package i18n

type Messages struct {
	Commands CommandMessages
	Help     HelpMessages
	Errors   ErrorMessages
}

type CommandMessages struct {
	Root    string
	Help    string
	Version string
}

type HelpMessages struct {
	Usage       string
	Commands    string
	Examples    string
	Flags       string
	GlobalFlags string
	MoreAbout   string
	HelpFlag    string
	VersionFlag string
	SeeCommands func(command string) string
}

type ErrorMessages struct {
	Prefix             string
	UnknownCommand     func(name string) string
	UnexpectedArgument func(argument string) string
	UnknownFlag        func(flag string) string
	InvalidFlagSyntax  func(flag string) string
	InvalidFlagValue   func(flag, value string) string
}

var catalogs = map[Language]Messages{
	English:             english,
	BrazilianPortuguese: brazilianPortuguese,
}

func MessagesIn(language Language) Messages {
	return catalogs[language]
}
