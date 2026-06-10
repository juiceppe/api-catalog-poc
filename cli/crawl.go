package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"text/tabwriter"

	"github.com/goose-org/catalog-lib/catalog"
	"github.com/goose-org/catalog-lib/scoring"
	"github.com/spf13/cobra"
)

func init() { rootCmd.AddCommand(crawlCmd) }

type crawlHit struct {
	score     int
	name      string
	lifecycle catalog.Lifecycle
	path      string
}

var crawlCmd = &cobra.Command{
	Use:   "crawl <path>",
	Short: "Walk a directory for catalog-info.yaml files, score each, worst-first",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var hits []crawlHit
		err := filepath.WalkDir(args[0], func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || d.Name() != "catalog-info.yaml" {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", path, err)
				return nil
			}
			api, err := catalog.ParseCatalogInfoYAML(raw)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", path, err)
				return nil
			}
			hits = append(hits, crawlHit{
				score:     scoring.Score(*api).Score,
				name:      api.Name,
				lifecycle: api.Lifecycle,
				path:      path,
			})
			return nil
		})
		if err != nil {
			return err
		}
		sort.Slice(hits, func(i, j int) bool { return hits[i].score < hits[j].score })

		w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(w, "SCORE\tNAME\tLIFECYCLE\tPATH")
		for _, h := range hits {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", h.score, h.name, h.lifecycle, h.path)
		}
		return w.Flush()
	},
}
