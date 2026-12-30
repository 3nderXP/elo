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
			Summary: "Escolhe a pasta .minecraft que o Elo usa",
			Details: `Prepara o Elo para usar uma pasta .minecraft que já existe. Nenhum arquivo é movido.

Ainda sem o Minecraft, --without-minecraft deixa você criar, importar e preparar instâncias.
Depois, --minecraft-path diz onde está o jogo.`,
		},
		Instances: CommandHelp{
			Summary: "Cria, ativa, lista, desativa ou remove instâncias",
			Details: "Cria, ativa, lista, desativa ou remove instâncias.",
		},
		CreateInstance: CommandHelp{
			Summary: "Cria uma instância vazia",
			Details: `Cria uma instância vazia. O nome aceita letras sem acento, números, "_" e "-".
Sem as opções, a versão fica "unknown" e o loader fica "vanilla".

O Elo registra a versão e o loader. O Jogar instala o Fabric, o Quilt, o Forge e o NeoForge quando
o launcher não tem. O jogo é instalado pelo launcher.`,
		},
		ListInstances: CommandHelp{
			Summary: "Lista as instâncias",
			Details: "Lista as instâncias com versão, loader e qual está ativa.",
		},
		Unlock: CommandHelp{
			Summary: "Abre algo exclusivo com um código secreto",
			Details: `Usa a internet só uma vez. O que o código abre fica neste computador.`,
		},
		Update: CommandHelp{
			Summary: "Atualiza o Elo",
			Details: `Instala a versão mais nova, ou a de --version. É uma estável, a não ser que você tenha ligado as versões
de teste em Ajustes, Sistema. Se algo falhar, a versão atual continua em uso.`,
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
			Details: `Abre o Elo no terminal escolhido para o atalho. Quem usa é o atalho.`,
		},
		Shortcut: CommandHelp{
			Summary: "Escolhe o terminal que o atalho abre",
			Details: `O Elo roda dentro de um terminal, e o atalho no menu do sistema abre um.
Sem subcomando, mostra qual é.`,
		},
		ListTerminals: CommandHelp{
			Summary: "Lista os terminais que o Elo encontrou",
			Details: "Lista os terminais que o Elo encontrou. O do atalho aparece com um asterisco.",
		},
		SetTerminal: CommandHelp{
			Summary: "Faz o atalho abrir outro terminal",
			Details: `Aceita o nome de um terminal, o comando dele ou o caminho do programa.

Quando o Elo não conhece o terminal, ele abre janelas de teste para descobrir como usar.
Você também pode escrever o comando completo, entre aspas e com {cmd} no lugar do programa
a executar.`,
		},
		TestTerminal: CommandHelp{
			Summary: "Abre uma janela de teste no terminal do atalho",
			Details: `Abre uma janela pequena no terminal do atalho e pergunta se funcionou. Se não funcionou, o
Elo tenta os outros jeitos que os terminais usam e guarda o que der certo.`,
		},
		RemoveShortcut: CommandHelp{
			Summary: "Remove o atalho do menu do sistema",
			Details: `Remove o atalho do menu do sistema. O Elo continua abrindo quando você digita elo. Para ter
o atalho de volta, use "elo shortcut set".`,
		},
		Look: CommandHelp{
			Summary: "Busca uma versão nova do Elo",
			Details: `Pergunta ao GitHub qual é a versão mais nova do Elo e não mostra nada. Quem usa são os outros comandos.`,
		},
		InstanceIcon: CommandHelp{
			Summary: "Escolhe a imagem de uma instância",
			Details: `Usa uma imagem do computador como ícone de uma instância. O Elo guarda uma cópia, então
o arquivo original pode ser movido ou apagado. Aceita PNG, JPEG, WebP e GIF.`,
		},
		RemoveInstance: CommandHelp{
			Summary: "Apaga uma instância para sempre",
			Details: `Apaga para sempre uma instância e tudo que há nela, inclusive os mundos.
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
           Use --share para mandar a amigos
  .mrpack  um modpack para outras pessoas, que a maioria dos launchers abre

O que vai para outras pessoas leva seus ajustes do jogo, como as teclas, o vídeo e a ordem
dos resource packs, para abrir pronto para jogar. Seus mundos, sua lista de servidores e
seus mapas ficam de fora, a não ser que você inclua.

O Elo mostra antes o que vai no arquivo e nunca sobrescreve outro.`,
		},
		ActivateInstance: CommandHelp{
			Summary: "Ativa uma instância ou troca para ela",
			Details: `Ativa uma instância ou troca a atual por ela. O modo backup guarda as pastas
originais e é o padrão. O modo replace apaga para sempre as pastas reais que
encontrar, depois de confirmar.

Se o Elo for interrompido, execute o mesmo comando de novo para continuar.`,
		},
		PlayInstance: CommandHelp{
			Summary: "Ativa uma instância e inicia o jogo pelo seu launcher",
			Details: `Ativa uma instância, ou troca para ela, e inicia o jogo pelo seu launcher. O Elo
pergunta qual launcher usar quando encontra mais de um, e lembra da resposta.

Legacy Launcher, Prism Launcher, PolyMC, MultiMC e ATLauncher iniciam o jogo sozinhos
quando já têm a versão da instância. Nos outros casos, o Elo abre o launcher, diz o que
escolher, e quem inicia o jogo é você.

Quando o launcher não tem o loader da instância, o Elo pergunta e instala.
Launchers com uma pasta para cada perfil, como o Prism Launcher, instalam por conta própria.`,
		},
		ResetInstances: CommandHelp{
			Summary: "Desativa a instância e devolve as pastas originais",
			Details: `Remove os links criados pelo Elo e devolve as pastas originais guardadas.
O que o modo replace apagou não pode ser recuperado.`,
		},
		Status: CommandHelp{
			Summary: "Mostra de onde vem cada pasta do Minecraft",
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
			Summary: "Buscar, instalar e cuidar dos addons de uma instância",
			Details: `Busca, instala e cuida dos mods, resource packs e shaders de uma instância.`,
		},
		SearchAddons: CommandHelp{
			Summary: "Buscar projetos públicos",
			Details: `Busca projetos públicos. Tipos: mod, modpack, resourcepack, shader. Os modpacks do
Feed The Beast ficam em --provider ftb.

A instância filtra pela versão do Minecraft e, quando o tipo é mod, também pelo
loader. Sem --instance, vale a instância ativa.`,
		},
		InstallAddon: CommandHelp{
			Summary: "Instalar um addon e o que ele precisa",
			Details: `Instala um addon compatível e os addons que ele exige. O plano aparece antes de
qualquer mudança. Arquivos existentes nunca são sobrescritos, e um arquivo que já
é o certo é reaproveitado. O Elo lê os requisitos dentro de cada mod e avisa quando
algo não funcionaria.

Um shader exige --platform iris ou --platform optifine.`,
		},
		ListAddons: CommandHelp{
			Summary: "Listar os addons de uma instância",
			Details: `Lista os addons de uma instância. O estado é instalado, alterado, faltando,
manual, que é um arquivo que você colocou, ou desligado, que o jogo não abre. "desligado na
26.4" é o que não funciona na 26.4, e volta em uma versão em que funcione. Um addon travado
não muda de versão.`,
		},
		AdoptAddon: CommandHelp{
			Summary: "Deixar o Elo cuidar de um arquivo que você colocou",
			Details: `O Elo passa a cuidar dos arquivos que você colocou, para poder atualizar. Sem um
caminho, ele procura todos no Modrinth. Só o hash de cada arquivo é enviado.

Com um caminho, é um arquivo que está direto em mods, resourcepacks ou shaderpacks, mesmo
que o Modrinth não o tenha. Nada é movido nem copiado.`,
		},
		RemoveAddon: CommandHelp{
			Summary: "Remover um addon de uma instância",
			Details: `Remove um addon e as dependências de que nada mais precisa. O que você mesmo instalou
sempre fica. --keep-dependencies remove só o addon, e --file remove um arquivo exato, mesmo
que seja externo ou modificado.

Quando outros addons precisam dele, o Elo mostra quais e pergunta de novo. --yes
não aceita essa pergunta; --force aceita, e os outros addons podem parar de
funcionar.`,
		},
		UpdateAddons: CommandHelp{
			Summary: "Ver e instalar versões novas dos addons",
			Details: `Sem um addon, lista as versões novas e o que cada uma significa: segura, muda outros ou
quebra outro addon. Com addons, ou com --all, instala.

--all deixa de fora o que quebraria algo. Os addons de um modpack esperam a próxima versão
dele, a não ser com --include-modpack. Addons travados e arquivos que você alterou ficam.

Seus ajustes, controles e mundos não são redefinidos. Os ajustes de cada mod que muda são
copiados antes, e 'elo addons undo' volta atrás.`,
		},
		PinAddon: CommandHelp{
			Summary: "Travar um addon na versão atual",
			Details: `Trava um addon na versão atual. Nenhuma atualização mexe nele, nem a do modpack.`,
		},
		UnpinAddon: CommandHelp{
			Summary: "Destravar um addon para atualizar de novo",
			Details: `Destrava um addon para atualizar de novo.`,
		},
		DisableAddon: CommandHelp{
			Summary: "Desligar addons sem remover",
			Details: `Os arquivos ficam na instância com .disabled no fim do nome, e o jogo não os abre. O que não
funciona sem eles desliga junto. Os ajustes ficam.

Um mundo aberto sem um mod pode perder os blocos e itens dele.

--file desliga um arquivo exato, mesmo um de que o Elo não cuida. 'elo addons undo' volta
atrás.`,
		},
		EnableAddon: CommandHelp{
			Summary: "Ligar addons que estão desligados",
			Details: `Liga addons que estão desligados, e o que eles precisam. Um que não funcionava na versão do
Minecraft da instância é atualizado, quando já existe uma versão para ela.

Quando algo ainda não funcionaria, o Elo mostra o que é e pergunta de novo. --yes não aceita
essa pergunta; --force aceita.`,
		},
		CheckAddons: CommandHelp{
			Summary: "Procurar o que pode impedir o jogo de abrir",
			Details: `Procura dependências que faltam, mods incompatíveis ou repetidos, mods de outro loader ou
versão, e arquivos danificados, ausentes ou alterados. Cada problema vem com o que resolve.
Funciona sem internet e só lê arquivos.

O comando falha quando encontra um problema.`,
		},
		UndoChange: CommandHelp{
			Summary: "Desfazer a última mudança nos addons",
			Details: `Volta para antes da última mudança: uma instalação, uma atualização, uma remoção, outra
versão do Minecraft ou outra versão do modpack. Repita para voltar mais.

O que mudou depois não se perde: o arquivo fica ao lado do antigo, com .previous no fim do
nome.`,
		},
		ListChanges: CommandHelp{
			Summary: "Listar as mudanças que dá para desfazer",
			Details: `Lista as mudanças que dá para desfazer e quanto cada uma ocupa no disco. O Elo guarda as
últimas cinco de cada instância.`,
		},
		Channel: CommandHelp{
			Summary: "Mostrar ou escolher quais versões o Elo oferece",
			Details: `Mostra ou escolhe quais versões o Elo oferece: release, beta ou alpha. Uma menos pronta
inclui as anteriores. Um addon que só tem beta continua sendo oferecido.`,
		},
		UpdateModpack: CommandHelp{
			Summary: "Atualizar o modpack de uma instância",
			Details: `Troca o modpack pela versão mais nova para o mesmo Minecraft, pela versão de --pack-version
ou por um arquivo .mrpack.

O que você adicionou, removeu ou alterou continua assim. Quando você e o modpack mudaram os
mesmos ajustes, os seus ficam e o Elo mostra quais são; com --replace-changed, valem os do
modpack. Mundos, escolhas do options.txt e a lista de servidores ficam. 'elo addons undo' volta
atrás.`,
		},
		Provider: CommandHelp{
			Summary: "Mostrar ou trocar o provedor preferido",
			Details: `Mostra, lista ou troca o provedor usado para buscar e instalar addons. A opção --provider
escolhe outro em um comando só.`,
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
			Details: `Cria uma instância a partir de um modpack, que é um arquivo .mrpack local ou um projeto que
o Elo baixa, ou de um arquivo .elo que o Elo exportou. Tudo é conferido antes de a instância
aparecer. Os projetos vêm do Modrinth, ou do Feed The Beast com --provider ftb.

O Elo registra o loader do modpack. O Jogar instala quando o launcher não tem.`,
		},
		ChangeVersion: CommandHelp{
			Summary: "Trocar a versão do Minecraft de uma instância",
			Details: `Troca a versão do Minecraft de uma instância. Antes, o Elo mostra o que a troca
significa para cada addon.

Com --migrate, os addons são trocados pelos da nova versão. Os que não funcionam nela são
desligados, e voltam sozinhos em uma versão em que funcionem. 'elo addons undo' volta
atrás.

Sem --migrate, só a versão registrada muda. O conteúdo de um arquivo modificado nunca é
tocado.`,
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
		WithoutMinecraft:   "começa sem o jogo, e a pasta dele fica para depois",
		MinecraftPath:      "`caminho` da pasta .minecraft (sem ele, abre o guia de configuração)",
		MinecraftVersion:   "`versão` do Minecraft",
		Loader:             "`loader` de mods, como fabric ou neoforge",
		DefaultSettings:    "começa com os ajustes padrão do jogo, em vez de uma cópia dos seus",
		IncludeUnknown:     "copia também os arquivos que o Elo não conhece",
		PackVersion:        "`versão` do modpack (padrão 1.0.0)",
		LoaderVersion:      "`versão` do loader, quando o Elo não souber",
		Share:              "cria um arquivo .elo para amigos, pronto para jogar, sem seus mundos, servidores e mapas",
		IncludeWorlds:      "inclui os mundos no que você compartilha",
		IncludePersonal:    "inclui sua lista de servidores e seus mapas no que você compartilha",
		WithoutSettings:    "deixa suas teclas, o vídeo e os outros ajustes do jogo fora do que você compartilha",
		Mode:               "o que fazer com as pastas que já existem: backup ou replace",
		ResetFirst:         "Antes de remover, devolve as pastas originais se a instância estiver ativa",
		AddonType:          "`tipo` do addon: mod, modpack, resourcepack ou shader",
		Instance:           "`nome` da instância",
		Provider:           "`provedor` do addon",
		Limit:              "`quantidade` de resultados, de 1 a 100",
		Platform:           "`plataforma` do shader: iris ou optifine",
		DryRun:             "Mostrar o plano sem mudar nada",
		File:               "`caminho` relativo do arquivo, como mods/exemplo.jar",
		KeepDependencies:   "Remover só o addon e manter o que ele usava",
		AllAddons:          "Atualizar tudo que funciona junto",
		IncludeModpack:     "Com --all, atualizar também os addons do modpack",
		Channel:            "Aceitar versões até este `canal`: release, beta ou alpha",
		Changelog:          "Mostrar as novidades de cada versão",
		AcceptProblems:     "Continuar mesmo que algo possa parar de funcionar",
		OtherPackVersion:   "Versão `x.y` do modpack, em vez da mais nova",
		ReplaceChanged:     "Usar os arquivos do modpack onde você e ele mudaram",
		RemoveIcon:         "Voltar ao ícone padrão",
		Force:              "Remover mesmo que outros addons precisem dele",
		Migrate:            "Trocar os addons pelos da nova versão",
		RemoveIncompatible: "Com --migrate, remover os addons incompatíveis em vez de desligar",
		ReleaseVersion:     "`versão` exata, como v0.7.0",
		Purge:              "Apagar também todas as instâncias, para sempre",
		InstallFolder:      "`pasta` onde o Elo é instalado",
		CommandFolder:      "`pasta` do comando elo",
		Repository:         "`repositório` do GitHub com as versões",
		InstalledVersion:   "`versão` que está sendo instalada",
		Terminal:           "`comando` do terminal que o atalho abre",
		ConfigureShortcut:  "Escolher de novo o terminal do atalho",
		NoShortcut:         "Não criar atalho",
		Launcher:           "`launcher` para abrir e lembrar: um comando, um arquivo ou o nome dele no menu",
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
	Shortcut: ShortcutMessages{
		Title: "Atalho",
		Opens: func(terminal string) string { return "O atalho abre o Elo no " + terminal + "." },
		OpensOnly: func(terminal string) string {
			return "O atalho abre o " + terminal + ". Lá, digite elo para abrir o Elo."
		},
		None:      "Não há atalho. O Elo abre quando você digita elo em um terminal.",
		NoneFound: "O Elo não encontrou nenhum terminal neste computador.",
		Removed:   "O atalho foi removido. O Elo continua abrindo quando você digita elo em um terminal.",
		Lost: func(terminal string) string {
			return "O terminal do atalho não está mais instalado: " + terminal + "."
		},
		HowToChoose:   "Para escolher outro, rode: elo shortcut set <terminal>",
		WhereToChoose: "Escolha outro em Ajustes, Sistema, Atalho.",
		HowToTest:     "Para conferir se ele abre, rode: elo shortcut test",

		Another:    "Outro terminal…",
		Test:       "Testar o atual",
		Field:      "Terminal",
		HowToWrite: "Escreva o comando que abre o terminal, como kitty, ou o caminho completo do programa.\n\nSe você sabe como ele executa um programa, escreva o comando completo, com {cmd} no lugar do programa:\nmyterm --run {cmd}\n\nO Elo abre uma janela pequena para testar.",
		Testing:    "Testando o terminal",
		TestingIn: func(terminal string) string {
			return "Abrindo uma janela de teste no " + terminal + ". Pode levar alguns segundos e abrir mais de uma janela."
		},
		InTheWindow: "Funcionou! Esta é a janela de teste do Elo.\n\nVolte ao Elo e diga que você viu esta mensagem.\nDepois, aperte Enter para fechar esta janela.",
		Question: func(terminal string) string {
			return "Uma janela do " + terminal + " abriu e disse que funcionou?"
		},
		QuestionOfElo: func(terminal string) string { return "O Elo abriu em uma nova janela do " + terminal + "?" },
		Works:         "Sim, funcionou",
		TryAnother:    "Não",
		ByHand: func(terminal string) string {
			return "O Elo não conseguiu se abrir no " + terminal + ". O atalho vai abrir só o terminal, e lá você digita elo.\n\nVocê pode escolher outro terminal ou escrever o comando completo dele com {cmd}."
		},
		Unproven: "O Elo não conhece este terminal, então ele pode não abrir.",
	},
	Program: ProgramMessages{
		ChooseTerminal:  "O Elo roda dentro de um terminal. Qual deve abrir quando você clicar no atalho do Elo?",
		ChoiceHint:      "Número (Enter para 1):",
		OtherTerminal:   "Outro terminal",
		TerminalCommand: "Comando do terminal, como kitty, ou caminho completo do programa:",
		WithoutShortcut: "Sem atalho: abrir digitando elo",
		Installed: func(version, command string) string {
			return "Elo " + version + " instalado. Para abrir: " + command
		},
		ShortcutCreated: func(path string) string {
			return "Atalho criado: " + path
		},
		ShortcutFailed: func(cause string) string {
			return "O Elo funciona, mas não deu para terminar o atalho: " + cause
		},
		NewTerminalNeeded: "Para usar o comando 'elo', abra um terminal novo.",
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
		HowToUpdate: func(version string) string {
			return "Saiu o Elo " + version + ". Para instalar, rode: elo update"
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
		WithoutMinecraft: "Elo pronto, por enquanto sem o Minecraft. Você já pode criar, importar e preparar instâncias. Quando tiver o jogo, escolha a pasta dele em Ajustes, Minecraft, ou execute 'elo init --minecraft-path <caminho>'.",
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
			return fmt.Sprintf("Apagar a instância '%s' para sempre?", name)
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
			return "O jogo não vai ver estes arquivos da instância, porque o Elo não consegue colocá-los no Minecraft:\n  " + strings.Join(paths, "\n  ")
		},

		Reset:          "Instância desativada. Seus arquivos voltaram para o Minecraft.",
		NothingToReset: "Nenhuma instância está ativa.",
		ConfirmReset:   "Desativar a instância e trazer seus arquivos de volta para o Minecraft?",
		ResetCancelled: "Nada mudou.",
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

		Managed:  "instalado",
		Modified: "alterado",
		Missing:  "faltando",
		External: "manual",

		Requested:  "addon",
		Dependency: "dependência",
		Download:   "baixar",
		Keep:       "já instalado",
		Reuse:      "já na pasta",
		Collide:    "nome já usado",
		Replace:    "atualizar",
		Pinned:     "travado",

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
			return fmt.Sprintf("Deixar o Elo cuidar de '%s'? O arquivo continua no mesmo lugar.", file)
		},
		AdoptionCancelled: "Nada mudou.",
		Adopted: func(file string) string {
			return "Agora o Elo cuida de " + file
		},
		Recognized: func(count int) string {
			return fmt.Sprintf("Arquivos identificados: %d", count)
		},
		NoneRecognized: "Não há arquivos para identificar.",
		ConfirmRecognized: func(count int) string {
			return fmt.Sprintf("Deixar o Elo cuidar destes arquivos, sem mover nada? Total: %d.", count)
		},
		NotRecognized: func(names []string) string {
			return "O Elo não descobriu de onde são estes, então eles ficam como estão:" + listed(names)
		},
		RepeatedFiles: func(files []string) string {
			return "O Elo já tem outra versão destes. Deixe só um arquivo de cada:" + listed(files)
		},
		RecognizedDone: func(count int) string {
			return fmt.Sprintf("Arquivos de que o Elo cuida agora: %d", count)
		},

		Dependents: func(name string) string {
			return fmt.Sprintf("Outros addons instalados precisam de '%s' e podem parar de funcionar:", name)
		},
		ConfirmDependents: "Remover mesmo que outros addons precisem dele?",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Remover o addon '%s'?", name)
		},
		RemovalCancelled: "Remoção cancelada.",
		Removed: func(name string) string {
			return name + " foi removido."
		},
		ConfirmRemovalOf: func(names []string) string { return "Remover " + strings.Join(names, ", ") + "?" },
		OnlyCopies: func(names []string) string {
			return "O Elo não consegue baixar estes arquivos de novo. Só dá para desfazer enquanto esta for uma das últimas mudanças:" + listed(names)
		},
		RemovedAll: func(names []string) string { return "Removidos: " + strings.Join(names, ", ") },
		RemovedTogether: func(names []string) string {
			return "Saíram junto: " + strings.Join(names, ", ")
		},
		AlsoLeave: func(names []string) string {
			return "Nada mais usa estes, então eles saem junto:" + listed(names)
		},
		StillUsed: func(name string, users []string) string {
			if len(users) == 0 {
				return name + " fica, porque foi você que instalou."
			}
			return fmt.Sprintf("%s fica, porque ainda é usado por %s.", name, few(users, "e mais %d"))
		},
		NoOrphans: "Está tudo em uso. Não há nada para remover.",
		Orphans:   "Addons que ninguém usa mais:",
		OrphansRemoved: func(count int) string {
			return fmt.Sprintf("Addons sem uso removidos: %d", count)
		},
		KeptOrphan: func(reason string) string {
			return "Dependência mantida. " + reason
		},
		MayNeed: func(names []string) string {
			return "Não dá para saber o que estes usam. Eles podem sentir falta de algo que sai:" + listed(names)
		},
		CanUndo: "'elo addons undo' volta atrás.",

		Preferred: func(provider string) string {
			return "Provedor preferido: " + provider
		},
		Providers:    "PROVEDORES DISPONÍVEIS",
		ModpacksOnly: func(provider string) string { return provider + " (só modpacks)" },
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
		Kept: func(names string) string {
			return "Você já tem estes, e eles continuam como estão: " + names + "."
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
			return fmt.Sprintf("A lista de arquivos do modpack mudou. Ative '%s' de novo para o jogo encontrá-los.", instance)
		},
		LoaderNotInstalled: func(loader, minecraft string) string {
			return fmt.Sprintf("Falta só o loader: no seu launcher, use %s com o Minecraft %s.", loader, minecraft)
		},
		LoaderWithPlay: func(loader string) string {
			return "Se seu launcher não tiver o " + loader + ", o Jogar instala ou diz o que fazer lá."
		},
	},
	Switch: SwitchMessages{
		TurnOff: "Desligar",
		TurnOn:  "Ligar",

		Off:      "desligado",
		OffFor:   func(version string) string { return "desligado na " + version },
		OffByYou: "Você desligou. Só volta quando você ligar.",
		WaitsForGame: func(version string) string {
			return "Não funciona no Minecraft " + version + ". Volta sozinho em uma versão em que funcione."
		},
		ActionOff: "desligar",
		ActionOn:  "ligar",

		ConfirmOff: func(names []string) string {
			if len(names) == 1 {
				return "Desligar " + names[0] + "? Ele continua na instância, mas o jogo não abre."
			}
			return "Desligar " + strings.Join(names, ", ") + "? Eles continuam na instância, mas o jogo não abre."
		},
		AlsoOff: func(names []string) string {
			return "Estes não funcionam sem isso, então desligam junto:" + listed(names)
		},
		WorldWarning: "Um mundo aberto sem um mod pode perder os blocos e itens dele.",
		TurnedOff:    func(names []string) string { return "Desligado: " + strings.Join(names, ", ") },
		AlreadyOff:   func(names []string) string { return "Já estava desligado: " + strings.Join(names, ", ") },

		Plan:      func(instance string) string { return "O que muda em " + instance + ":" },
		ConfirmOn: func(names []string) string { return "Ligar " + strings.Join(names, ", ") + "?" },
		Unsupported: func(names []string) string {
			return "Estes não têm versão para o seu Minecraft e podem impedir o jogo de abrir:" + listed(names)
		},
		TurnedOn:  func(names []string) string { return "Ligado: " + strings.Join(names, ", ") },
		AlreadyOn: func(names []string) string { return "Já estava ligado: " + strings.Join(names, ", ") },
		Cancelled: "Nada mudou.",
	},
	Migration: MigrationMessages{
		Upgrade:   "mais nova",
		Downgrade: "mais antiga",
		Change:    "diferente",

		Update:      "atualizar",
		Restore:     "restaurar",
		Add:         "baixar",
		Keep:        "manter",
		Unavailable: "sem versão",
		Blocked:     "falta outro",
		Unmanaged:   "sem origem",
		Modified:    "alterado",
		Collision:   "nome já usado",
		External:    "manual",
		TurnOn:      "ligar",
		Off:         "desligado",

		StateColumn:   "ESTADO",
		CurrentColumn: "ATUAL",
		TargetColumn:  "NOVA",
		Analysis:      "O que muda em cada addon:",

		AlreadyThere: func(version string) string {
			return "A instância já usa o Minecraft " + version + "."
		},
		Warning: func(relation, from, to string) string {
			return fmt.Sprintf("Versão %s do Minecraft: %s → %s. Os addons atuais podem ser incompatíveis e impedir o jogo de abrir ou estragar mundos.", relation, from, to)
		},
		ConfirmChange: func(instance, version string) string {
			return fmt.Sprintf("Mudar '%s' para o Minecraft %s e deixar os addons como estão?", instance, version)
		},
		ChangeCancelled: "Troca de versão cancelada.",
		OnlyVersionChanged: func(version string) string {
			return "Versão alterada para " + version + "; os arquivos dos addons continuam os mesmos."
		},
		ConfirmMigration: func(instance, version string) string {
			return fmt.Sprintf("Mudar '%s' para o Minecraft %s e atualizar os addons que têm versão para ele?", instance, version)
		},
		ConfirmMigrationAndRemoval: func(instance, version string) string {
			return fmt.Sprintf("Mudar '%s' para o Minecraft %s, atualizar os addons que têm versão para ele e remover os que não têm?", instance, version)
		},
		ConfirmMigrationTurningOff: func(instance, version string) string {
			return fmt.Sprintf("Mudar '%s' para o Minecraft %s, atualizar os addons que têm versão para ele e desligar os que não têm?", instance, version)
		},
		TurnsOff: func(names []string, version string) string {
			return "Estes não funcionam na " + version + ", então são desligados. Eles voltam sozinhos em uma versão em que funcionem:" + listed(names)
		},
		MigrationCancelled: "Nada mudou.",
		Migrated: func(version string) string {
			return "Versão da instância alterada para " + version + "."
		},
	},
	Updates: UpdateMessages{
		Searching: "Procurando versões novas...",
		Checking: func(name string, number, total, _ int) string {
			return fmt.Sprintf("Verificando %d de %d: %s", number, total, name)
		},
		Available: func(instance string, count int) string {
			return fmt.Sprintf("Versões novas para %s: %d", instance, count)
		},
		UpToDate: "Todos os addons estão atualizados.",

		CurrentColumn: "ATUAL",
		NewColumn:     "NOVA",
		ResultColumn:  "RESULTADO",
		Safe:          "segura",
		NeedsOthers:   "muda outros",
		Breaks:        "quebra algo",
		NotChecked:    "não conferida",

		With: func(name string, others []string) string {
			return name + " também muda: " + strings.Join(others, ", ")
		},
		Pinned: func(names []string) string {
			return "Com a versão travada, então ficam: " + strings.Join(names, ", ")
		},
		Modified: func(names []string) string {
			return "Alterados por você, então ficam: " + strings.Join(names, ", ")
		},
		Off: func(names []string) string {
			return "Desligados, então ficam: " + strings.Join(names, ", ")
		},
		TurnsOn: func(name string) string {
			return name + " está desligado, e esta versão funciona no seu Minecraft. Atualizar liga de novo."
		},
		LeftToPack: func(names []string) string {
			return "Vieram do modpack e esperam a próxima versão dele. Use --include-modpack para atualizar agora:" + listed(names)
		},
		LeftOut: func(names []string) string {
			return "Ficaram de fora, porque algo pararia de funcionar:" + listed(names)
		},
		Unverified: func(names []string) string {
			return "Estes arquivos não dizem do que precisam, então não deu para conferir:" + listed(names)
		},
		Suggestions: func(names []string) string {
			return "Combina com: " + strings.Join(names, ", ")
		},
		HowToUpdate: func(instance string) string {
			return fmt.Sprintf("'elo addons update %s --all' atualiza tudo que funciona junto.", instance)
		},
		NothingSafe: "Não há nada para atualizar sem quebrar algo.",
		WhatsNew: func(name, version string) string {
			return fmt.Sprintf("Novidades de %s %s:", name, version)
		},
		NoNews: "O autor não escreveu o que mudou.",
		Plan: func(instance string) string {
			return "Plano de atualização de " + instance + ":"
		},
		Confirm: func(count int, instance string) string {
			return fmt.Sprintf("Atualizar '%s'? Addons que mudam: %d.", instance, count)
		},
		Cancelled: "Atualização cancelada.",
		Updated: func(name, version string) string {
			return fmt.Sprintf("Atualizado: %s (%s)", name, version)
		},
		SettingsKept: "Seus ajustes continuam como estão.",
		PinnedNow: func(name, version string) string {
			return fmt.Sprintf("%s fica na versão %s.", name, version)
		},
		UnpinnedNow: func(name string) string {
			return name + " pode atualizar de novo."
		},

		Channel: func(name string) string {
			return "Versões que o Elo oferece: " + name
		},
		Stable: "Estáveis",
		Beta:   "Beta",
		Alpha:  "Alpha",

		PackPlan: func(modpack, from, to string) string {
			return fmt.Sprintf("%s: %s → %s", modpack, from, to)
		},
		PackUpToDate: func(modpack, version string) string {
			return fmt.Sprintf("%s já está na versão mais nova para este Minecraft: %s.", modpack, version)
		},
		PackAdded:    "Entram",
		PackReplaced: "Mudam",
		PackRemoved:  "Saem",
		PackStaysOut: "Você removeu, e continuam fora",
		PackTurnedOn: "Voltam a funcionar",
		PackSettings: func(count int) string {
			return fmt.Sprintf("ajustes e outros arquivos: %d", count)
		},
		PackUnknown:  "Não deu para obter a versão instalada e comparar. Todo arquivo diferente conta como seu e fica.",
		PackKeepsAll: "Você e o modpack mudaram estes. Ficam os seus:",
		PackReplaces: "Os arquivos que você alterou dão lugar aos do modpack.",
		PackGame: func(minecraft, loader string) string {
			return fmt.Sprintf("Esta versão é para o Minecraft %s com %s. Escolha isso no seu launcher também.", minecraft, loader)
		},
		PackConfirm: func(instance, version string) string {
			return fmt.Sprintf("Atualizar o modpack de '%s' para %s?", instance, version)
		},
		PackUpdated: func(modpack, version string) string {
			return fmt.Sprintf("%s atualizado para %s.", modpack, version)
		},
		PackHowToKeep: "Use --replace-changed para ficar com os do modpack.",
	},
	Problems: ProblemMessages{
		None: "Nenhum problema encontrado.",
		Title: func(count int) string {
			return fmt.Sprintf("Problemas encontrados: %d", count)
		},
		WouldHave: "Algo não funcionaria depois desta mudança:",

		Damaged: func(name string) string {
			return name + " está danificado e não abre."
		},
		WrongLoader: func(name string) string {
			return name + " é para outro loader de mods."
		},
		WrongGame: func(name, accepts string) string {
			return fmt.Sprintf("%s é para o Minecraft %s.", name, accepts)
		},
		Missing: func(name, needed, accepts string) string {
			return strings.TrimSpace(fmt.Sprintf("%s precisa de %s %s", name, needed, accepts)) + ", que não está instalado."
		},
		IsOff: func(name, needed, accepts string) string {
			return strings.TrimSpace(fmt.Sprintf("%s precisa de %s %s", name, needed, accepts)) + ", que está desligado."
		},
		WrongVersion: func(name, needed, accepts, found string) string {
			return fmt.Sprintf("%s precisa de %s %s, mas a versão instalada é %s.", name, needed, accepts, found)
		},
		Incompatible: func(name, other, found string) string {
			return fmt.Sprintf("%s não funciona com %s %s.", name, other, found)
		},
		Repeated: func(name, first, second string) string {
			return fmt.Sprintf("Dois arquivos têm o mesmo mod, %s. Deixe só um: %s ou %s.", name, first, second)
		},
		FileMissing: func(name string) string {
			return "O arquivo de " + name + " sumiu."
		},
		FileModified: func(name string) string {
			return "O arquivo de " + name + " não é mais o que o Elo instalou."
		},

		OrNewer:   func(version string) string { return version + " ou mais nova" },
		NewerThan: func(version string) string { return "mais nova que " + version },
		OrOlder:   func(version string) string { return version + " ou mais antiga" },
		OlderThan: func(version string) string { return "mais antiga que " + version },
		And:       " e ",

		Update:  func(name string) string { return "Atualize " + name + "." },
		Install: func(name string) string { return "Instale " + name + "." },
		Remove:  func(file string) string { return "Remova " + file + "." },
		Restore: func(name string) string { return "Instale " + name + " de novo." },
		TurnOn:  func(name string) string { return "Ligue " + name + "." },

		Newest: func(name string) string {
			return "Não há versão mais nova de " + name + " para este Minecraft."
		},
		TurnOffOrRemove:   func(file string) string { return "Desligue ou remova " + file + "." },
		OrTurnOffOrRemove: func(file string) string { return "Ou desligue ou remova " + file + "." },
		OrRemove:          func(name string) string { return "Ou remova " + name + "." },
		HowToLeave: func(instance string) string {
			return fmt.Sprintf("'elo addons disable %s --file <arquivo>' desliga um, e 'elo addons remove %s --file <arquivo>' remove.", instance, instance)
		},

		UpdateButton:   func(name string) string { return "Atualizar " + name },
		InstallButton:  func(name string) string { return "Instalar " + name },
		DownloadButton: func(name string) string { return "Baixar " + name },
		TurnOnButton:   func(name string) string { return "Ligar " + name },
		TurnOffButton: func(names []string) string {
			if len(names) == 1 {
				return "Desligar " + names[0]
			}
			return fmt.Sprintf("Desligar %d", len(names))
		},
		RemoveButton: func(names []string) string {
			if len(names) == 1 {
				return "Remover " + names[0]
			}
			return fmt.Sprintf("Remover %d", len(names))
		},
		All:      "Todos",
		MarkAll:  "Marque todos, ou só alguns, para desligar ou remover de uma vez.",
		NoneLeft: "Não há mais problemas.",

		ConfirmAnyway: "Continuar mesmo assim?",
		BeforeOpening: func(count int, instance string) string {
			return fmt.Sprintf("'%s' tem problemas que podem impedir o jogo de abrir: %d.", instance, count)
		},
		HowToCheck: func(instance string) string {
			return fmt.Sprintf("'elo addons check %s' explica cada um.", instance)
		},
		InShort: ShortProblemMessages{
			Damaged:      "danificado",
			WrongLoader:  "outro loader",
			WrongGame:    "outro Minecraft",
			Missing:      "falta um mod",
			WrongVersion: "falta outra versão",
			Incompatible: "incompatível",
			Repeated:     "repetido",
		},
	},
	History: HistoryMessages{
		WhenColumn:   "QUANDO",
		ChangeColumn: "MUDANÇA",
		SizeColumn:   "TAMANHO",
		None:         "Não há nada para desfazer.",
		DateLayout:   "02/01 15:04",

		Installed: func(names []string) string { return "instalou " + few(names, "e mais %d") },
		Updated:   func(names []string) string { return "atualizou " + few(names, "e mais %d") },
		Removed:   func(names []string) string { return "removeu " + few(names, "e mais %d") },
		TurnedOff: func(names []string) string { return "desligou " + few(names, "e mais %d") },
		TurnedOn:  func(names []string) string { return "ligou " + few(names, "e mais %d") },
		VersionChanged: func(from, to string) string {
			return fmt.Sprintf("Minecraft %s para %s", from, to)
		},
		ModpackUpdated: func(modpack, from, to string) string {
			return fmt.Sprintf("%s %s para %s", modpack, from, to)
		},

		Confirm: func(change, when string) string {
			return fmt.Sprintf("Desfazer a última mudança (%s, %s)?", change, when)
		},
		Restored: func(files []string) string {
			return "Estes ajustes voltam a ser como eram:" + listed(files)
		},
		Aside: func(files []string) string {
			return "Estes arquivos mudaram depois. Eles ficam ao lado dos antigos, com .previous no nome:" + listed(files)
		},
		Worlds:    "Os mundos não voltam. Um que você abriu com mods mais novos pode não abrir com os antigos.",
		Cancelled: "Nada foi desfeito.",
		Undone: func(change string) string {
			return "Desfeito: " + change
		},
		Interrupted: func(instance string) string {
			return fmt.Sprintf("Uma mudança em '%s' parou no meio. Desfaça para continuar.", instance)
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
		LinkColumn:     "VEM DE",
		OriginalColumn: "SEUS ARQUIVOS",
		StateColumn:    "ESTADO",
		Originals: OriginalMessages{
			BackedUp: "guardados",
			Absent:   "não havia",
			Removed:  "apagados",
		},
		States: StateMessages{
			Linked:           "ok",
			BrokenLink:       "quebrado",
			DivergentLink:    "alterado por outro programa",
			MissingLink:      "faltando",
			InstanceMismatch: "de outra instância",
			ExternalLink:     "link de outro programa",
			RealDirectory:    "pasta normal",
			Unmanaged:        "fora do Elo",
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
		Friends:    "Para amigos (.elo)",
		Modpack:    "Modpack, para outros launchers (.mrpack)",
		Exporting:  "Exportando",
		Extracting: "Importando",

		PathField:          "Onde salvar",
		PackVersionField:   "Versão do modpack",
		LoaderVersionField: "Versão do loader",
		WorldsField:        "Mundos",
		SettingsField:      "Ajustes do jogo",
		PersonalField:      "Servidores e mapas",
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
		WithSettings:    "Suas teclas, o vídeo e a ordem dos resource packs vão junto, para o jogo abrir pronto para jogar.",
		CompleteWarning: "O arquivo tem seus mundos, servidores e ajustes. Para mandar a alguém, escolha a exportação para amigos.",
		SettingsWarning: "Os arquivos dos mods na pasta config podem ter senhas ou endereços de servidores privados. Confira antes de compartilhar.",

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
		Help:      "Ajuda",

		DeleteMine: "Apagar os meus",
		ConfirmReplacement: func(name string, paths []string) string {
			return fmt.Sprintf("Estes arquivos seus serão apagados para sempre, e desativar não traz de volta:\n\n%s\n\nAtivar '%s' mesmo assim?", strings.Join(paths, "\n"), name)
		},
		Browse: "Procurar…",
		TooSmall: func(neededWidth, neededHeight, width, height int) string {
			return fmt.Sprintf("Aumente o terminal.\nO Elo precisa de %d×%d, e este tem %d×%d.", neededWidth, neededHeight, width, height)
		},
		Attention: func(name string) string {
			return "▲ Problema em " + name + ": veja Ajustes"
		},

		Working:     "Trabalhando… não feche o Elo.",
		Downloading: "Baixando",
		Cancelled:   "Cancelado",

		UpdatePurpose: "Instala e abre o Elo de novo",

		Done:    "Pronto!",
		Problem: "Não deu certo",

		Play:           "Jogar",
		Activate:       "Ativar instância",
		Create:         "Nova instância",
		Open:           "Abrir",
		Import:         "Importar arquivo",
		RemoveInstance: "Apagar instância",
		Deactivate:     "Desativar instância",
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

		Library:     func(count int) string { return fmt.Sprintf("Suas instâncias (%d)", count) },
		FindModpack: "Buscar modpack",
		ConfirmRemoval: func(name string) string {
			return fmt.Sprintf("Apagar a instância '%s' para sempre?\n\nOs mods, as configurações e os mundos dela vão junto.", name)
		},
		ConfirmRemovalInUse: func(name string) string {
			return fmt.Sprintf("A instância '%s' está em uso.\n\nDesativar, trazer seus arquivos de volta e apagar para sempre? Os mods, as configurações e os mundos dela vão junto.", name)
		},
	},
	Gifts: GiftMessages{
		Code:     "Código secreto",
		Purpose:  "Tem um código secreto? Digite aqui",
		Unlock:   "Desbloquear",
		Unlocked: "Desbloqueado!",
		NewTheme: func(name string) string { return "O tema " + name + " é seu." },
		HowToUse: "Para usar, abra o Elo e escolha em Ajustes, Aparência.",
	},
	Tips: TipMessages{
		SecretCode:     "É parecido com K7QX-9M2D-TR4H. Maiúsculas e hífens não fazem diferença.",
		Play:           "Ativa esta instância e abre seu launcher.\n\nLegacy Launcher, Prism Launcher, PolyMC, MultiMC e ATLauncher iniciam o jogo sozinhos quando já têm a versão. Nos outros, quem inicia é você. O Elo diz qual é o caso antes de abrir.\n\nPara trocar de launcher, use Ajustes, Minecraft.",
		Activate:       "O Minecraft passa a usar os mods, mundos e configurações desta instância. Os seus ficam guardados e voltam quando você desativar.\n\nNenhum programa abre: você abre o jogo quando quiser.",
		Deactivate:     "Seus arquivos voltam para o Minecraft. A instância continua com tudo o que tem.",
		Import:         "Usa um arquivo do seu computador: um modpack .mrpack ou uma instância que o Elo exportou como .elo.",
		AddModpackFile: "Junta o que há em um arquivo .mrpack a esta instância. Os dois precisam ter a mesma versão e o mesmo loader.",
		ChangeVersion:  "Leva a instância para outra versão do Minecraft e, se você quiser, atualiza os addons junto.\n\nO Elo não instala o Minecraft: escolha a mesma versão no seu launcher.",
		CleanUp:        "Alguns mods trazem outros de que precisam. Isto remove os que ninguém usa mais. O que você instalou fica.",
		UpdateAddons:   "Mostra as versões novas e o que cada uma muda para os outros addons, antes de mexer em algo.\n\nSeus ajustes ficam como estão, e dá para desfazer.",
		UpdateModpack:  "Traz a versão mais nova do modpack. Ficam os addons que você colocou, os ajustes que você mudou e os seus mundos.",
		CheckProblems:  "Acha mods em que falta algo, que não funcionam juntos ou que são de outra versão. Nada muda até você escolher um conserto.",
		Recognize:      "Descobre quais addons são os arquivos que você colocou, para o Elo poder atualizar.\n\nSó um código de cada arquivo é enviado, nunca o arquivo.",
		UndoLast:       "Volta os addons para como estavam antes da última mudança. O Elo guarda as últimas 5 mudanças de cada instância.",
		Channels:       "Estáveis: só versões prontas, quando o addon tem uma.\n\nBeta: também as versões que ainda estão em teste.\n\nAlpha: tudo, até os primeiros testes do autor.",
		TestVersions:   "O Elo também oferece as versões que ainda estão em teste. As novidades chegam antes, mas podem vir com problemas.\n\nSe você desligar, continua na versão que tem até sair uma estável mais nova.",
		ImageFile:      "PNG, JPEG ou WebP. Dá para arrastar o arquivo até o terminal.",
		Relations:      "Precisa de: sem estes, o addon não funciona. Abaixo de cada um está o que ele também precisa.\n\nUsado por: estes param de funcionar sem o addon.\n\nEnter ou um clique leva até ele na lista.",
		AddonStates:    "Instalado: o Elo sabe a versão e do que ele precisa.\n\nManual: você colocou o arquivo ali. O Elo só atualiza se você deixar ele cuidar do arquivo.\n\nAlterado: o arquivo não é mais o que o Elo instalou.\n\nFaltando: o arquivo sumiu, mas dá para baixar de novo.\n\nTravado: fica nesta versão quando você atualiza os outros.\n\nDesligado: o arquivo continua aqui, mas o jogo não abre.",
		Companions:     "Precisa de: vêm junto quando você instala este addon. Abaixo de cada um está o que ele também precisa.\n\nVem com: o que está dentro do modpack.\n\nEnter ou um clique procura por ele.",
		Recommended:    "Quem faz o Elo escolheu este, e às vezes também ajuda a fazer. Ninguém paga pra ser recomendado.",
		NewInstance:    "Cria uma instância só para este modpack, com a versão e o loader certos.",
		AddHere:        "Junta o modpack à instância escolhida, com o que ela já tem.",
		StatusTable:    "Vem de: a instância de onde o Minecraft tira a pasta.\n\nSeus arquivos: o que aconteceu com os que você tinha. Eles voltam quando você desativa a instância, a não ser que você tenha escolhido apagar.\n\nEstado: se a pasta está como o Elo deixou.",
		Files:          "O que existe no seu Minecraft além de mods, mundos e das outras pastas de sempre.\n\nSeparado: cada instância tem o seu. A que não tem nenhum começa com uma cópia do que você tinha antes do Elo.\n\nCompartilhado: todas as instâncias usam o que está no seu Minecraft.\n\nA mudança vale a partir da próxima vez que você ativar uma instância.",
		GameSettings:   "Teclas, vídeo e as outras escolhas do options.txt. Depois disso, cada instância guarda as suas.",
		FromMinecraft:  "Cria uma instância com os mods, mundos e ajustes que você usa agora.\n\nEles são só copiados: seu Minecraft fica como está.",
		Unknown:        "Algo no seu Minecraft que o Elo não sabe se é da instância. Você vê a lista antes da cópia.\n\nPara escolher um por um, use Ajustes, Arquivos.",
		Duplicate:      "Cria outra instância com tudo o que esta tem, inclusive os mundos. É bom para testar algo novo sem risco.",
		Export:         "Salva a instância em um arquivo só. O completo é para você. Os outros vão prontos para jogar, sem seus mundos, servidores e mapas.",
		ExportPath:     "A pasta precisa existir, e nenhum arquivo é sobrescrito.",
		LoaderVersion:  "Quem usar o modpack vai precisar dela. Seu launcher mostra, como 0.16.5 no Fabric.",
		Worlds:         "Outras pessoas receberiam os seus mundos.",
		Personal:       "Sua lista de servidores, com os endereços, e os mapas dos mundos que você explorou.",
		SharedSettings: "Teclas, vídeo, idioma e a ordem dos resource packs. Com eles, o jogo abre pronto para jogar.\n\nO endereço do último servidor em que você entrou só vai com os seus servidores.",
		Name:           "Letras sem acento, números, _ e -.",
		Version:        "A mesma que você escolhe no launcher, como 1.21.1.",
		Loader:         "É o que faz os mods funcionarem. O Jogar instala se seu launcher não tiver. Para jogar sem mods, use vanilla.",
		PackFile:       "Dá para arrastar o arquivo até o terminal.",
		Platform:       "O mod que mostra os shaders. O Iris funciona com Fabric, Quilt e NeoForge. O OptiFine é uma opção mais antiga.",
		Policy:         "Addons feitos para uma versão quase nunca funcionam em outra.\n\nO que é desligado fica na instância e volta sozinho em uma versão em que funcione.",
		MinecraftPath:  "Onde o seu launcher guarda o jogo.",
	},
	Guide: GuideMessages{
		Title:                "Guia inicial",
		Terminal:             "Como o atalho deve abrir o Elo?",
		TerminalPurpose:      "O Elo roda dentro de um terminal. Escolha qual abre quando você clica no ícone do Elo, no menu do sistema. Na dúvida, deixe como está.",
		OtherTerminal:        "Qual é o terminal?",
		OtherTerminalPurpose: "Escreva o comando que abre o terminal, como kitty, ou o caminho completo do programa, como /opt/kitty/bin/kitty. Para dizer como ele executa um programa, use {cmd}:\nmyterm --run {cmd}",
		TerminalMissing: func(command string) string {
			if command == "" {
				return "Escreva o comando, ou volte e escolha um terminal da lista."
			}
			return "Terminal não encontrado: " + command + ". Confira o comando ou use o caminho completo do programa."
		},
		Launcher:         "Qual launcher você usa?",
		LauncherPurpose:  "É o programa onde você inicia o Minecraft. O Elo abre ele quando você escolhe Jogar. Dá para trocar depois em Ajustes.",
		Program:          "Qual programa abre o jogo?",
		Minecraft:        "Onde fica o seu Minecraft?",
		MinecraftPurpose: "É a pasta onde o launcher guarda mods, mundos e configurações. Nada muda lá até você ativar uma instância.",
		Folder:           "Qual é a pasta?",
		NothingTyped:     "Preencha o campo, ou volte e escolha outra opção.",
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
		System:     "Sistema",
		About:      "Sobre",

		Theme:               "Tema",
		ThemePurpose:        "Cores e paisagem",
		Language:            "Idioma",
		LanguagePurpose:     "Vale aqui e nos comandos",
		SystemLanguage:      "Igual ao sistema",
		Animations:          "Animações",
		AnimationsPurpose:   "Janelas e nuvens que se movem",
		Icons:               "Ícones",
		IconsPurpose:        "Imagens dos addons e das instâncias",
		TitleBar:            "Barra de título do terminal",
		TitleBarPurpose:     "Vale na próxima vez que o atalho abrir o Elo",
		TitleBarStays:       func(terminal string) string { return "O atalho não consegue esconder no " + terminal },
		AfterPlay:           "Ao jogar",
		AfterPlayPurpose:    "O que o Elo faz depois de abrir o seu launcher",
		StaysOpen:           "Ficar aberto",
		Closes:              "Fechar",
		ShortcutPurpose:     "O terminal onde ele abre o Elo",
		NoShortcut:          "Nenhum",
		TestVersions:        "Versões de teste do Elo",
		TestVersionsPurpose: "Novidades antes da versão final",
		OpenAgainQuestion:   "A barra de título só muda quando uma janela abre. Abrir o Elo de novo agora, em uma nova janela?",
		OpenAgain:           "Abrir de novo",
		Later:               "Depois",
		On:                  "Ligado",
		Off:                 "Desligado",
		Channel:             "Versões dos addons",
		ChannelPurpose:      "O que o Elo oferece quando você instala ou atualiza um addon.",

		ChangeDirectory:  "Trocar pasta",
		DirectoryField:   "Pasta .minecraft",
		DirectoryChanged: func(path string) string { return "Agora o Elo usa " + path },

		Separate:         "Separado",
		SeparatePurpose:  "Cada instância tem o seu",
		Shared:           "Compartilhado",
		SharedPurpose:    "Todas as instâncias usam o mesmo",
		NotChosen:        "Sem escolha",
		NotChosenPurpose: "O Elo não conhece. Por enquanto, todas as instâncias usam o mesmo",

		AboutText: "O Elo não é um launcher. Ele cuida dos mods, mundos e configurações, e você joga no launcher que já usa.",
	},
	Workshop: WorkshopMessages{
		Selected: "Detalhes",
		Addons:   func(count int) string { return fmt.Sprintf("Addons (%d)", count) },
		NoAddons: "Nada por aqui ainda. Escolha Adicionar addons para começar.",

		AddAddons:      "Adicionar addons",
		AddModpackFile: "Usar modpack baixado",
		ChangeVersion:  "Mudar versão do jogo",
		CleanUp:        "Remover addons sem uso",
		UpdateAddons:   "Atualizar addons",
		UpdateModpack:  "Atualizar modpack",
		CheckProblems:  "Procurar problemas",
		Recognize:      "Identificar arquivos",
		UndoLast:       "Desfazer última mudança",
		ChangeIcon:     "Mudar ícone",
		AnotherImage:   "Escolher outra imagem",
		DefaultIcon:    "Voltar ao ícone padrão",
		ImageField:     "Caminho da imagem",
		Adopt:          "Deixar o Elo cuidar",
		DownloadAgain:  "Baixar de novo",
		Continue:       "Continuar",

		AddedByHand: "Você colocou este arquivo. O Elo ainda não cuida dele, então não o atualiza.",
		ChosenByYou: "Você instalou.",
		FromModpack: "Veio com o modpack.",
		NotNeeded:   "Veio com outro addon e ninguém usa mais.",
		NeededBy:    func(names string) string { return "Usado por " + names },

		CameWithAnother: "Veio com outro addon.",
		Relations:       "Ligações",
		Needs:           "Precisa de",
		UsedBy:          func(count int) string { return fmt.Sprintf("Usado por %d", count) },

		ConfirmAdoption: "Deixar o Elo cuidar deste arquivo? Ele continua no mesmo lugar.",
		ModifiedWarning: "Este arquivo mudou depois de instalado. Só dá para desfazer enquanto esta for uma das últimas mudanças.",
		OnlyCopyWarning: "O Elo não consegue baixar este arquivo de novo. Só dá para desfazer enquanto esta for uma das últimas mudanças.",

		Update:       "Atualizar",
		UpdateChosen: func(count int) string { return fmt.Sprintf("Atualizar %d", count) },
		Updated:      func(count int) string { return fmt.Sprintf("Addons atualizados: %d", count) },
		WhatsNew:     "Novidades",

		WaitsForModpack: "Veio com o modpack, e é melhor atualizar junto com ele.",
		Unverified:      "Esta versão não diz do que precisa, então não deu para conferir.",
		UsePackFiles:    "Usar os do modpack",
		Pin:             "Travar versão",
		Unpin:           "Destravar versão",
		Undo:            "Desfazer",
		CanUndo:         "Desfazer última mudança volta atrás.",
		OnlyThis:        "Só este",
		SeeProblems:     "Ver problemas",

		PathField:        "Caminho do arquivo .mrpack",
		ImportField:      "Caminho do arquivo .mrpack ou .elo",
		NewVersionField:  "Nova versão do Minecraft",
		PolicyField:      "E os addons?",
		MigrateAddons:    "Atualizar e desligar os outros",
		MigrateAndRemove: "Atualizar e remover os outros",
		KeepAddons:       "Deixar como estão",
	},
	Browser: BrowserMessages{
		Search:        "Buscar",
		Provider:      "Provedor",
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

		Searching:    "Buscando…",
		Downloads:    func(count string) string { return count + " downloads" },
		ChooseTarget: "Para instalar, escolha uma instância em \"Instalar em\", ali em cima.",

		Install:          "Instalar",
		NewInstance:      "Criar instância",
		AddHere:          "Adicionar à instância",
		ConfirmInstall:   func(instance string) string { return "Instalar em " + instance + "?" },
		Installed:        func(name, instance string) string { return name + " foi instalado em " + instance + "." },
		AlreadyInstalled: "Já instalado",
		Recommended:      "Recomendado",
		RecommendedByElo: "Recomendado pelo Elo",
		InPlace: func(kind, name, version, instance string) string {
			return fmt.Sprintf("O %s %s já está em %s, na versão %s. Nada foi baixado.", strings.ToLower(kind), name, instance, version)
		},
		Includes: func(count int) string {
			if count == 1 {
				return "Vem com 1 addon"
			}
			return fmt.Sprintf("Vem com %d addons", count)
		},
		IncludesUnknown: "O provedor não mostra o que vem dentro.",
		Foreseeing:      "Procurando o que vem junto…",
	},
	Sorting: SortingMessages{

		Name:    BothWays{"Nome: A a Z", "Nome: Z a A"},
		Used:    BothWays{"Uso: mais recente primeiro", "Uso: mais antigo primeiro"},
		Created: BothWays{"Criação: mais nova primeiro", "Criação: mais antiga primeiro"},
		Version: BothWays{"Minecraft: versão mais nova primeiro", "Minecraft: versão mais antiga primeiro"},
		Mods:    BothWays{"Mods: quem tem mais primeiro", "Mods: quem tem menos primeiro"},
		Date:    BothWays{"Data: mais novos primeiro", "Data: mais antigos primeiro"},
		Size:    BothWays{"Tamanho: maiores primeiro", "Tamanho: menores primeiro"},
		Kind:    BothWays{"Tipo: mods primeiro", "Tipo: shaders primeiro"},
		State:   BothWays{"Estado: com problema primeiro", "Estado: com problema no fim"},

		Relevance: "Mais relevantes",
		Downloads: "Mais baixados",
		Followers: "Mais seguidos",
		Newest:    "Mais novos",
		Updated:   "Atualizados por último",
	},

	Folders: FolderMessages{
		Which: "Onde fica o seu Minecraft?",
		Usual: "Pasta padrão do Minecraft",
		Of: func(launcher, profile string) string {
			if profile == "" {
				return launcher
			}
			return launcher + " · " + profile
		},
		Another:   "Outra pasta…",
		None:      "Ainda não tenho o Minecraft",
		NoneFound: "O Elo não encontrou uma pasta do Minecraft neste computador.",
		WhatToLookFor: BySystem{
			Linux:   "Procure a pasta que tem saves, resourcepacks e options.txt dentro. Costuma se chamar .minecraft ou minecraft. Nomes que começam com ponto ficam escondidos: no gerenciador de arquivos, Ctrl+H mostra.",
			MacOS:   "Procure a pasta que tem saves, resourcepacks e options.txt dentro. Costuma se chamar minecraft, em Biblioteca, Application Support. No Finder, Command+Shift+. mostra o que está escondido.",
			Windows: "Procure a pasta que tem saves, resourcepacks e options.txt dentro. Costuma se chamar .minecraft. Para chegar lá, aperte Windows+R e digite %APPDATA%.",
		},
		OfLauncher: func(launcher string) string {
			return launcher + " guarda o jogo em pastas próprias. Qual delas você quer usar?"
		},
		Choose:         "Pasta do Minecraft",
		Waiting:        "Ainda sem Minecraft",
		WaitingPurpose: "Você já pode criar, importar e preparar instâncias. Para jogar, ativar uma instância ou copiar o seu Minecraft, escolha a pasta do jogo.",
	},
	Launchers: LauncherMessages{
		Which:     "Qual launcher você usa?",
		Another:   "Outro programa…",
		Later:     "Escolher depois",
		NoneFound: "O Elo não encontrou um launcher de Minecraft neste computador. Qual programa você usa para abrir o jogo?",
		Field:     "Programa do launcher",
		FieldTip:  "O arquivo que abre seu launcher, o comando dele ou o nome que aparece no menu do sistema. Você pode arrastar o arquivo para o terminal.",
		WhatToLookFor: BySystem{
			Linux:   "Procure o arquivo que você abre para jogar. Costuma terminar em .jar ou .AppImage e ter o nome do launcher, como TLauncher.jar. Se você abre pelo menu do sistema, escreva o nome que aparece lá.\n\nNão é a pasta .minecraft, nem um arquivo .json ou .zip.",
			MacOS:   "Procure o aplicativo que você abre para jogar, normalmente em Aplicativos. Termina em .app ou .jar e tem o nome do launcher.\n\nNão é a pasta minecraft, nem um arquivo .json ou .zip.",
			Windows: "Procure o arquivo que você abre para jogar. Termina em .exe ou .jar e tem o nome do launcher, como TLauncher.exe. Um atalho da área de trabalho também serve.\n\nNão é a pasta .minecraft, nem um arquivo .json ou .zip.",
		},
		Change:    "Trocar launcher",
		Current:   func(name string) string { return "Launcher: " + name },
		NotChosen: "você escolhe na primeira vez que jogar",
		Chosen:    func(name string) string { return "Agora Jogar abre: " + name + "." },

		Starts: func(name, version string) string {
			return "Jogar abre: " + name + ". Ele inicia o " + version + " sozinho, sem você escolher nada lá.\n\nAntes, ele baixa o que faltar. Se perguntar algo, como a sua conta, responda lá."
		},
		Opens:       func(name string) string { return "Jogar abre: " + name + ". Quem inicia o jogo é você, lá." },
		StartsLater: "Na próxima vez, se este launcher já tiver essa versão, o jogo inicia sozinho.",
		WhatToChoose: func(version string) string {
			return "Escolha " + version + ".\n\nSe não estiver na lista, instale pelo launcher: o Elo cuida dos mods, não do jogo em si."
		},
		InProfile: func(profile, version string) string {
			return "Inicie o perfil " + profile + ". Ele precisa usar " + version + ".\n\nSe usar outra versão, troque pelo launcher: o Elo cuida dos mods, não do jogo em si."
		},
		WithLoader: func(version, loader string) string { return version + " com " + loader },
		AnyVersion: "a versão desta instância",
		InstallsLoader: func(loader, minecraft string) string {
			return "Seu launcher não tem o " + loader + " para o Minecraft " + minecraft + ", então o Elo instala também. Se o launcher estiver aberto, feche antes, senão ele não vê a mudança."
		},
		ConfirmLoader: func(loader, minecraft string) string {
			return "Seu launcher não tem o " + loader + " para o Minecraft " + minecraft + ". Se ele estiver aberto, feche antes. Instalar o " + loader + "?"
		},
		LoaderInstalled: func(loader, minecraft string) string {
			return loader + " instalado para o Minecraft " + minecraft + ". Se o launcher já estava aberto, feche e abra de novo."
		},
		RunsInstaller: func(loader string) string {
			return "O instalador do " + loader + " roda junto e pode levar um minuto."
		},
		InstallingLoader:  func(loader string) string { return "Instalando o " + loader },
		DownloadingLoader: "Baixando",
		RunningInstaller:  "Rodando o instalador",
		SavingLoader:      "Salvando no Minecraft",
		WhatToStart:       func(name string) string { return "Escolha " + name + "." },
		StillActive:       "A instância está ativa, então você pode abrir o launcher por conta própria. Para usar outro, vá em Ajustes, Minecraft.",

		Permission: "Permissão",
		CannotSee: func(name, command string) string {
			return "O Flatpak não deixa este launcher ver suas instâncias: " + name + ". Sem elas, o jogo não encontra os mods nem os mundos, e pode nem abrir.\n\nA permissão vale só para a pasta das instâncias: seus backups e as configurações do Elo continuam fora do alcance dele. Se o launcher estiver aberto, feche antes.\n\nÉ o mesmo que rodar:\n" + command + "\n\nPermitir?"
		},
		Allow:      "Permitir",
		NotAllowed: "Nada mudou.",
	},
	Errors: ErrorMessages{
		NotInstalled: "Este Elo não veio do instalador, então não consegue se atualizar nem se desinstalar.",
		OccupiedPath: func(path string) string {
			return "O Elo não criou isto, então não vai substituir: " + path
		},
		TerminalNotFound: func(command string) string {
			return "Terminal não encontrado: " + command + ". Confira o comando ou veja os que o Elo encontrou com: elo shortcut list"
		},
		WindowNotOpened: func(terminal string) string {
			return "A nova janela do " + terminal + " não abriu, então esta continua aqui. Sua escolha está salva, para a próxima vez que o atalho abrir o Elo."
		},
		LauncherNotFound: func(text string) string {
			return "Launcher não encontrado: " + text + ". Use o arquivo que abre ele, ou o comando."
		},
		MinecraftOrNone: "Use --minecraft-path ou --without-minecraft, não os dois.",
		LauncherNotProgram: func(path string) string {
			return "Isto não abre um launcher: " + path
		},
		LauncherNotExecutable: func(path string) string {
			return "O sistema ainda não deixa este arquivo abrir como programa: " + path + "\n\nNo gerenciador de arquivos, abra as propriedades dele e permita executar como programa. Depois, escolha de novo."
		},
		LauncherNotOpened: func(name, cause string) string {
			return "O launcher não abriu (" + name + "): " + cause
		},
		HiddenInstances: func(name, command string) string {
			return "O Flatpak não deixa este launcher ver suas instâncias: " + name + ". Permita com este comando e abra o launcher de novo:\n" + command
		},
		LoaderNotInstalled: func(loader, cause string) string {
			return "O " + loader + " não foi instalado. " + cause + "\n\nPara jogar mesmo assim, ative a instância e instale o " + loader + " pelo launcher."
		},
		NoLoaderRelease: func(loader, minecraft string) string {
			return "Não existe " + loader + " para o Minecraft " + minecraft + ". Sem ele, os mods não carregam, então nada foi ativado.\n\nConfira a versão e o loader da instância."
		},
		LoaderTooOld: func(loader, minecraft string) string {
			return "O Elo não consegue instalar um " + loader + " tão antigo quanto o do Minecraft " + minecraft + "."
		},
		LoaderNeedsJava: func(loader, minecraft string) string {
			return "O instalador do " + loader + " precisa do Java, que não foi encontrado. Inicie o Minecraft " + minecraft + " uma vez no launcher, que baixa o Java, e tente de novo."
		},
		InstallerFailed: func(cause string) string {
			return "O instalador dele parou: " + cause + " Confira sua conexão e tente de novo."
		},
		InvalidLoaderFile: func(loader string) string {
			return "O que o " + loader + " enviou não é o que o Elo pediu. Tente de novo mais tarde."
		},
		LauncherNeeded: "O Elo não sabe qual launcher abrir. Diga com --launcher, como em --launcher minecraft-launcher.",
		RightsKept:     "O Elo está aberto como administrador e não conseguiu abrir isso sem a mesma permissão, então não abriu nada. Abra por fora do Elo.",
		JavaMissing:    "Este launcher é um arquivo .jar e precisa do Java, que não foi encontrado. Instale o Java ou escolha outro launcher.",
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
		InvalidCode: "Isto não é um código. Um código tem 12 letras e números, como K7QX-9M2D-TR4H.",
		UnknownCode: "Nada abre com este código. Confira cada letra.",
		DamagedGift: "O que este código abre chegou com defeito. Tente de novo mais tarde.",
		NewerGift:   "Este código precisa de uma versão mais nova do Elo. Atualize e tente de novo.",
		GiftsFailed: func(cause string) string {
			return "Não foi possível conferir o código. Veja sua internet: " + cause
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
		TerminalNeeded:    "O modo interativo precisa de um terminal. Execute 'elo help' para ver os comandos.",
		TestNeedsTerminal: "Só você pode dizer se a janela abriu, então rode este comando em um terminal.",
		NewlineInValue:    "Os valores de configuração não podem ter quebra de linha.",
		NotInitialized:    "O Elo ainda não foi configurado. Execute 'elo init --minecraft-path <caminho>'.",
		AlreadyInitialized: func(home string) string {
			return fmt.Sprintf("O Elo já está configurado em %s.", home)
		},
		DirectoryNotFound: func(path string) string {
			return "Pasta não encontrada: " + path
		},
		InvalidMinecraftVersion: "Versão do Minecraft inválida. Use uma como 1.21.4.",
		InvalidInstanceName:     "Nome de instância inválido: use apenas letras sem acento, números, '_' e '-'.",
		ReservedInstanceName: func(name string) string {
			return fmt.Sprintf("O Windows não aceita uma pasta chamada '%s'. Escolha outro nome.", name)
		},
		InstanceExists: func(name string) string {
			return fmt.Sprintf("A instância '%s' já existe.", name)
		},
		InstanceNotFound: func(name string) string {
			return "Instância não encontrada: " + name
		},
		InstanceActive: func(name string) string {
			return fmt.Sprintf("A instância '%s' está ativa. Execute 'elo instances reset' antes ou use --reset.", name)
		},

		NoMinecraftPath: "O Elo ainda não sabe onde fica o seu Minecraft. Escolha a pasta em Ajustes, Minecraft, ou execute 'elo init --minecraft-path <caminho>'.",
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
		ExportOption:  "--pack-version e --loader-version servem só para arquivos .mrpack. Com um arquivo .elo, --include-worlds, --include-personal e --without-settings precisam de --share.",
		InvalidParcel: func(path string) string {
			return path + " está danificado ou não é uma instância exportada pelo Elo."
		},
		NewerParcel:      "Este arquivo foi feito por uma versão mais nova do Elo. Atualize o Elo e tente de novo.",
		PackNeedsVersion: "Um modpack precisa da versão do Minecraft. Escolha Mudar versão do jogo ou execute 'elo instances version'.",
		PackNeedsLoader: func(loader string) string {
			return "Diga a versão do " + loader + " que o modpack precisa. Seu launcher mostra."
		},
		PackWithoutLoader: func(loader string) string { return "O formato .mrpack não funciona com '" + loader + "'." },
		InvalidManagedPath: func(path string) string {
			return "O Elo não pode usar este caminho: " + path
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
			return fmt.Sprintf("O Elo ainda está usando %s, mas o MINECRAFT_PATH do config.conf agora é %s. Volte ao caminho antigo, execute 'elo instances reset' e só depois mude-o.", recorded, configured)
		},
		InterruptedMove: func(path, aside string) string {
			return fmt.Sprintf("Uma operação interrompida deixou os arquivos originais em %s, e há algo novo no lugar deles: %s. Mova o que é novo para outro lugar e tente de novo.", aside, path)
		},
		LinksUnsupported: func(directory, cause string) string {
			return fmt.Sprintf("Não é possível criar links em %s, então nada foi alterado. %s", directory, cause)
		},
		LinksForbidden: "O Windows só deixa administradores criarem os links que o Elo usa, então nada foi alterado. Feche o Elo e abra pelo menu Iniciar, ou em um terminal aberto com 'Executar como administrador'.",
		InUse: func(path string) string {
			return fmt.Sprintf("Outro programa está usando %s. Feche o Minecraft e tente de novo.", path)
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
		NotPreferable: func(provider string) string {
			return "'" + provider + "' só tem modpacks, então não pode ser o provedor preferido. Use --provider " + provider + " quando quiser ele."
		},
		ProviderFailed: func(provider, cause string) string {
			return fmt.Sprintf("%s não respondeu como esperado. Confira sua conexão e tente de novo. %s", provider, cause)
		},
		ProjectNotFound: func(text string) string {
			return "Addon não encontrado: " + text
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
			return fmt.Sprintf("O download de '%s' veio diferente do que foi publicado e foi descartado. Tente de novo.", name)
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
			return "O Elo já cuida deste arquivo: " + file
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
		InvalidListing:      "O provedor descreveu os arquivos deste modpack de um jeito que o Elo não entende ou não pode confiar.",
		UnsafeModpackPath: func(path string) string {
			return "O modpack foi recusado porque tem um caminho inseguro: " + path
		},
		UnsupportedModpackPath: func(path string) string {
			return "O modpack tem um arquivo em um lugar que o Elo não usa: " + path
		},
		UntrustedAddress: func(address string) string {
			return "O modpack foi recusado porque baixa de um endereço que o provedor dele não permite: " + address
		},
		NotAModpack: func(name string) string {
			return "Não é um modpack: " + name
		},
		IncompatibleModpack: func(required, instance, current string) string {
			return fmt.Sprintf("O modpack precisa de %s, mas a instância '%s' tem %s. Use uma instância vazia.", required, instance, current)
		},
		ProviderNotAllowed: "--provider e --pack-version não valem para um arquivo .mrpack local.",
		MigrateNeeded:      "--remove-incompatible exige --migrate.",
		InvalidChannel:     "As versões podem ser release, beta ou alpha.",
		NothingToUndo: func(instance string) string {
			return "Não há nada para desfazer em '" + instance + "'."
		},
		HistoryChanged: "Outra coisa mudou a instância nesse meio tempo. Tente de novo.",
		ChangeInterrupted: func(instance string) string {
			return fmt.Sprintf("A última mudança de '%s' parou no meio. Desfaça antes, com 'elo addons undo %s'.", instance, instance)
		},
		NoRelease: func(name, version string) string {
			return fmt.Sprintf("%s não tem a versão %s.", name, version)
		},
		NoUpdate: func(name string) string {
			return "Não há versão mais nova de '" + name + "' para esta instância."
		},
		AddonsOrAll: "Escolha os addons ou use --all, não os dois.",
		ProblemsFound: func(count int) string {
			return fmt.Sprintf("Problemas para resolver: %d.", count)
		},
		WouldBreak: "Algo pararia de funcionar. Use --force para continuar mesmo assim.",
		NoModpack: func(instance string) string {
			return "'" + instance + "' não veio de um modpack."
		},
		ModpackFromFile: func(modpack string) string {
			return fmt.Sprintf("%s veio de um arquivo. Informe o arquivo .mrpack da versão nova.", modpack)
		},
		OtherModpack: func(installed, found string) string {
			return fmt.Sprintf("Esta instância tem %s, e o arquivo tem %s.", installed, found)
		},
		NotAFile: func(path string) string {
			return "O modpack precisa de um arquivo aqui, mas há outra coisa: " + path
		},
		ModpackFilesChange: func(instance string) string {
			return "Os arquivos de '" + instance + "' mudaram nesse meio tempo. Tente de novo."
		},
	},
	Pages: PageMessages{
		Home:        "Início",
		Settings:    "Ajustes",
		Continue:    "Continuar jogando",
		PlayedToday: "Jogada hoje",
		NeverPlayed: "Ainda não jogada",
		Played: func(days int) string {
			if days == 1 {
				return "Jogada ontem"
			}
			return fmt.Sprintf("Jogada há %d dias", days)
		},
		Switch: "Trocar",

		Start:          "Comece por aqui",
		StartPurpose:   "Cada instância tem seus próprios mods, mundos e configurações. Todas usam o seu Minecraft.",
		PackPurpose:    "Um pacote pronto, com mods que já combinam",
		CapturePurpose: "Os mods, mundos e ajustes que você usa agora",
		CreatePurpose:  "Vazia, para você escolher cada mod",

		ShortCreate:   "Nova",
		ShortPack:     "Modpack",
		ShortCapture:  "Copiar",
		ShortImport:   "Importar",
		ShortGiveBack: "Devolver arquivos",
		Activate:      "Ativar",
		Deactivate:    "Desativar",

		More:        "Mais",
		MoreOptions: "Mais opções",
		Repair:      "Consertar",
		Organize:    "Organizar",

		Addons:         func(count int) string { return fmt.Sprintf("%d %s", count, plural(count, "addon", "addons")) },
		SearchHere:     "Buscar pelo nome…",
		Found:          func(count int) string { return fmt.Sprintf("%d %s", count, plural(count, "resultado", "resultados")) },
		NeedsNothing:   "Não precisa de outros.",
		SeeInstance:    "Ver na instância",
		Gallery:        "Galeria",
		PictureOf:      func(position, total int) string { return fmt.Sprintf("%d de %d", position, total) },
		PictureComing:  "A imagem está a caminho…",
		PictureMissing: "Não deu para mostrar esta imagem.",

		HotbarNames:        "Nomes na barra",
		HotbarNamesPurpose: "O que cada ícone de baixo abre",
		HotbarNamesTip:     "Mostra o nome de cada página embaixo do ícone. Sem eles, a barra fica menor, e o nome aparece só acima do ícone escolhido. A tecla h faz o mesmo em qualquer página.",

		HowItWorks: "Como funciona",
		Steps: []string{
			"Crie uma instância, ou copie o que você já tem no Minecraft.",
			"Adicione mods, resource packs e shaders a ela.",
			"Escolha Jogar. O Elo prepara tudo e abre o seu launcher.",
			"Para ter seus arquivos de volta, desative a instância.",
		},
		Keyboard: "Teclado",
		KeyUses: [][2]string{
			{"setas", "andam por tudo"}, {"enter", "escolhe"}, {"esc", "volta"}, {"1 a 5", "abrem as páginas"},
			{"p", "joga"}, {"s", "ordena a lista"}, {"i", "explica o item"}, {"+", "maximiza"},
			{"shift+setas", "movem a janela"}, {"ctrl+setas", "redimensionam"},
		},
		Mouse: "Mouse",
		MouseUses: [][2]string{
			{"clique", "escolhe"}, {"dois cliques", "abrem"}, {"roda", "rola a lista"}, {"arrastar", "move a janela"},
		},

		About: AboutMessages{
			Code:     "Código",
			Site:     "Site",
			News:     "Novidades",
			Problem:  "Relatar problema",
			Opens:    func(address string) string { return "Aberto no seu navegador: " + address },
			Address:  "Abra este endereço no seu navegador",
			People:   "Quem faz",
			Creator:  "criou o Elo",
			Places:   [3]string{"1º lugar", "2º lugar", "3º lugar"},
			MadeWith: "Feito com",
			Promises: []string{"Sem conta", "Sem anúncios", "Sem telemetria no programa", "Livre para usar, estudar, mudar e compartilhar"},
			Notice:   "Não é um produto oficial do Minecraft. Não é aprovado pela Mojang ou pela Microsoft, nem associado a elas.",
		},
		Hints: HintMessages{
			Move: "setas andam", Choose: "enter escolhe", Open: "enter abre", Play: "p joga", Change: "◂ ▸ mudam", Type: "digite para buscar",
			Sort: "s ordena", Explain: "i explica", Back: "esc volta",
		},
	},
}
