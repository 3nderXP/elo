package i18n

import (
	"fmt"
	"strings"
)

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
			Summary: "Cria, ativa, lista, desativa ou remove instâncias",
			Details: "Cria, ativa, lista, desativa ou remove instâncias.",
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
A instância ativa só é removida com --reset, que antes devolve as pastas
originais do Minecraft.`,
		},
		ActivateInstance: CommandHelp{
			Summary: "Ativa uma instância ou troca para ela",
			Details: `Ativa uma instância ou troca a atual por ela. O modo backup guarda as pastas
originais e é o padrão. O modo replace apaga para sempre as pastas reais que
encontrar, depois de confirmar.

Se o Elo for interrompido, execute o mesmo comando de novo para continuar.`,
		},
		ResetInstances: CommandHelp{
			Summary: "Desativa a instância e devolve as pastas originais",
			Details: `Remove os links criados pelo Elo e devolve as pastas originais guardadas.
O que o modo replace apagou não pode ser recuperado.`,
		},
		Status: CommandHelp{
			Summary: "Verifica o que o Elo está gerenciando",
			Details: `Mostra a instância ativa e confere os links e os backups. O código de saída é 1
quando algo não confere.`,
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
		Mode:             "o que fazer com as pastas que já existem: backup ou replace",
		ResetFirst:       "Antes de remover, devolve as pastas originais se a instância estiver ativa",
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

		Activated: func(name string) string {
			return "Instância ativa: " + name
		},
		ConfirmActivation: func(name string) string {
			return fmt.Sprintf("Ativar a instância '%s'? As pastas reais serão guardadas em um backup.", name)
		},
		ConfirmSwitch: func(previous, name string) string {
			return fmt.Sprintf("Trocar a instância ativa de '%s' para '%s'?", previous, name)
		},
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Ativar '%s' no modo replace apaga para sempre:\n  %s\nContinuar?", name, strings.Join(paths, "\n  "))
		},
		ActivationCancelled: "Ativação cancelada.",
		IgnoredPaths: func(paths []string) string {
			return "O Elo não consegue vincular estes caminhos da instância, então o jogo não vai usá-los:\n  " + strings.Join(paths, "\n  ")
		},

		Reset:          "Instância desativada; pastas originais devolvidas.",
		NothingToReset: "Nada a desfazer: o Elo não está gerenciando nenhuma instância.",
		ConfirmReset:   "Parar de gerenciar esta instância e devolver as pastas originais?",
		ResetCancelled: "Operação cancelada.",
	},
	Status: StatusMessages{
		Minecraft: func(path string) string {
			return "Minecraft: " + path
		},
		ActiveInstance: func(name string) string {
			return "Instância ativa: " + name
		},
		FolderColumn:   "PASTA",
		LinkColumn:     "LINK",
		OriginalColumn: "ORIGINAL",
		StateColumn:    "ESTADO",
		Originals: OriginalMessages{
			BackedUp: "guardado",
			Absent:   "não existia",
			Removed:  "apagado",
		},
		States: StateMessages{
			Linked:           "ok",
			BrokenLink:       "link quebrado",
			DivergentLink:    "link alterado",
			MissingLink:      "link ausente",
			InstanceMismatch: "outra instância",
			ExternalLink:     "link externo",
			RealDirectory:    "pasta real",
			Unmanaged:        "não gerenciado",
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instâncias",
		Status:    "Estado",
		Theme:     "Tema",
		Help:      "Ajuda",
		Quit:      "Sair",

		HomeHints:   "↑↓ escolher · enter abrir · ? ajuda · q sair",
		WindowHints: "↑↓ escolher · ←→ botão · enter confirmar · esc fechar",
		DialogHints: "tab próximo · enter confirmar · esc cancelar",

		Idle: "Nenhuma instância ativa",
		Playing: func(name string) string {
			return "● " + name + " está ativa"
		},
		Attention: func(name string) string {
			return "▲ " + name + ": algo está errado, veja Estado"
		},

		Working: "Trabalhando… mantenha esta janela aberta.",
		HelpText: `Cada instância tem seus próprios mods e mundos.
Ative uma e abra o Minecraft no launcher de sempre.
Desative para ter seus arquivos originais de volta.

tab próxima janela · esc fechar · t tema
- minimizar · + maximizar · n nova instância
shift+setas movem · ctrl+setas redimensionam

Com o mouse, arraste a barra de título para mover
a janela e as bordas para redimensionar.`,
		Done:    "Pronto!",
		Problem: "Algo deu errado",

		Activate:   "Ativar",
		Create:     "Nova",
		Deactivate: "Desativar",
		Remove:     "Remover",
		Cancel:     "Cancelar",
		Accept:     "OK",
		Save:       "Salvar",

		RestoreOriginals: "Devolver arquivos originais",
		Activated: func(name string) string {
			return name + " está ativa. Abra o Minecraft no launcher de sempre."
		},

		Active:             "Ativa",
		Inactive:           "Inativa",
		VersionLabel:       "Minecraft",
		LoaderLabel:        "Loader de mods",
		ModsLabel:          "Mods",
		ResourcePacksLabel: "Resource packs",
		ShadersLabel:       "Shaders",
		WorldsLabel:        "Mundos",

		NewInstance:   "Nova instância",
		NameField:     "Nome (letras sem acento, números, _ e -)",
		VersionField:  "Versão do Minecraft (opcional)",
		LoaderField:   "Loader de mods (←→ para trocar)",
		SetupTitle:    "Boas-vindas ao Elo",
		SetupText:     "Onde fica a pasta do seu Minecraft? Nada muda nela até você ativar uma instância.",
		MinecraftPath: "Pasta .minecraft",

		EmptyLibrary: "Nenhuma instância ainda. Escolha Nova para criar a primeira.",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover a instância '%s' para sempre?\nOs mods, as configurações e os mundos dela serão apagados.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("A instância '%s' está em uso. Desativar, devolver seus arquivos originais e removê-la para sempre?\nOs mods, as configurações e os mundos dela serão apagados.", name)
		},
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
		TerminalNeeded: "O modo interativo precisa de um terminal. Execute 'elo help' para ver os comandos.",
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
			return fmt.Sprintf("A instância '%s' está ativa. Execute 'elo instances reset' antes ou use --reset.", name)
		},

		NoMinecraftPath: func(file string) string {
			return "MINECRAFT_PATH não está definido em " + file + "."
		},
		InvalidManagedPath: func(path string) string {
			return "Caminho gerenciado inválido: " + path
		},
		InvalidMode: "Modo inválido: use backup ou replace.",
		ForeignLink: func(path, target string) string {
			return fmt.Sprintf("%s é um link para %s que não foi criado pelo Elo. Mova-o para outro lugar e tente de novo.", path, target)
		},
		ReplacedLink: func(path string) string {
			return path + " não é mais o link criado pelo Elo; o jogo ou outro programa o substituiu. Mova-o para outro lugar e tente de novo."
		},
		UnexpectedFile: func(path string) string {
			return path + " não deveria existir, segundo os registros do Elo. Mova-o para outro lugar e tente de novo."
		},
		BlockedParent: func(path string) string {
			return path + " não é uma pasta real, então o Elo não vai alterar nada dentro dela."
		},
		BackupExists: func(path, backup string) string {
			return fmt.Sprintf("%s existe e já tem um backup, que não será sobrescrito: %s", path, backup)
		},
		BackupMissing: func(path, backup string) string {
			return fmt.Sprintf("O backup dos arquivos originais não foi encontrado: %s. Se ele se perdeu de vez, apague a linha 'ORIGINAL_%s=backed_up' do state.conf, na pasta do Elo.", backup, path)
		},
		UnknownOriginal: func(path, original string) string {
			return fmt.Sprintf("Estado original desconhecido para '%s': %s", path, original)
		},
		ChangedMeanwhile: func(path string) string {
			return path + " mudou depois de ser conferido. Feche o jogo, se estiver aberto, e tente de novo."
		},
		Overlap: func(path, other string) string {
			return fmt.Sprintf("%s e %s são a mesma pasta, ou uma está dentro da outra. Deixe-as separadas, senão arquivos seriam perdidos.", path, other)
		},
		MinecraftChanged: func(recorded, configured string) string {
			return fmt.Sprintf("O Elo ainda está gerenciando %s, mas o MINECRAFT_PATH do config.conf agora é %s. Volte ao caminho antigo, execute 'elo instances reset' e só depois mude-o.", recorded, configured)
		},
		InterruptedMove: func(path, aside string) string {
			return fmt.Sprintf("Uma operação interrompida deixou os arquivos originais em %s, e há algo novo no lugar deles: %s. Mova o que é novo para outro lugar e tente de novo.", aside, path)
		},
		LinksUnsupported: func(directory, cause string) string {
			return fmt.Sprintf("Não é possível criar links em %s, então nada foi alterado. %s", directory, cause)
		},
		Busy:         "Outro comando do Elo está em execução. Espere ele terminar e tente de novo.",
		PartialReset: "Restauração incompleta: todo o resto foi devolvido. Resolva os problemas acima e execute 'elo instances reset' de novo.",
		Incomplete: func(cause string) string {
			return cause + "\nA operação parou no meio, mas nenhum backup foi descartado. Execute o mesmo comando de novo para continuar, ou 'elo instances reset' para voltar atrás."
		},
		Inconsistent: "Alguns links não batem com os registros do Elo. Veja a coluna ESTADO.",
	},
}
