package i18n

import "fmt"

var brazilianPortuguese = Messages{
	Commands: CommandMessages{
		Root: CommandHelp{
			Summary: "Gerenciador de instâncias de Minecraft",
			Details: `Elo — gerenciador de instâncias de Minecraft

O Elo troca mods, resource packs, shaders e configurações por meio de
links simbólicos, sem depender de um launcher específico.`,
		},
		Help: CommandHelp{
			Summary: "Mostra a ajuda geral ou de um comando",
			Details: "Mostra a ajuda geral ou explica um comando.",
		},
		Version: CommandHelp{
			Summary: "Mostra a versão instalada do Elo",
			Details: "Mostra a versão instalada do Elo.",
		},
		Init: CommandHelp{
			Summary: "Configura a pasta .minecraft que o Elo vai gerenciar",
			Details: "Prepara o Elo para usar uma pasta .minecraft que já existe. Nenhum arquivo é movido.",
		},
		Instances: CommandHelp{
			Summary: "Cria, lista ou remove instâncias",
			Details: "Cria, lista ou remove instâncias.",
		},
		CreateInstance: CommandHelp{
			Summary: "Cria uma instância vazia",
			Details: `Cria uma instância vazia. O nome aceita letras sem acento, números, "_" e "-".
Sem as opções, a versão fica "unknown" e o loader fica "vanilla".

O Elo registra a versão e o loader, mas não os instala.`,
		},
		ListInstances: CommandHelp{
			Summary: "Lista as instâncias",
			Details: "Lista as instâncias com versão, loader e qual está ativa.",
		},
		RemoveInstance: CommandHelp{
			Summary: "Remove uma instância para sempre",
			Details: `Remove para sempre uma instância e tudo que há nela, inclusive os mundos.
A instância ativa não pode ser removida.`,
		},
	},
	Help: HelpMessages{
		Usage:       "Uso:",
		Commands:    "Comandos disponíveis:",
		Examples:    "Exemplos:",
		Flags:       "Opções:",
		GlobalFlags: "Opções globais:",
		MoreAbout:   "Mais sobre um comando:",
		SeeCommands: func(command string) string {
			return fmt.Sprintf("Execute '%s --help' para ver os comandos disponíveis.", command)
		},
	},
	Flags: FlagMessages{
		Help:             "Mostra a ajuda",
		Version:          "Mostra a versão instalada do Elo",
		Yes:              "Confirma sem perguntar",
		MinecraftPath:    "`caminho` da pasta .minecraft (obrigatório)",
		MinecraftVersion: "`versão` do Minecraft",
		Loader:           "`loader` de mods, como fabric ou neoforge",
	},
	Prefixes: PrefixMessages{
		Info:    "info:",
		Warning: "aviso:",
		Error:   "erro:",
	},
	Confirmation: ConfirmationMessages{
		Hint:     "[s/N]",
		Accepted: []string{"s", "sim", "y", "yes"},
		NeedsYes: func(question string) string {
			return question + " Use --yes para executar sem interação."
		},
	},
	Setup: SetupMessages{
		Initialized: func(minecraftPath string) string {
			return "Elo configurado. .minecraft: " + minecraftPath
		},
	},
	Instances: InstanceMessages{
		NameColumn:    "NOME",
		VersionColumn: "VERSÃO",
		LoaderColumn:  "LOADER",
		StatusColumn:  "ESTADO",
		Active:        "ativa",
		None:          "Nenhuma instância encontrada.",
		Created: func(name string) string {
			return "Instância criada: " + name
		},
		Removed: func(name string) string {
			return "Instância removida: " + name
		},
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover a instância '%s' para sempre?", name)
		},
		RemovalCancelled: "Remoção cancelada.",
	},
	Errors: ErrorMessages{
		UnknownCommand: func(name string) string {
			return "Comando desconhecido: " + name
		},
		UnexpectedArgument: func(argument string) string {
			return "Argumento inesperado: " + argument
		},
		MissingArgument: func(argument string) string {
			return "Falta o argumento: " + argument
		},
		UnknownFlag: func(flag string) string {
			return "Opção desconhecida: " + flag
		},
		InvalidFlagSyntax: func(flag string) string {
			return "Sintaxe de opção inválida: " + flag
		},
		InvalidFlagValue: func(flag, value string) string {
			return fmt.Sprintf("Valor inválido para %s: %s", flag, value)
		},
		MissingFlagValue: func(flag string) string {
			return fmt.Sprintf("A opção %s precisa de um valor.", flag)
		},
		MissingFlag: func(flag string) string {
			return fmt.Sprintf("Informe %s.", flag)
		},
		NewlineInValue: "Os valores de configuração não podem ter quebra de linha.",
		NotInitialized: "O Elo ainda não foi configurado. Execute 'elo init --minecraft-path <caminho>'.",
		AlreadyInitialized: func(home string) string {
			return fmt.Sprintf("O Elo já está configurado em %s.", home)
		},
		DirectoryNotFound: func(path string) string {
			return "Pasta não encontrada: " + path
		},
		InvalidInstanceName: "Nome de instância inválido: use apenas letras sem acento, números, '_' e '-'.",
		InstanceExists: func(name string) string {
			return fmt.Sprintf("A instância '%s' já existe.", name)
		},
		InstanceNotFound: func(name string) string {
			return "Instância não encontrada: " + name
		},
		InstanceActive: func(name string) string {
			return fmt.Sprintf("A instância '%s' está ativa. Execute 'elo instances reset' antes.", name)
		},
	},
}
