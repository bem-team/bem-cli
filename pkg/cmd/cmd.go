// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bem-team/bem-cli/internal/autocomplete"
	"github.com/bem-team/bem-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "bem",
		Usage:     "CLI for the bem API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name:    "api-key",
				Usage:   "Authenticate using API Key in request header",
				Sources: cli.EnvVars("BEM_API_KEY"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "functions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&functionsCreate,
					&functionsRetrieve,
					&functionsUpdate,
					&functionsList,
					&functionsDelete,
					&functionsCompareMetrics,
					&functionsEstimateReviewRequirements,
					&functionsGetMetrics,
				},
			},
			{
				Name:     "functions:copy",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&functionsCopyCreate,
				},
			},
			{
				Name:     "functions:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&functionsVersionsRetrieve,
					&functionsVersionsList,
				},
			},
			{
				Name:     "functions:regression",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&functionsRegressionApplyCorrections,
					&functionsRegressionRun,
				},
			},
			{
				Name:     "calls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callsRetrieve,
					&callsList,
					&callsRetrieveTrace,
				},
			},
			{
				Name:     "errors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&errorsRetrieve,
					&errorsList,
				},
			},
			{
				Name:     "outputs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&outputsRetrieve,
					&outputsList,
				},
			},
			{
				Name:     "workflows",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&workflowsCreate,
					&workflowsRetrieve,
					&workflowsUpdate,
					&workflowsList,
					&workflowsDelete,
					&workflowsCall,
					&workflowsCopy,
				},
			},
			{
				Name:     "workflows:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&workflowsVersionsRetrieve,
					&workflowsVersionsList,
				},
			},
			{
				Name:     "infer-schema",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&inferSchemaCreate,
				},
			},
			{
				Name:     "collections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&collectionsCreate,
					&collectionsList,
					&collectionsDelete,
					&collectionsCountTokens,
				},
			},
			{
				Name:     "collections:items",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&collectionsItemsRetrieve,
					&collectionsItemsUpdate,
					&collectionsItemsDelete,
					&collectionsItemsAdd,
				},
			},
			{
				Name:     "events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&eventsSubmitFeedback,
				},
			},
			{
				Name:     "webhook-secret",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhookSecretCreate,
					&webhookSecretRetrieve,
					&webhookSecretRevoke,
				},
			},
			{
				Name:     "eval",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&evalTriggerEvaluation,
				},
			},
			{
				Name:     "eval:results",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&evalResultsRetrieveResults,
				},
			},
			{
				Name:     "eval:score",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&evalScoreCreate,
					&evalScoreRetrieve,
					&evalScoreCancel,
				},
			},
			{
				Name:     "fs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&fsNavigate,
				},
			},
			{
				Name:     "connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectorsCreate,
					&connectorsList,
				},
			},
			{
				Name:     "subscriptions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&subscriptionsCreate,
					&subscriptionsRetrieve,
					&subscriptionsUpdate,
					&subscriptionsList,
					&subscriptionsDelete,
				},
			},
			{
				Name:     "views",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&viewsCreate,
					&viewsRetrieve,
					&viewsUpdate,
					&viewsList,
					&viewsDelete,
					&viewsGenerateAggregationData,
					&viewsGenerateTableData,
				},
			},
			{
				Name:     "buckets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&bucketsCreate,
					&bucketsRetrieve,
					&bucketsUpdate,
					&bucketsList,
					&bucketsDelete,
				},
			},
			{
				Name:     "entities",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&entitiesUpdate,
					&entitiesBulkCreate,
					&entitiesBulkValidate,
					&entitiesRetrieveRelations,
					&entitiesRetrieveSeedStatus,
				},
			},
			{
				Name:     "entities:synonyms",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&entitiesSynonymsAdd,
					&entitiesSynonymsRemove,
				},
			},
			{
				Name:     "entity-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&entityTypesCreate,
					&entityTypesRetrieve,
					&entityTypesUpdate,
					&entityTypesDelete,
				},
			},
			{
				Name:     "knowledge-graph",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&knowledgeGraphRetrieve,
				},
			},
			{
				Name:     "structured-memory:buckets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&structuredMemoryBucketsCreate,
					&structuredMemoryBucketsRetrieve,
					&structuredMemoryBucketsList,
					&structuredMemoryBucketsDelete,
				},
			},
			{
				Name:     "structured-memory:kinds",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&structuredMemoryKindsCreate,
					&structuredMemoryKindsList,
				},
			},
			{
				Name:     "structured-memory:kinds:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&structuredMemoryKindsVersionsCreate,
					&structuredMemoryKindsVersionsRetrieve,
				},
			},
			{
				Name:     "structured-memory:entries",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&structuredMemoryEntriesCreate,
					&structuredMemoryEntriesRetrieve,
					&structuredMemoryEntriesList,
					&structuredMemoryEntriesDelete,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "bem @manpages [-o bem.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "bem.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "bem.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
