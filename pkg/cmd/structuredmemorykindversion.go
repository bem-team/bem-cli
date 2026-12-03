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

var structuredMemoryKindsVersionsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create the next version of a kind. The new version's number is the kind's\n`latestVersionNum` plus one. Existing entries keep the version they were saved\nunder.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "kind-name",
			Required:  true,
			PathParam: "kindName",
		},
		&requestflag.Flag[any]{
			Name:     "attributes-schema",
			Usage:    "JSON Schema that the `attributes` of every entry of the new version must\nmatch. The root must be an object, and the schema follows the same rules\nas an Extract function's `outputSchema`. A schema that breaks these rules\nreturns `400` with `MEMORY_REQUEST_INVALID`, and `error` names\n`attributesSchema`.",
			Required: true,
			BodyPath: "attributesSchema",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "file",
			Usage:    "The file rule of a kind version. When a version has a file rule, every entry\nof that version holds exactly one file, of a type that `inputTypes` lists.\nA rule with no `inputTypes`, an empty `inputTypes`, or any other member\nreturns `400` with `MEMORY_REQUEST_INVALID`.",
			BodyPath: "file",
		},
	},
	Action:          handleStructuredMemoryKindsVersionsCreate,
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

var structuredMemoryKindsVersionsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get a Memory Kind Version",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "kind-name",
			Required:  true,
			PathParam: "kindName",
		},
		&requestflag.Flag[int64]{
			Name:      "version-num",
			Required:  true,
			PathParam: "versionNum",
		},
	},
	Action:          handleStructuredMemoryKindsVersionsRetrieve,
	HideHelpCommand: true,
}

func handleStructuredMemoryKindsVersionsCreate(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("kind-name") && len(unusedArgs) > 0 {
		cmd.Set("kind-name", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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

	params := bem.StructuredMemoryKindVersionNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Kinds.Versions.New(
		ctx,
		cmd.Value("kind-name").(string),
		params,
		options...,
	)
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
		Title:          "structured-memory:kinds:versions create",
		Transform:      transform,
	})
}

func handleStructuredMemoryKindsVersionsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("version-num") && len(unusedArgs) > 0 {
		cmd.Set("version-num", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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

	params := bem.StructuredMemoryKindVersionGetParams{
		KindName: cmd.Value("kind-name").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Kinds.Versions.Get(
		ctx,
		cmd.Value("version-num").(int64),
		params,
		options...,
	)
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
		Title:          "structured-memory:kinds:versions retrieve",
		Transform:      transform,
	})
}
