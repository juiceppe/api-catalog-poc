package main

import (
	"errors"
	"fmt"

	"github.com/goose-org/catalog-lib/catalog"
	"github.com/spf13/cobra"
)

func init() { rootCmd.AddCommand(catalogInfoCmd) }

var catalogInfoCmd = &cobra.Command{
	Use:   "catalog-info <id>",
	Short: "Print the Backstage catalog-info.yaml for one API",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		api, err := store.Get(cmd.Context(), args[0])
		if errors.Is(err, catalog.ErrNotFound) {
			return fmt.Errorf("no API with id %q", args[0])
		}
		if err != nil {
			return err
		}
		fmt.Print(catalog.BuildCatalogInfoYAML(*api))
		return nil
	},
}
