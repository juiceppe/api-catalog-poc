package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/goose-org/catalog-lib/catalog"
	"github.com/goose-org/catalog-lib/scoring"
	"github.com/goose-org/catalog-lib/spec"
	"github.com/spf13/cobra"
)

var (
	cName, cType, cOwner, cDataType, cEnv, cLifecycle, cDescription, cSpecFile string
)

func init() {
	f := createCmd.Flags()
	f.StringVar(&cName, "name", "", "kebab-case catalog name (required)")
	f.StringVar(&cType, "type", "", "openapi|graphql|grpc|asyncapi (inferred from --spec-file if set)")
	f.StringVar(&cOwner, "owner", "", "owning team (required)")
	f.StringVar(&cDataType, "data-type", "internal", "public|internal|restricted|secret")
	f.StringVar(&cEnv, "env", "development", "development|staging|production")
	f.StringVar(&cLifecycle, "lifecycle", "experimental", "experimental|beta|live|deprecated")
	f.StringVar(&cDescription, "description", "", "short description")
	f.StringVar(&cSpecFile, "spec-file", "", "optional spec file to attach + parse")
	rootCmd.AddCommand(createCmd)
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Register a new API (optionally attaching a spec file)",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}

		in := catalog.CreateAPIInput{
			Name:        cName,
			Type:        catalog.APIType(cType),
			Owner:       cOwner,
			DataType:    catalog.DataType(cDataType),
			Environment: catalog.Environment(cEnv),
			Description: cDescription,
			Lifecycle:   catalog.Lifecycle(cLifecycle),
		}

		source := catalog.SourceSelfService
		var specOut *catalog.APISpec
		if cSpecFile != "" {
			raw, err := os.ReadFile(cSpecFile)
			if err != nil {
				return fmt.Errorf("read spec file: %w", err)
			}
			parsed, err := spec.ParseSpec(string(raw), filepath.Base(cSpecFile))
			if err != nil {
				return fmt.Errorf("parse spec: %w", err)
			}
			in.Type = parsed.APIType
			source = catalog.SourceLegacyUpload
			specOut = &catalog.APISpec{
				Raw:           parsed.Raw,
				Format:        string(parsed.FileFormat),
				Title:         parsed.Title,
				Version:       parsed.Version,
				Description:   parsed.Description,
				EndpointCount: parsed.EndpointCount,
				EndpointLabel: parsed.EndpointLabel,
			}
		}

		if errs := catalog.Validate(in); len(errs) > 0 {
			for field, msg := range errs {
				fmt.Fprintf(os.Stderr, "  %s: %s\n", field, msg)
			}
			return fmt.Errorf("validation failed")
		}

		api := catalog.API{
			ID:          catalog.BuildAPIID(in.Name, in.Owner, in.Environment),
			Name:        in.Name,
			Type:        in.Type,
			Owner:       in.Owner,
			DataType:    in.DataType,
			Environment: in.Environment,
			Description: in.Description,
			Lifecycle:   in.Lifecycle,
			Source:      source,
			Spec:        specOut,
			CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		}
		api.Quality = scoring.Score(api).Score

		if err := store.Create(cmd.Context(), api); err != nil {
			if errors.Is(err, catalog.ErrDuplicate) {
				return fmt.Errorf("an API named %q (owner %q, env %q) already exists",
					in.Name, in.Owner, in.Environment)
			}
			return err
		}
		fmt.Printf("created %s (quality %d)\n", api.ID, api.Quality)
		return nil
	},
}
