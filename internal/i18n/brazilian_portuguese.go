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
			Details: `Cria uma instância a partir de um modpack do Modrinth: um arquivo .mrpack local ou um
projeto que o Elo baixa. Tudo é conferido antes de a instância aparecer.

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
		MinecraftPath:      "`caminho` da pasta .minecraft (obrigatório)",
		MinecraftVersion:   "`versão` do Minecraft",
		Loader:             "`loader` de mods, como fabric ou neoforge",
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
		Force:              "Remover mesmo que outros addons precisem dele",
		Migrate:            "Trocar os addons pelos da nova versão",
		RemoveIncompatible: "Com --migrate, mover também os addons incompatíveis para o backup",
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
			return fmt.Sprintf("Instalar '%s' e as dependências obrigatórias em '%s'?", addon, instance)
		},
		InstallCancelled: "Instalação cancelada.",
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
			return "Adotado: " + file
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
			return "Removido: " + name
		},
		OrphansKept: "As dependências foram mantidas; use --remove-orphans para remover as que nada mais usa.",
		NoOrphans:   "Nenhuma dependência órfã encontrada.",
		Orphans:     "Dependências órfãs:",
		ConfirmOrphans: func(count int) string {
			return fmt.Sprintf("Remover as dependências órfãs? Total: %d.", count)
		},
		OrphansRemoved: func(count int) string {
			return fmt.Sprintf("Dependências órfãs removidas: %d", count)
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
			return fmt.Sprintf("Instalar este modpack na instância '%s'?", instance)
		},
		Progress: func(name string, number, total, percent int) string {
			return fmt.Sprintf("Progresso do modpack: %d/%d (%d%%): %s", number, total, percent, name)
		},
		NotEmpty: func(instance string) string {
			return fmt.Sprintf("A instância '%s' não está vazia. Um modpack pode conflitar com o que ela tem; o recomendado é usar uma instância vazia.", instance)
		},
		Extras: func(paths []string) string {
			return "Ele também traz: " + strings.Join(paths, ", ") + ".\nOs seus ficam guardados e voltam quando você sair da instância."
		},
		Ignored: func(paths []string) string {
			return "Ficaram de fora, por serem do launcher: " + strings.Join(paths, ", ")
		},
		ServerFilesIgnored: "Os arquivos do modpack para servidores foram ignorados.",
		Installed: func(instance string) string {
			return "Modpack instalado na instância: " + instance
		},
		ActivateAgain: func(instance string) string {
			return fmt.Sprintf("O modpack trouxe arquivos novos. Para usá-los, ative a instância de novo: elo instances activate %s", instance)
		},
		LoaderNotInstalled: func(loader, minecraft string) string {
			return fmt.Sprintf("O Elo não instala o loader. No seu launcher, escolha %s para o Minecraft %s.", loader, minecraft)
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
		},
	},
	Interface: InterfaceMessages{
		Instances: "Instâncias",
		Addons:    "Addons",
		Status:    "Estado",
		Theme:     "Tema",
		Help:      "Ajuda",
		Quit:      "Sair",

		HomeHints:   "↑↓ escolher · enter abrir · i dica · ? ajuda · q sair",
		WindowHints: "setas escolher · enter confirmar · esc fechar · i dica",
		AreaHints:   "tab próxima área · enter confirmar · esc fechar · i dica",
		DialogHints: "tab próximo · enter confirmar · esc cancelar",

		Idle: "Nenhuma instância ativa",
		Playing: func(name string) string {
			return "● " + name + " está ativa"
		},
		Attention: func(name string) string {
			return "▲ " + name + ": algo está errado, veja Estado"
		},

		Working:     "Trabalhando… mantenha esta janela aberta.",
		Downloading: "Baixando",
		Cancelled:   "Cancelado",
		HelpText: `Cada instância tem seus próprios mods e mundos.
Ative uma e abra o Minecraft no launcher de sempre.
Desative para ter seus arquivos originais de volta.

tab próxima área ou janela · shift+tab volta
i dica · esc fechar · t tema
- minimizar · + maximizar · n nova instância
shift+setas movem · ctrl+setas redimensionam

Com o mouse, arraste a barra de título para mover
a janela e as bordas para redimensionar.`,
		Done:    "Pronto!",
		Problem: "Algo deu errado",

		Activate:       "Ativar",
		Create:         "Nova",
		Open:           "Abrir",
		Import:         "Importar",
		RemoveInstance: "Remover instância",
		Deactivate:     "Desativar",
		Remove:         "Remover",
		Cancel:         "Cancelar",
		Accept:         "OK",
		Save:           "Salvar",

		RestoreOriginals: "Devolver arquivos originais",
		Activated: func(name string) string {
			return name + " está ativa. Abra o Minecraft no launcher de sempre."
		},

		Active:             "Ativa",
		Inactive:           "Inativa",
		SituationLabel:     "Situação",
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
	Tips: TipMessages{
		Instances:      "Cada instância guarda seus mods, configurações e mundos separados das outras. Aqui você cria, abre e ativa.",
		Addons:         "Busque mods, resource packs, shaders e modpacks e instale em uma instância.",
		Status:         "Mostra se cada pasta do .minecraft vem da instância ativa ou é a sua original.",
		Theme:          "Troca as cores e a paisagem.",
		Activate:       "O jogo passa a usar as pastas desta instância. Suas pastas originais vão para um backup e voltam quando você desativar. Depois, abra o Minecraft no launcher de sempre.",
		Deactivate:     "Devolve suas pastas originais ao .minecraft. A instância continua com tudo o que tem.",
		Open:           "Mostra os dados, os addons e tudo o que dá para fazer com a instância.",
		Create:         "Cria uma instância vazia. A versão do Minecraft e o loader dizem ao Elo quais addons são compatíveis.",
		Import:         "Cria uma instância a partir de um arquivo .mrpack, o formato dos modpacks do Modrinth. Para buscar um modpack, use Addons.",
		RemoveInstance: "Apaga a instância com seus mods, configurações e mundos. Não dá para desfazer. O Elo pergunta antes.",
		AddAddons:      "Abre a busca só com o que é compatível com esta instância.",
		AddModpackFile: "Põe o conteúdo de um arquivo .mrpack nesta instância. A versão e o loader precisam ser os mesmos.",
		ChangeVersion:  "Troca a versão do Minecraft da instância e pode atualizar os addons junto. O Elo não instala o Minecraft: escolha a mesma versão no seu launcher.",
		CleanUp:        "Alguns mods trazem outros de que precisam. Isto remove os que nenhum addon usa mais. O que você mesmo adicionou fica.",
		AddonStates:    "Gerenciado: instalado pelo Elo, que sabe a versão e do que ele precisa.\n\nExterno: adicionado à mão. Gerenciar deixa o Elo cuidar do arquivo, sem mover.\n\nModificado: o arquivo mudou depois de instalado.\n\nAusente: o arquivo sumiu, mas dá para baixar de novo.",
		Search:         "Digite um nome e aperte enter. Vazio, mostra os mais populares.",
		Kind:           "Mods mudam o jogo e precisam de um loader. Resource packs mudam texturas e sons. Shaders mudam luz e sombras. Modpacks trazem vários mods já configurados.",
		Target:         "Escolha a instância que vai receber o addon. A busca mostra só o que funciona com a versão e o loader dela.",
		Install:        "Baixa o addon e o que ele precisa para funcionar. O Elo mostra a lista antes de começar.",
		NewInstance:    "Cria uma instância só para este modpack, com a versão e o loader certos.",
		AddHere:        "Põe o modpack na instância escolhida, junto com o que já existe nela.",
		StatusTable:    "Link: a instância de onde a pasta vem.\n\nOriginal: o que aconteceu com a pasta que você tinha antes.\n\nEstado: se está tudo como o Elo deixou.",
		Version:        "A mesma versão que você escolhe no launcher, como 1.21.1.",
		Loader:         "O programa que faz os mods funcionarem. O Elo não instala ele. Sem mods, escolha vanilla.",
		PackFile:       "Dá para arrastar o arquivo até o terminal.",
		Platform:       "O mod que mostra shaders. O Iris é para Fabric, Quilt e NeoForge. O OptiFine é uma alternativa mais antiga.",
		Policy:         "Addons feitos para uma versão muitas vezes não abrem em outra.",
		MinecraftPath:  "A pasta onde o seu launcher guarda o jogo.",
	},
	Workshop: WorkshopMessages{
		About:    "Instância",
		Actions:  "O que fazer",
		Selected: "Detalhes",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "Nenhum addon ainda.",

		AddAddons:      "Adicionar addons",
		AddModpackFile: "Adicionar .mrpack",
		ChangeVersion:  "Trocar versão",
		CleanUp:        "Remover addons sem uso",
		Adopt:          "Gerenciar",
		DownloadAgain:  "Baixar de novo",
		Continue:       "Continuar",

		FileLabel:   "Arquivo",
		SourceLabel: "Origem",
		ReasonLabel: "Motivo",
		AddedByHand: "Adicionado à mão. O Elo não o gerencia.",
		ChosenByYou: "Você adicionou.",
		NotNeeded:   "Dependência que nenhum addon usa mais.",
		NeededBy:    func(names string) string { return "Usado por " + names },

		ConfirmAdoption: "Deixar o Elo gerenciar este arquivo? Ele continua onde está.",
		ModifiedWarning: "Este arquivo foi modificado. O Elo não consegue recuperar suas mudanças.",
		OnlyCopyWarning: "O Elo não consegue baixar este arquivo de novo.",

		PathField:        "Caminho do arquivo .mrpack",
		NewVersionField:  "Nova versão do Minecraft",
		PolicyField:      "Addons (←→ para trocar)",
		MigrateAddons:    "Atualizar os compatíveis",
		MigrateAndRemove: "Atualizar e remover os outros",
		KeepAddons:       "Deixar como estão",
	},
	Browser: BrowserMessages{
		Search:        "Buscar",
		Kind:          "Tipo",
		Target:        "Compatível com",
		PlatformField: "Mod de shaders (←→ para trocar)",

		Mods:          "Mods",
		ResourcePacks: "Resource packs",
		Shaders:       "Shaders",
		Modpacks:      "Modpacks",
		AnyVersion:    "Qualquer versão",

		Results:      func(shown, total int) string { return fmt.Sprintf("Resultados (%d de %d)", shown, total) },
		Searching:    "Buscando…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "Para instalar, escolha uma instância em Compatível com.",

		Install:        "Instalar",
		NewInstance:    "Nova instância",
		AddHere:        "Pôr na instância",
		ConfirmInstall: func(instance string) string { return "Instalar em " + instance + "?" },
		Installed:      func(name, instance string) string { return name + " foi instalado em " + instance + "." },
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
		Interrupted:   "Interrompido. Nada foi alterado.",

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
