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
		Update: CommandHelp{
			Summary: "Atualiza o Elo",
			Details: `Instala a versão estável mais nova, ou a de --version. Se algo falhar, a versão atual
continua em uso.`,
		},
		Uninstall: CommandHelp{
			Summary: "Remove o Elo do computador",
			Details: `Devolve as pastas originais do Minecraft e remove o programa. Suas instâncias ficam,
a menos que você use --purge.`,
		},
		Setup: CommandHelp{
			Summary: "Instala este programa",
			Details: `Instala este programa. Quem usa é o instalador e a atualização.`,
		},
		Launch: CommandHelp{
			Summary: "Abre o Elo no terminal escolhido",
			Details: `Abre o Elo no terminal escolhido na instalação. Quem usa é o atalho.`,
		},
		InstanceIcon: CommandHelp{
			Summary: "Escolhe a imagem de uma instância",
			Details: `Usa uma imagem do computador como ícone de uma instância. O Elo guarda uma cópia, então
o arquivo original pode ser movido ou apagado. Aceita PNG, JPEG, WebP e GIF.`,
		},
		RemoveInstance: CommandHelp{
			Summary: "Remove uma instância para sempre",
			Details: `Remove para sempre uma instância e tudo que há nela, inclusive os mundos.
A instância ativa só é removida com --reset, que antes devolve as pastas
originais do Minecraft.`,
		},
		CaptureMinecraft: CommandHelp{
			Summary: "Criar uma instância a partir do seu Minecraft atual",
			Details: `Copia para uma instância nova os mods, mundos, ajustes e outros arquivos que você usa
agora. Os originais são apenas lidos e ficam onde estão. A versão e o loader vêm do que
os seus mods pedem ou, sem mods, da última vez que você jogou, a não ser que você use
--version e --loader.`,
		},
		DuplicateInstance: CommandHelp{
			Summary: "Copiar uma instância para uma nova",
			Details: "Copia tudo o que uma instância tem, inclusive os mundos. As duas não dividem arquivos.",
		},
		ExportInstance: CommandHelp{
			Summary: "Salvar uma instância em um arquivo",
			Details: `O nome do arquivo decide o formato:

  .elo     a instância inteira com os mods, que outro computador importa sem internet.
           Use --share para mandar a amigos sem seus mundos e arquivos pessoais
  .mrpack  um modpack para outras pessoas, que a maioria dos launchers abre. Mundos e
           arquivos pessoais ficam de fora, a não ser que você inclua

O Elo mostra antes o que vai no arquivo e nunca sobrescreve outro.`,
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
		Files: CommandHelp{
			Summary: "Escolher o que cada instância tem só para ela",
			Details: `Lista o que existe no Minecraft além das pastas padrão, como o options.txt e os mapas de
um mod, e de quem é: de cada instância ou de todas. O que o Elo não conhece fica
compartilhado até você escolher.`,
		},
		SeparateFile: CommandHelp{
			Summary: "Separar um arquivo ou pasta por instância",
			Details: `A partir da próxima ativação, cada instância tem o seu. A que não tem nenhum começa com
uma cópia do que você tinha antes do Elo.`,
		},
		ShareFile: CommandHelp{
			Summary: "Usar o mesmo arquivo ou pasta em todas as instâncias",
			Details: `A partir da próxima ativação, todas as instâncias usam o que está no Minecraft. Os que as
instâncias já têm ficam guardados e voltam se você separar de novo.`,
		},
		Addons: CommandHelp{
			Summary: "Buscar e gerenciar os addons de uma instância",
			Details: `Busca e gerencia mods, resource packs e shaders de uma instância.`,
		},
		SearchAddons: CommandHelp{
			Summary: "Buscar projetos públicos",
			Details: `Busca projetos públicos. Tipos: mod, modpack, resourcepack, shader.

A instância filtra pela versão do Minecraft e, quando o tipo é mod, também pelo
loader. Sem --instance, vale a instância ativa.`,
		},
		InstallAddon: CommandHelp{
			Summary: "Instalar um addon e o que ele precisa",
			Details: `Instala um addon compatível e os addons que ele exige. O plano aparece antes de
qualquer mudança. Arquivos existentes nunca são sobrescritos, e um arquivo que já
é o certo é reaproveitado.

Um shader exige --platform iris ou --platform optifine.`,
		},
		ListAddons: CommandHelp{
			Summary: "Listar os addons de uma instância",
			Details: `Lista os addons de uma instância. O estado é gerenciado, modificado, ausente ou
externo, que é um arquivo que o Elo não gerencia.`,
		},
		AdoptAddon: CommandHelp{
			Summary: "Passar a gerenciar um arquivo que já está na instância",
			Details: `Passa a gerenciar um arquivo que está direto em mods, resourcepacks ou
shaderpacks. Ele não é movido nem copiado.`,
		},
		RemoveAddon: CommandHelp{
			Summary: "Remover um addon de uma instância",
			Details: `Remove um addon gerenciado pelo Elo. --file remove um arquivo exato, mesmo que
seja externo ou modificado. --remove-orphans também oferece remover dependências
de que nada mais precisa.

Quando outros addons precisam dele, o Elo mostra quais e pergunta de novo. --yes
não aceita essa pergunta; --force aceita, e os outros addons podem parar de
funcionar.`,
		},
		Provider: CommandHelp{
			Summary: "Mostrar ou trocar o provedor preferido",
			Details: `Mostra, lista ou troca o provedor usado para buscar e instalar addons.`,
		},
		ShowProvider: CommandHelp{
			Summary: "Mostrar o provedor preferido",
			Details: `Mostra o provedor preferido.`,
		},
		ListProviders: CommandHelp{
			Summary: "Listar os provedores disponíveis",
			Details: `Lista os provedores disponíveis.`,
		},
		SetProvider: CommandHelp{
			Summary: "Trocar o provedor preferido",
			Details: `Troca o provedor preferido.`,
		},
		ImportInstance: CommandHelp{
			Summary: "Criar uma instância a partir de um modpack",
			Details: `Cria uma instância a partir de um modpack do Modrinth, que é um arquivo .mrpack local ou um
projeto que o Elo baixa, ou de um arquivo .elo que o Elo exportou. Tudo é conferido antes de
a instância aparecer.

O Elo registra o loader do modpack, mas não o instala.`,
		},
		ChangeVersion: CommandHelp{
			Summary: "Trocar a versão do Minecraft de uma instância",
			Details: `Troca a versão do Minecraft de uma instância. Antes, o Elo mostra o que a troca
significa para cada addon.

Com --migrate, os addons são trocados pelos da nova versão, e os arquivos antigos ficam
em um backup dentro da instância. Sem ele, só a versão registrada muda. Um arquivo
modificado nunca é tocado.`,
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
		Help:               "Mostra a ajuda",
		Version:            "Mostra a versão instalada do Elo",
		Yes:                "Confirma sem perguntar",
		MinecraftPath:      "`caminho` da pasta .minecraft (sem ele, abre o guia de configuração)",
		MinecraftVersion:   "`versão` do Minecraft",
		Loader:             "`loader` de mods, como fabric ou neoforge",
		DefaultSettings:    "começa com os ajustes padrão do jogo, em vez de uma cópia dos seus",
		IncludeUnknown:     "copia também os arquivos que o Elo não conhece",
		PackVersion:        "`versão` do modpack (padrão 1.0.0)",
		LoaderVersion:      "`versão` do loader, quando o Elo não souber",
		Share:              "cria um arquivo .elo para amigos, sem seus mundos e arquivos pessoais",
		IncludeWorlds:      "inclui os mundos no que você compartilha",
		IncludePersonal:    "inclui seus ajustes, servidores e mapas no que você compartilha",
		Mode:               "o que fazer com as pastas que já existem: backup ou replace",
		ResetFirst:         "Antes de remover, devolve as pastas originais se a instância estiver ativa",
		AddonType:          "`tipo` do addon: mod, modpack, resourcepack ou shader",
		Instance:           "`nome` da instância",
		Provider:           "`provedor` do addon",
		Limit:              "`quantidade` de resultados, de 1 a 100",
		Platform:           "`plataforma` do shader: iris ou optifine",
		DryRun:             "Mostrar o plano sem mudar nada",
		File:               "`caminho` relativo do arquivo, como mods/exemplo.jar",
		RemoveOrphans:      "Remover também dependências de que nada mais precisa",
		RemoveIcon:         "Voltar ao ícone padrão",
		Force:              "Remover mesmo que outros addons precisem dele",
		Migrate:            "Trocar os addons pelos da nova versão",
		RemoveIncompatible: "Com --migrate, mover também os addons incompatíveis para o backup",
		ReleaseVersion:     "`versão` exata, como v0.7.0",
		Purge:              "Apagar também todas as instâncias, para sempre",
		InstallFolder:      "`pasta` onde o Elo é instalado",
		CommandFolder:      "`pasta` do comando elo",
		Repository:         "`repositório` do GitHub com as versões",
		InstalledVersion:   "`versão` que está sendo instalada",
		Terminal:           "`comando` do terminal que o atalho abre",
		ConfigureShortcut:  "Escolher de novo o terminal do atalho",
		NoShortcut:         "Não criar atalho",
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
	Program: ProgramMessages{
		ChooseTerminal:  "Qual terminal o atalho do Elo deve abrir?",
		ChoiceHint:      "Número (Enter para 1):",
		OtherTerminal:   "Outro",
		TerminalCommand: "Comando do terminal:",
		WithoutShortcut: "Sem atalho",
		Installed: func(version, command string) string {
			return "Elo " + version + " instalado. Para abrir: " + command
		},
		ShortcutCreated: func(path string) string {
			return "Atalho criado: " + path
		},
		ShortcutFailed: func(cause string) string {
			return "O Elo funciona, mas não deu para terminar o atalho: " + cause
		},
		NotInSearchPath: func(folder string) string {
			return folder + " não está no seu PATH. Adicione para usar o comando elo em qualquer pasta."
		},

		UpToDate: func(version string) string {
			return "O Elo " + version + " já é a versão mais nova."
		},
		ConfirmUpdate: func(current, version string) string {
			return "Atualizar o Elo de " + current + " para " + version + "?"
		},
		UpdateCancelled: "Atualização cancelada.",
		Downloading: func(version string) string {
			return "Baixando o Elo " + version + "..."
		},

		Update:           "Atualizar",
		LookForUpdate:    "Buscar atualização",
		RestartsAfter:    "Suas instâncias não mudam, e o Elo abre de novo quando terminar.",
		WhereToUpdate:    "Para instalar, use o botão do menu inicial.",
		Uninstall:        "Desinstalar",
		DeleteEverything: "Apagar tudo",
		UpdateTo: func(version string) string {
			return "Atualizar para " + version
		},
		Available: func(version string) string {
			return "Saiu o Elo " + version
		},

		NoDataFound: func(home string) string {
			return "Não há dados do Elo em " + home + ", então nada será apagado lá."
		},
		ConfirmUninstall: func(home string) string {
			return "Desinstalar o Elo? Suas instâncias continuam em " + home + "."
		},
		ConfirmPurge: func(home string) string {
			return "Desinstalar o Elo e apagar para sempre todas as instâncias em " + home + ", inclusive os mundos?"
		},
		UninstallCancelled: "Desinstalação cancelada.",
		Uninstalled: func(home string) string {
			return "O Elo foi desinstalado. Suas instâncias continuam em " + home + "."
		},
		Purged: "O Elo e os dados dele foram removidos.",
		LeftBehind: func(folder string) string {
			return folder + " foi mantida porque tem arquivos que o Elo não criou."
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
			return "Instância '" + name + "' criada."
		},
		Removed: func(name string) string {
			return "Instância '" + name + "' removida."
		},
		IconChosen: func(name string) string {
			return "'" + name + "' está de ícone novo."
		},
		IconRemoved: func(name string) string {
			return "'" + name + "' voltou ao ícone padrão."
		},
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover a instância '%s' para sempre?", name)
		},
		RemovalCancelled: "Remoção cancelada.",

		Activated: func(name string) string {
			return "Instância ativa: " + name
		},
		ConfirmActivation: func(name string) string {
			return fmt.Sprintf("Ativar '%s'? Seus arquivos atuais do Minecraft ficam guardados e voltam quando você desativar.", name)
		},
		ConfirmSwitch: func(previous, name string) string {
			return fmt.Sprintf("Trocar de '%s' para '%s'?", previous, name)
		},
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Ativar '%s' no modo replace apaga para sempre:\n  %s\nContinuar?", name, strings.Join(paths, "\n  "))
		},
		ActivationCancelled: "Ativação cancelada.",
		IgnoredPaths: func(paths []string) string {
			return "O Elo não consegue vincular estes caminhos da instância, então o jogo não vai usá-los:\n  " + strings.Join(paths, "\n  ")
		},

		Reset:          "Instância desativada. Seus arquivos voltaram para o Minecraft.",
		NothingToReset: "Nenhuma instância está ativa.",
		ConfirmReset:   "Desativar a instância e trazer seus arquivos de volta para o Minecraft?",
		ResetCancelled: "Operação cancelada.",
	},
	Addons: AddonMessages{
		IDColumn:        "ID",
		SlugColumn:      "SLUG",
		TypeColumn:      "TIPO",
		NameColumn:      "NOME",
		DownloadsColumn: "DOWNLOADS",
		SourceColumn:    "ORIGEM",
		VersionColumn:   "VERSÃO",
		StateColumn:     "ESTADO",
		FileColumn:      "ARQUIVO",
		KindColumn:      "PAPEL",
		ActionColumn:    "AÇÃO",
		NoneFound:       "Nenhum addon encontrado.",
		NoneInstalled:   "Esta instância não tem addons.",

		Managed:  "gerenciado",
		Modified: "modificado",
		Missing:  "ausente",
		External: "externo",

		Requested:  "addon",
		Dependency: "dependência",
		Download:   "baixar",
		Keep:       "já gerenciado",
		Reuse:      "reaproveitar",
		Collide:    "conflito",

		Plan: func(addon, instance string) string {
			return fmt.Sprintf("Plano de instalação de %s em %s:", addon, instance)
		},
		ConfirmInstall: func(addon, instance string) string {
			return fmt.Sprintf("Instalar '%s' e tudo de que ele precisa em '%s'?", addon, instance)
		},
		InstallCancelled: "Instalação cancelada.",
		LacksLoader: func(instance string) string {
			return "A instância '" + instance + "' é vanilla, então o jogo não vai carregar mods. Para usar, crie uma instância com o loader que eles pedem."
		},
		Downloading: func(name string, number, total, _ int) string {
			return fmt.Sprintf("Baixando %d de %d: %s", number, total, name)
		},
		Reused: func(file string) string {
			return "Arquivo existente verificado e reaproveitado: " + file
		},
		Installed: func(name, file string) string {
			return fmt.Sprintf("Instalado: %s (%s)", name, file)
		},

		ConfirmAdoption: func(file string) string {
			return fmt.Sprintf("Passar a gerenciar o arquivo externo '%s'?", file)
		},
		AdoptionCancelled: "Adoção cancelada.",
		Adopted: func(file string) string {
			return "Agora o Elo cuida de " + file
		},

		Dependents: func(name string) string {
			return fmt.Sprintf("Outros addons instalados precisam de '%s' e podem parar de funcionar:", name)
		},
		ConfirmDependents: "Remover mesmo que outros addons precisem dele?",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover para sempre o addon '%s'?", name)
		},
		RemovalCancelled: "Remoção cancelada.",
		Removed: func(name string) string {
			return name + " foi removido."
		},
		OrphansKept: "As dependências foram mantidas; use --remove-orphans para remover as que nada mais usa.",
		NoOrphans:   "Está tudo em uso. Não há nada para remover.",
		Orphans:     "Addons que ninguém usa mais:",
		ConfirmOrphans: func(count int) string {
			return fmt.Sprintf("Remover os addons que ninguém usa mais? Total: %d.", count)
		},
		OrphansRemoved: func(count int) string {
			return fmt.Sprintf("Addons sem uso removidos: %d", count)
		},
		CleanupCancelled: "As dependências foram mantidas.",
		KeptOrphan: func(reason string) string {
			return "Dependência mantida. " + reason
		},

		Preferred: func(provider string) string {
			return "Provedor preferido: " + provider
		},
		Providers: "PROVEDORES DISPONÍVEIS",
		ConfirmProvider: func(provider string) string {
			return fmt.Sprintf("Usar '%s' como provedor preferido?", provider)
		},
		ProviderCancelled: "Troca de provedor cancelada.",
	},
	Modpacks: ModpackMessages{
		Plan:           "Plano de instalação do modpack:",
		PackLabel:      "Modpack",
		InstanceLabel:  "Instância",
		MinecraftLabel: "Minecraft",
		LoaderLabel:    "Loader",
		DownloadsLabel: "Arquivos para baixar",
		OptionalLabel:  "Arquivos opcionais incluídos",

		Fetching: func(name string) string {
			return "Baixando modpack: " + name
		},
		Confirm: func(instance string) string {
			return fmt.Sprintf("Instalar em '%s'?", instance)
		},
		Progress: func(name string, number, total, percent int) string {
			return fmt.Sprintf("Progresso do modpack: %d/%d (%d%%): %s", number, total, percent, name)
		},
		NotEmpty: func(instance string) string {
			return fmt.Sprintf("'%s' já tem coisas dentro, e o modpack pode não combinar com elas. O melhor é usar uma instância vazia.", instance)
		},
		Extras: func(paths []string) string {
			return "Ele também traz: " + strings.Join(paths, ", ") + ".\nOs seus ficam guardados e voltam quando você sair da instância."
		},
		Ignored: func(paths []string) string {
			return "Ficaram de fora, por serem do launcher: " + strings.Join(paths, ", ")
		},
		ServerFilesIgnored: "Os arquivos do modpack para servidores foram ignorados.",
		Installed: func(instance string) string {
			return "Modpack instalado em '" + instance + "'."
		},
		ActivateAgain: func(instance string) string {
			return fmt.Sprintf("O modpack trouxe arquivos novos. Ative '%s' de novo para o jogo usá-los.", instance)
		},
		LoaderNotInstalled: func(loader, minecraft string) string {
			return fmt.Sprintf("Falta só o loader: no seu launcher, use %s com o Minecraft %s.", loader, minecraft)
		},
	},
	Migration: MigrationMessages{
		Upgrade:   "mais nova",
		Downgrade: "mais antiga",
		Change:    "diferente",

		Update:      "atualizar",
		Restore:     "restaurar",
		Keep:        "manter",
		Unavailable: "indisponível",
		Blocked:     "bloqueado",
		Unmanaged:   "sem provedor",
		Modified:    "modificado",
		Collision:   "conflito",
		External:    "externo",

		StateColumn:   "ESTADO",
		CurrentColumn: "ATUAL",
		TargetColumn:  "NOVA",
		Analysis:      "O que muda em cada addon:",

		AlreadyThere: func(version string) string {
			return "A instância já usa o Minecraft " + version + "."
		},
		Warning: func(relation, from, to string) string {
			return fmt.Sprintf("Versão %s do Minecraft: %s -> %s. Os addons atuais podem ser incompatíveis e impedir o jogo de abrir ou estragar mundos.", relation, from, to)
		},
		ConfirmChange: func(instance, version string) string {
			return fmt.Sprintf("Mudar '%s' para o Minecraft %s sem migrar os addons?", instance, version)
		},
		ChangeCancelled: "Troca de versão cancelada.",
		OnlyVersionChanged: func(version string) string {
			return "Versão alterada para " + version + "; os arquivos dos addons continuam os mesmos."
		},
		ConfirmMigration: func(instance, version string) string {
			return fmt.Sprintf("Migrar os addons compatíveis e mudar '%s' para o Minecraft %s?", instance, version)
		},
		ConfirmMigrationAndRemoval: func(instance, version string) string {
			return fmt.Sprintf("Migrar os addons compatíveis, remover os indisponíveis, sem provedor e bloqueados, e mudar '%s' para o Minecraft %s?", instance, version)
		},
		MigrationCancelled: "Migração cancelada.",
		Migrated: func(version, backup string) string {
			return fmt.Sprintf("Versão da instância alterada para %s. Backup da migração: %s", version, backup)
		},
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
			Rewritten:        "salvo pelo jogo",
			Shared:           "compartilhado até a próxima troca",
		},
	},
	Files: FileMessages{
		FileColumn:   "ARQUIVO",
		OwnerColumn:  "DE QUEM É",
		None:         "Não há nada além das pastas padrão.",
		EachInstance: "cada instância",
		AllInstances: "todas as instâncias",
		NotChosen:    "todas as instâncias (o Elo não conhece)",
		Chosen: func(path, owner string) string {
			return path + " agora é de " + owner + ". Vale a partir da próxima vez que você ativar uma instância."
		},
	},
	Replicas: ReplicaMessages{
		MyMinecraft:   "Meu Minecraft",
		FromMinecraft: "Copiar meu Minecraft",
		Copy:          "Copiar",
		Duplicate:     "Duplicar",
		Copying:       "Copiando",

		UnknownField: "Arquivos que o Elo não conhece",
		LeaveUnknown: "Deixar de fora",
		CopyUnknown:  "Copiar também",

		Contents: "O que será copiado:",
		Files: func(count int) string {
			return fmt.Sprintf("%d %s", count, plural(count, "arquivo", "arquivos"))
		},
		Size: func(bytes int64) string { return strings.Replace(sizeOf(bytes), ".", ",", 1) },
		Unknown: func(paths []string) string {
			return "Ficam de fora, porque o Elo não conhece: " + strings.Join(paths, ", ") + "."
		},
		Shared: func(paths []string) string {
			return "Todas as instâncias continuam usando: " + strings.Join(paths, ", ") + "."
		},
		OriginalsStay: "Seus arquivos continuam onde estão.",

		Confirm: func(instance, size string) string {
			return fmt.Sprintf("Criar '%s' com uma cópia de %s?", instance, size)
		},
		Progress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Copiando (%d%%): %s", percent, name)
		},
		Cancelled: "Cópia cancelada.",
	},
	Exports: ExportMessages{
		Export:     "Exportar",
		Import:     "Importar",
		Complete:   "Tudo, para mim (.elo)",
		Friends:    "Para amigos, sem internet (.elo)",
		Modpack:    "Modpack, para outros launchers (.mrpack)",
		Exporting:  "Exportando",
		Extracting: "Importando",

		PathField:          "Onde salvar",
		PackVersionField:   "Versão do modpack",
		LoaderVersionField: "Versão do loader",
		WorldsField:        "Mundos",
		PersonalField:      "Arquivos pessoais",
		LeaveOut:           "Deixar de fora",
		Include:            "Incluir",

		Contents:      "O que vai no arquivo:",
		NothingInside: "  nada",
		Linked: func(count int) string {
			return fmt.Sprintf("%d %s do Modrinth, como links.", count, plural(count, "addon", "addons"))
		},
		Copied: func(paths []string) string {
			return "Não estão no Modrinth, então vão dentro do arquivo: " + strings.Join(paths, ", ") + ". Veja se as licenças deixam você compartilhar."
		},
		LeftOut:         func(paths []string) string { return "Ficam de fora: " + strings.Join(paths, ", ") + "." },
		CompleteWarning: "O arquivo tem seus mundos, servidores e ajustes. Para mandar a alguém, escolha a exportação para amigos.",
		SettingsWarning: "As configurações dos mods podem ter senhas ou endereços de servidores privados. Confira antes de compartilhar.",

		Confirm:   func(path, size string) string { return fmt.Sprintf("Salvar %s em %s?", size, path) },
		Done:      func(path string) string { return "Salvo em " + path },
		Cancelled: "Exportação cancelada.",
		ConfirmImport: func(instance, size string) string {
			return fmt.Sprintf("Criar '%s' com %s?", instance, size)
		},
		ImportProgress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Importando (%d%%): %s", percent, name)
		},
		Progress: func(name string, _, _, percent int) string {
			return fmt.Sprintf("Exportando (%d%%): %s", percent, name)
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instâncias",
		Addons:    "Addons",
		Settings:  "Configurações",
		Help:      "Ajuda",
		Quit:      "Sair",

		HomeHints:      "↑↓ escolhe · enter abre · q sai",
		InstancesHints: "enter abre · a ativa · n nova",
		WindowHints:    "enter confirma · esc volta",
		AreaHints:      "tab muda de área · enter confirma · esc volta",
		DialogHints:    "tab avança · enter confirma · esc cancela",
		TipHint:        " · i explica",

		Idle:       "Nenhuma instância ativa",
		DeleteMine: "Apagar os meus",
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Estes arquivos seus serão apagados para sempre, e desativar não traz de volta:\n\n%s\n\nAtivar '%s' mesmo assim?", strings.Join(paths, "\n"), name)
		},
		Browse: "Procurar…",
		TooSmall: func(neededWidth, neededHeight, width, height int) string {
			return fmt.Sprintf("Aumente o terminal.\nO Elo precisa de %d×%d, e este tem %d×%d.", neededWidth, neededHeight, width, height)
		},
		Playing: func(name string) string {
			return "● " + name + " está ativa"
		},
		Attention: func(name string) string {
			return "▲ Problema em " + name + ": veja Configurações"
		},

		Working:     "Trabalhando… não feche o Elo.",
		Downloading: "Baixando",
		Cancelled:   "Cancelado",
		HelpText: `Cada instância tem seus mods, configurações e mundos.
Ative uma e abra o Minecraft no launcher de sempre.
Desative para ter seus arquivos de volta.

Teclado
tab e shift+tab mudam de área
esc volta · x fecha · t tema
i explica o que está escolhido, quando há um "i" na barra de título
- minimiza · + maximiza
shift+setas movem · ctrl+setas redimensionam

Mouse
Arraste a barra de título, as bordas e a rolagem.
Clique duas vezes para abrir um item.`,
		Done:    "Pronto!",
		Problem: "Não deu certo",

		Activate:       "Ativar",
		Create:         "Nova instância",
		Open:           "Abrir",
		Import:         "Importar arquivo",
		RemoveInstance: "Remover instância",
		Deactivate:     "Desativar",
		Remove:         "Remover",
		Cancel:         "Cancelar",
		Accept:         "OK",
		Save:           "Salvar",

		RestoreOriginals: "Devolver meus arquivos",
		Activated: func(name string) string {
			return name + " está ativa. Agora é só abrir o Minecraft no seu launcher."
		},

		Active:             "Ativa",
		Inactive:           "Inativa",
		SituationLabel:     "Situação",
		VersionLabel:       "Minecraft",
		LoaderLabel:        "Loader",
		ModsLabel:          "Mods",
		ResourcePacksLabel: "Resource packs",
		ShadersLabel:       "Shaders",
		WorldsLabel:        "Mundos",

		NewInstance:  "Nova instância",
		NameField:    "Nome",
		VersionField: "Versão do Minecraft",
		LoaderField:  "Loader de mods",

		GameSettingsField: "Ajustes do jogo",
		CurrentSettings:   "Os que eu uso agora",
		DefaultSettings:   "O padrão do jogo",

		Library:      func(count int) string { return fmt.Sprintf("Suas instâncias (%d)", count) },
		FindModpack:  "Buscar modpack",
		EmptyLibrary: "Você ainda não tem instâncias.\n\nCopie o Minecraft que você já tem, crie uma vazia ou busque um modpack pronto.",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover a instância '%s' para sempre?\n\nOs mods, as configurações e os mundos dela serão apagados.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("A instância '%s' está em uso.\n\nDesativar, trazer seus arquivos de volta e remover para sempre? Os mods, as configurações e os mundos dela serão apagados.", name)
		},
	},
	Tips: TipMessages{
		Activate:       "O Minecraft passa a usar os mods, mundos e configurações desta instância. Os seus ficam guardados e voltam quando você desativar.\n\nDepois é só abrir o jogo no launcher de sempre.",
		Deactivate:     "Seus arquivos voltam para o Minecraft. A instância continua com tudo o que tem.",
		Import:         "Usa um arquivo do seu computador: um modpack .mrpack ou uma instância que o Elo exportou como .elo.",
		AddModpackFile: "Junta o que há em um arquivo .mrpack a esta instância. Os dois precisam ter a mesma versão e o mesmo loader.",
		ChangeVersion:  "Leva a instância para outra versão do Minecraft e, se você quiser, atualiza os addons junto.\n\nO Elo não instala o Minecraft: escolha a mesma versão no seu launcher.",
		CleanUp:        "Alguns mods trazem outros de que precisam. Isto remove os que ninguém usa mais. O que você instalou fica.",
		ImageFile:      "PNG, JPEG ou WebP. Dá para arrastar o arquivo até o terminal.",
		AddonStates:    "Gerenciado: instalado pelo Elo, que sabe a versão e do que ele precisa.\n\nExterno: você colocou o arquivo ali. Escolha Gerenciar e o Elo cuida dele, sem tirar do lugar.\n\nModificado: o arquivo mudou depois de instalado.\n\nAusente: o arquivo sumiu, mas dá para baixar de novo.",
		NewInstance:    "Cria uma instância só para este modpack, com a versão e o loader certos.",
		AddHere:        "Junta o modpack à instância escolhida, com o que ela já tem.",
		StatusTable:    "Link: a instância de onde a pasta vem.\n\nOriginal: o que aconteceu com a pasta que você tinha.\n\nEstado: se ela está como o Elo deixou.",
		Files:          "O que existe no seu Minecraft além de mods, mundos e das outras pastas de sempre.\n\nSeparado: cada instância tem o seu. A que não tem nenhum começa com uma cópia do que você tinha antes do Elo.\n\nCompartilhado: todas as instâncias usam o que está no seu Minecraft.\n\nA mudança vale a partir da próxima vez que você ativar uma instância.",
		GameSettings:   "Teclas, vídeo e as outras escolhas do options.txt. Depois disso, cada instância guarda as suas.",
		FromMinecraft:  "Cria uma instância com os mods, mundos e ajustes que você usa agora.\n\nEles são só copiados: seu Minecraft fica como está.",
		Unknown:        "Algo no seu Minecraft que o Elo não sabe se é da instância. Você vê a lista antes da cópia.\n\nPara escolher um por um, use Configurações, Arquivos.",
		Duplicate:      "Cria outra instância com tudo o que esta tem, inclusive os mundos. É bom para testar algo novo sem risco.",
		Export:         "Salva a instância em um arquivo só. O completo é para você, e o modpack é para outras pessoas.",
		ExportPath:     "A pasta precisa existir, e nenhum arquivo é sobrescrito.",
		LoaderVersion:  "Quem usar o modpack vai precisar dela. Seu launcher mostra, como 0.16.5 no Fabric.",
		Worlds:         "Outras pessoas receberiam os seus mundos.",
		Personal:       "Suas teclas e ajustes de vídeo, a lista de servidores e os mapas dos mundos que você visitou.",
		Name:           "Letras sem acento, números, _ e -.",
		Version:        "A mesma que você escolhe no launcher, como 1.21.1.",
		Loader:         "É o que faz os mods funcionarem. O Elo não instala: faça isso no seu launcher. Para jogar sem mods, use vanilla.",
		PackFile:       "Dá para arrastar o arquivo até o terminal.",
		Platform:       "O mod que mostra os shaders. O Iris funciona com Fabric, Quilt e NeoForge. O OptiFine é uma opção mais antiga.",
		Policy:         "Addons feitos para uma versão quase nunca funcionam em outra.",
		MinecraftPath:  "Onde o seu launcher guarda o jogo.",
	},
	Guide: GuideMessages{
		Title:            "Guia inicial",
		Terminal:         "Terminal do atalho",
		TerminalPurpose:  "O atalho do Elo no menu do sistema abre este aqui.",
		Minecraft:        "Onde fica o seu Minecraft?",
		MinecraftPurpose: "Nada muda lá até você ativar uma instância.",
		Next:             "Avançar",
		Back:             "Voltar",
		Skip:             "Usar sugestões",
		Finish:           "Concluir",
		Saved:            "Suas escolhas foram salvas.",
	},
	Settings: SettingsMessages{
		Appearance: "Aparência",
		Files:      "Arquivos",
		Minecraft:  "Minecraft",
		About:      "Sobre",

		Theme:             "Tema",
		ThemePurpose:      "Cores e paisagem",
		Language:          "Idioma",
		LanguagePurpose:   "Vale aqui e nos comandos",
		SystemLanguage:    "Igual ao sistema",
		Animations:        "Animações",
		AnimationsPurpose: "Janelas e nuvens que se movem",
		Icons:             "Ícones",
		IconsPurpose:      "Imagens dos addons e das instâncias",
		On:                "Ligado",
		Off:               "Desligado",

		ChangeDirectory:  "Trocar pasta",
		DirectoryField:   "Pasta .minecraft",
		DirectoryChanged: func(path string) string { return "Agora o Elo usa " + path },

		Separate:         "Separado",
		SeparatePurpose:  "Cada instância tem o seu",
		Shared:           "Compartilhado",
		SharedPurpose:    "Todas as instâncias usam o mesmo",
		NotChosen:        "Sem escolha",
		NotChosenPurpose: "O Elo não conhece. Por enquanto, todas as instâncias usam o mesmo",

		VersionLabel: "Versão",
		DataLabel:    "Seus dados",
		ProjectLabel: "Projeto",
		AboutText:    "O Elo não é um launcher. Ele cuida dos mods, mundos e configurações, e você joga no launcher que já usa.",
	},
	Workshop: WorkshopMessages{
		About:    "Instância",
		Actions:  "Ações",
		Selected: "Detalhes",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "Nada por aqui ainda. Escolha Adicionar addons para começar.",

		AddAddons:      "Adicionar addons",
		AddModpackFile: "Usar arquivo .mrpack",
		ChangeVersion:  "Mudar versão",
		CleanUp:        "Remover addons sem uso",
		ChangeIcon:     "Mudar ícone",
		AnotherImage:   "Escolher outra imagem",
		DefaultIcon:    "Voltar ao ícone padrão",
		ImageField:     "Caminho da imagem",
		Adopt:          "Gerenciar",
		DownloadAgain:  "Baixar de novo",
		Continue:       "Continuar",

		FileLabel:   "Arquivo",
		AddedByHand: "Você colocou este arquivo. O Elo ainda não cuida dele.",
		ChosenByYou: "Você instalou.",
		NotNeeded:   "Veio com outro addon e ninguém usa mais.",
		NeededBy:    func(names string) string { return "Usado por " + names },

		ConfirmAdoption: "Deixar o Elo cuidar deste arquivo? Ele continua no mesmo lugar.",
		ModifiedWarning: "Este arquivo mudou depois de instalado. O Elo não consegue recuperar as mudanças.",
		OnlyCopyWarning: "O Elo não consegue baixar este arquivo de novo.",

		PathField:        "Caminho do arquivo .mrpack",
		ImportField:      "Caminho do arquivo .mrpack ou .elo",
		NewVersionField:  "Nova versão do Minecraft",
		PolicyField:      "E os addons?",
		MigrateAddons:    "Atualizar os que funcionam",
		MigrateAndRemove: "Atualizar e remover os outros",
		KeepAddons:       "Deixar como estão",
	},
	Browser: BrowserMessages{
		Search:        "Buscar",
		Kind:          "Tipo",
		Target:        "Instalar em",
		PlatformField: "Mod de shaders",

		Mods:          "Mods",
		ResourcePacks: "Resource packs",
		Shaders:       "Shaders",
		Modpacks:      "Modpacks",
		Mod:           "Mod",
		ResourcePack:  "Resource pack",
		Shader:        "Shader",
		AnyVersion:    "Escolher…",

		Results:      func(shown, total int) string { return fmt.Sprintf("Resultados (%d de %d)", shown, total) },
		Searching:    "Buscando…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "Para instalar, escolha uma instância em \"Instalar em\", ali em cima.",

		Install:          "Instalar",
		NewInstance:      "Criar instância",
		AddHere:          "Juntar à instância",
		ConfirmInstall:   func(instance string) string { return "Instalar em " + instance + "?" },
		Installed:        func(name, instance string) string { return name + " foi instalado em " + instance + "." },
		AlreadyInstalled: "Já instalado",
		InPlace: func(kind, name, version, instance string) string {
			return fmt.Sprintf("O %s %s já está em %s, na versão %s. Nada foi baixado.", strings.ToLower(kind), name, instance, version)
		},
	},
	Errors: ErrorMessages{
		NotInstalled:      "Este Elo não veio do instalador, então não consegue se atualizar nem se desinstalar.",
		SystemUnsupported: "O instalador ainda não funciona neste sistema.",
		OccupiedPath: func(path string) string {
			return "O Elo não criou isto, então não vai substituir: " + path
		},
		TerminalNotFound: func(command string) string {
			return "Terminal não encontrado: " + command + ". Para escolher outro, rode o instalador de novo com --configure-shortcut."
		},
		InvalidVersion: func(text string) string {
			return "Versão inválida: " + text + ". Use uma versão como v0.7.0."
		},
		InvalidRepository: func(text string) string {
			return "Repositório inválido: " + text + ". Use o formato dono/nome."
		},
		ReleaseNotFound: func(version string) string {
			return "A versão " + version + " não existe."
		},
		CorruptRelease: func(file string) string {
			return "O download foi recusado porque não é igual ao que foi publicado: " + file
		},
		ReleasesFailed: func(cause string) string {
			return "Não foi possível acessar as versões do Elo: " + cause
		},
		UpdateFailed: func(cause string) string {
			return "A atualização não terminou, e a versão anterior continua em uso: " + cause
		},
		UnsafeHome: func(path string) string {
			return "O Elo não vai apagar esta pasta, porque ela tem mais do que os dados dele: " + path
		},
		DataInside: func(path string) string {
			return "Suas instâncias estão dentro da pasta de instalação e seriam apagadas junto: " + path + ". Mova-as antes, ou use --purge."
		},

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
		InvalidMinecraftVersion: "Versão do Minecraft inválida. Use uma como 1.21.4.",
		InvalidInstanceName:     "Nome de instância inválido: use apenas letras sem acento, números, '_' e '-'.",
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
		NotChoosable: func(path string) string {
			return "'" + path + "' não pode ser separado nem compartilhado. Rode 'elo files' para ver o que pode."
		},
		MinecraftInUse: func(instance string) string {
			return "Desative '" + instance + "' antes, para os seus arquivos voltarem ao Minecraft e poderem ser copiados."
		},
		NothingToCopy: func(path string) string {
			return "Não há mods, mundos nem ajustes para copiar em " + path + "."
		},
		VersionNeeded: "O Elo não descobriu qual versão você joga. Use --version e --loader.",
		FileExists:    func(path string) string { return path + " já existe. Escolha outro nome." },
		FolderMissing: func(path string) string { return "A pasta " + path + " não existe." },
		UnknownFormat: func(path string) string { return "O nome '" + path + "' precisa terminar com .elo ou .mrpack." },
		ExportOption:  "--pack-version e --loader-version servem só para arquivos .mrpack. Com um arquivo .elo, --include-worlds e --include-personal precisam de --share.",
		InvalidParcel: func(path string) string {
			return path + " está danificado ou não é uma instância exportada pelo Elo."
		},
		NewerParcel:      "Este arquivo foi feito por uma versão mais nova do Elo. Atualize o Elo e tente de novo.",
		PackNeedsVersion: "Um modpack precisa da versão do Minecraft. Use Mudar versão ou execute 'elo instances version'.",
		PackNeedsLoader: func(loader string) string {
			return "Diga a versão do " + loader + " que o modpack precisa. Seu launcher mostra."
		},
		PackWithoutLoader: func(loader string) string { return "O formato .mrpack não funciona com '" + loader + "'." },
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
		StillManaging: "Desative a instância antes, para seus arquivos voltarem para a pasta certa.",
		Busy:          "Outro comando do Elo está em execução. Espere ele terminar e tente de novo.",
		PartialReset:  "Restauração incompleta: todo o resto foi devolvido. Resolva os problemas acima e execute 'elo instances reset' de novo.",
		Incomplete: func(cause string) string {
			return cause + "\nA operação parou no meio, mas nenhum backup foi descartado. Execute o mesmo comando de novo para continuar, ou 'elo instances reset' para voltar atrás."
		},
		Inconsistent: "Algo mudou fora do Elo. A coluna ESTADO mostra onde.",

		InvalidAddonType: "Tipo inválido: use mod, modpack, resourcepack ou shader.",
		InvalidPlatform:  "--platform deve ser iris ou optifine.",
		InvalidLimit:     "--limit deve ficar entre 1 e 100.",
		InvalidAddonPath: "Use um arquivo que esteja direto em uma pasta de addons, como mods/exemplo.jar.",
		UnknownProvider: func(name string) string {
			return "Provedor indisponível: " + name
		},
		ProviderFailed: func(provider, cause string) string {
			return fmt.Sprintf("%s não respondeu como esperado. Confira sua conexão e tente de novo. %s", provider, cause)
		},
		ProjectNotFound: func(text string) string {
			return "Não encontrado no provedor: " + text
		},
		NoCompatibleRelease: func(name string) string {
			return name + " não tem versão compatível com esta instância."
		},
		ShaderPlatformNeeded: "Um shader exige --platform iris ou --platform optifine.",
		PlatformNotAllowed:   "--platform serve só para shaders.",
		UnsupportedAddonType: func(name, kind string) string {
			return fmt.Sprintf("O Elo ainda não consegue instalar '%s': o tipo dele é %s.", name, kind)
		},
		Collision: func(files []string) string {
			return "Outros arquivos têm os mesmos nomes e não serão sobrescritos. Mova-os para outro lugar e tente de novo:\n  " + strings.Join(files, "\n  ")
		},
		CorruptDownload: func(name string) string {
			return fmt.Sprintf("O download de '%s' não bateu com o arquivo anunciado pelo provedor e foi descartado. Tente de novo.", name)
		},
		AddonChanged: func(file string) string {
			return file + " mudou depois de ser conferido. Tente de novo."
		},
		AddonNotInstalled: func(text string) string {
			return "Addon não instalado: " + text
		},
		NotRegularFile: func(file string) string {
			return "Não há um arquivo comum em " + file + "."
		},
		AlreadyManaged: func(file string) string {
			return "O Elo já gerencia este arquivo: " + file
		},
		AddonModified: func(file string) string {
			return fmt.Sprintf("%s foi modificado depois de instalado. Para remover mesmo assim, use --file %s.", file, file)
		},
		InvalidRegistryEntry: func(key string) string {
			return "addons.conf tem um nome de arquivo inválido para " + key + "."
		},
		StillRequired: "Outros addons precisam dele. Use --force para remover mesmo assim.",
		AddonOrFile:   "Informe <id-or-slug> ou --file, e não os dois.",
		Crashed:       "A interface parou por causa de um defeito do Elo. Nada continua rodando. Conte pra gente, com o texto acima: https://github.com/3nderXP/elo/issues",
		Interrupted:   "Interrompido. Nada foi alterado.",

		FileNotFound: func(path string) string {
			return "Arquivo não encontrado: " + path
		},
		NotAnImage: func(path string) string {
			return "O Elo não consegue ler esta imagem. Use um arquivo PNG, JPEG ou WebP: " + path
		},
		ImageTooLarge: func(path string, side int) string {
			return fmt.Sprintf("A imagem é grande demais. O limite é de %d pixels de cada lado e 32 MiB: %s", side, path)
		},
		InvalidModpack: func(path string) string {
			return "Não é um arquivo .mrpack válido: " + path
		},
		InvalidModpackIndex: "O modpack tem um modrinth.index.json inválido ou não suportado.",
		UnsafeModpackPath: func(path string) string {
			return "O modpack foi recusado porque tem um caminho inseguro: " + path
		},
		UnsupportedModpackPath: func(path string) string {
			return "O modpack tem um arquivo em um lugar que o Elo não gerencia: " + path
		},
		UntrustedAddress: func(address string) string {
			return "O modpack foi recusado porque baixa de um endereço que o Modrinth não permite: " + address
		},
		NotAModpack: func(name string) string {
			return "Não é um modpack: " + name
		},
		IncompatibleModpack: func(required, instance, current string) string {
			return fmt.Sprintf("O modpack precisa de %s, mas a instância '%s' tem %s. Use uma instância vazia.", required, instance, current)
		},
		ProviderNotAllowed: "--provider não vale para um arquivo .mrpack local.",
		MigrateNeeded:      "--remove-incompatible exige --migrate.",
		MigrationFailed: func(backup string) string {
			return "A migração não terminou. Todos os arquivos movidos voltaram ao lugar, e uma cópia dos registros está em " + backup + "."
		},
	},
}
