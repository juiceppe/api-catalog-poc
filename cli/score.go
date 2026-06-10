package main

import (
	"errors"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/goose-org/catalog-lib/catalog"
	"github.com/goose-org/catalog-lib/scoring"
	"github.com/spf13/cobra"
)

func init() { rootCmd.AddCommand(scoreCmd) }

var scoreCmd = &cobra.Command{
	Use:   "score <id>",
	Short: "Run the 10-rule quality engine against one API",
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
		report := scoring.Score(*api)
		w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(w, "RESULT\tWEIGHT\tRULE\tDETAIL")
		for _, r := range report.Results {
			mark := "FAIL"
			if r.Passed {
				mark = "PASS"
			}
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\n", mark, r.Weight, r.Description, r.Message)
		}
		w.Flush()
		fmt.Printf("\nScore: %d / %d\n", report.Score, report.MaxScore)
		return nil
	},
}
