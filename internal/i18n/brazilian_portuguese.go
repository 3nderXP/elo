package i18n

import "fmt"

var brazilianPortuguese = Messages{
	Commands: CommandMessages{
		Root: `Elo — gerenciador de instâncias de Minecraft

O Elo troca mods, resource packs, shaders e configurações por meio de
links simbólicos, sem depender de um launcher específico.`,
		Help:    "Mostra a ajuda geral ou de um comando",
		Version: "Mostra a versão instalada do Elo",
	},
	Help: HelpMessages{
		Usage:       "Uso:",
		Commands:    "Comandos disponíveis:",
		Examples:    "Exemplos:",
		Flags:       "Opções:",
		GlobalFlags: "Opções globais:",
		MoreAbout:   "Mais sobre um comando:",
		HelpFlag:    "Mostra a ajuda",
		VersionFlag: "Mostra a versão instalada do Elo",
		SeeCommands: func(command string) string {
			return fmt.Sprintf("Execute '%s --help' para ver os comandos disponíveis.", command)
		},
	},
	Errors: ErrorMessages{
		Prefix: "erro:",
		UnknownCommand: func(name string) string {
			return "Comando desconhecido: " + name
		},
		UnexpectedArgument: func(argument string) string {
			return "Argumento inesperado: " + argument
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
	},
}
