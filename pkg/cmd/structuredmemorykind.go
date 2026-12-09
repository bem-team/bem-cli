// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/bem-team/bem-cli/internal/apiquery"
	"github.com/bem-team/bem-cli/internal/requestflag"
	"github.com/bem-team/bem-go-sdk"
	"github.com/bem-team/bem-go-sdk/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var structuredMemoryKindsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create a kind and its version 1.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:     "attributes-schema",
			Usage:    "JSON Schema that the `attributes` of every entry of version 1 must match.\nThe root must be an object, and the schema follows the same rules as an\nExtract function's `outputSchema`. A schema that breaks these rules returns\n`400` with `MEMORY_REQUEST_INVALID`, and `error` names `attributesSchema`.\n\nResponses return the schema's object keys in storage order, which can\ndiffer from the order you sent.",
			Required: true,
			BodyPath: "attributesSchema",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name of the kind: 1 to 128 letters, digits, underscores, or hyphens. A kind with the same name returns `409` with `MEMORY_KIND_NAME_TAKEN`.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "file",
			Usage:    "The file rule of a kind version. When a version has a file rule, every entry\nof that version holds exactly one file, of a type that `inputTypes` lists.\nA rule with no `inputTypes`, an empty `inputTypes`, or any other member\nreturns `400` with `MEMORY_REQUEST_INVALID`.",
			BodyPath: "file",
		},
	},
	Action:          handleStructuredMemoryKindsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"file": {
		&requestflag.InnerFlag[[]string]{
			Name:       "file.input-types",
			Usage:      "Entry file types that this version accepts: one or more. `jfif` and `jpg`\nare accepted as `jpeg`.",
			InnerField: "inputTypes",
		},
	},
})

var structuredMemoryKindsList = cli.Command{
	Name:    "list",
	Usage:   "List Memory Kinds",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "ending-before",
			Usage:     "Cursor: return kinds whose `name` sorts before this kind name.",
			QueryPath: "endingBefore",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of kinds to return: 1 to 100. Default 50.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "starting-after",
			Usage:     "Cursor: return kinds whose `name` sorts after this kind name.",
			QueryPath: "startingAfter",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleStructuredMemoryKindsList,
	HideHelpCommand: true,
}

func handleStructuredMemoryKindsCreate(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := bem.StructuredMemoryKindNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Kinds.New(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "structured-memory:kinds create",
		Transform:      transform,
	})
}

func handleStructuredMemoryKindsList(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := bem.StructuredMemoryKindListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.StructuredMemory.Kinds.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:kinds list",
			Transform:      transform,
		})
	} else {
		iter := client.StructuredMemory.Kinds.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:kinds list",
			Transform:      transform,
		})
	}
}
