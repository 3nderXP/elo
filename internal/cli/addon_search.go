package cli

import (
	"context"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

const (
	searchExamples = `  elo addons search sodium --type mod
  elo addons search complementary --type shader --instance fabric-1_21`

	defaultLimit = 10
)

type searchOptions struct {
	kind     string
	instance string
	provider string
	limit    int
}

func (a App) newSearchAddonsCommand() *cobra.Command {
	var options searchOptions
	command := &cobra.Command{
		Use:     "search <query>",
		Short:   a.Messages.Commands.SearchAddons.Summary,
		Long:    a.Messages.Commands.SearchAddons.Details,
		Example: searchExamples,
		Args:    requireAll("<query>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.searchAddons(command.Context(), args[0], options)
		},
	}
	flags := command.Flags()
	flags.StringVar(&options.kind, "type", "", a.Messages.Flags.AddonType)
	flags.StringVar(&options.instance, "instance", "", a.Messages.Flags.Instance)
	flags.StringVar(&options.provider, "provider", "", a.Messages.Flags.Provider)
	flags.IntVar(&options.limit, "limit", defaultLimit, a.Messages.Flags.Limit)
	return command
}

func (a App) searchAddons(ctx context.Context, query string, options searchOptions) error {
	search := addon.Search{Text: query, Provider: options.provider, Limit: options.limit}
	var err error
	if options.kind != "" {
		search.Type, err = addon.ParseType(options.kind)
	}
	if err != nil {
		return err
	}
	if options.instance != "" {
		search.Instance, err = instance.ParseName(options.instance)
	}
	if err != nil {
		return err
	}
	page, err := a.addons().Search(ctx, search)
	if err != nil {
		return err
	}
	a.showResults(page.Results)
	return nil
}

func (a App) showResults(results []addon.Result) {
	text := a.Messages.Addons
	shown := table{columns: []column{
		{text.IDColumn, 10}, {text.SlugColumn, 32}, {text.TypeColumn, 12},
		{text.NameColumn, 40}, {text.DownloadsColumn, 12},
	}}
	for _, result := range results {
		shown.add(plain(result.ID), cell{text: result.Slug, tone: naming}, tag(string(result.Type), news),
			plain(result.Name), plain(strconv.Itoa(result.Downloads)))
	}
	a.Console.Stdout.show(shown)
	if len(results) == 0 {
		a.inform(text.NoneFound)
	}
}
