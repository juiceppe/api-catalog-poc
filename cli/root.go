package main

import (
	"github.com/goose-org/catalog-lib/catalog"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "goose",
	Short: "goose is a CLI for the goose-org API catalogue",
	Long:  "A CLI to interact with the Goose API Catalogue (talks to the backend on http://localhost:8080)",
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

// openStore returns a Store backed by the backend HTTP API. Commands only ever
// use the catalog.Store interface, so they don't care that it's HTTP.
func openStore() (catalog.Store, error) {
	return newHTTPStore(), nil
}
