package main

import (
	"errors"
	"fmt"

	"github.com/goose-org/catalog-lib/catalog"
	"github.com/spf13/cobra"
)

func init() { rootCmd.AddCommand(deleteCmd) }

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Remove one API from the catalogue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		err = store.Delete(cmd.Context(), args[0])
		if errors.Is(err, catalog.ErrNotFound) {
			return fmt.Errorf("no API with id %q", args[0])
		}
		if err != nil {
			return err
		}
		fmt.Printf("deleted %s\n", args[0])
		return nil
	},
}
