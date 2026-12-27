// Command elo-gift is how the author of Elo gives exclusive themes. See docs/specs/gifts.md.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/giftshop"
	"github.com/3nderXP/elo/internal/github"
	"github.com/3nderXP/elo/internal/tui/gallery"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/update"
)

const (
	// GitHub may take some seconds to show a new file.
	attempts = 20
	pause    = 3 * time.Second

	giftRow = "%-16s %-20s %-16s %s\n"
)

func main() {
	if err := newCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

func newCommand() *cobra.Command {
	var folder string
	root := &cobra.Command{Use: "elo-gift", Short: "Give exclusive themes of Elo with secret codes", SilenceUsage: true}
	root.PersistentFlags().StringVar(&folder, "folder", ".", "the private repository with the themes and the list of codes")
	shop := func() giftshop.Shop {
		public := giftshop.Branch{Repository: github.Address + "/" + update.DefaultRepository + ".git", Name: github.GiftsBranch}
		return giftshop.New(folder, public, time.Now)
	}
	root.AddCommand(
		&cobra.Command{
			Use: "new <theme> <person>", Short: "Draw a code, publish the gift, and print the code", Args: cobra.ExactArgs(2),
			RunE: func(command *cobra.Command, args []string) error {
				return give(command.Context(), shop(), args[0], args[1])
			},
		},
		&cobra.Command{
			Use: "list", Short: "Show who has each code", Args: cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error { return show(shop()) },
		},
		&cobra.Command{
			Use: "cancel <code>", Short: "Take a gift away from the internet", Args: cobra.ExactArgs(1),
			RunE: func(command *cobra.Command, args []string) error {
				_, err := shop().Cancel(command.Context(), args[0])
				return err
			},
		},
		&cobra.Command{
			Use: "publish", Short: "Send every gift again, after a theme changed", Args: cobra.NoArgs,
			RunE: func(command *cobra.Command, _ []string) error { return shop().Publish(command.Context()) },
		},
		&cobra.Command{
			Use: "preview <theme>", Short: "See a theme in the gallery", Args: cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error { return preview(shop(), args[0]) },
		},
	)
	root.SetContext(context.Background())
	return root
}

// give prints only the code on stdout, so a script can use it.
func give(ctx context.Context, shop giftshop.Shop, name, person string) error {
	code, err := shop.Give(ctx, name, person)
	if err != nil {
		return err
	}
	fmt.Println(code)
	fmt.Fprintln(os.Stderr, "Checking if the code already works...")
	return waitFor(ctx, code)
}

// waitFor opens the gift as any Elo would.
func waitFor(ctx context.Context, code gift.Code) error {
	shelf := github.NewGifts("gift", github.Address)
	var problem error
	for range attempts {
		if _, _, problem = gift.Take(ctx, shelf, code); problem == nil {
			return nil
		}
		time.Sleep(pause)
	}
	return fmt.Errorf("the gift is published, but it does not open yet: %w", problem)
}

func show(shop giftshop.Shop) error {
	given, err := shop.List()
	if err != nil {
		return err
	}
	fmt.Printf(giftRow, "CODE", "PERSON", "THEME", "DAY")
	for _, one := range given {
		fmt.Printf(giftRow, one.Code, one.Owner, one.Theme, one.Day)
	}
	return nil
}

// preview shows the theme first, and then the others to compare.
func preview(shop giftshop.Shop, name string) error {
	chosen, err := shop.Theme(strings.TrimSpace(name))
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(gallery.New(append(theme.Catalog{chosen}, theme.All()...))).Run()
	return err
}
