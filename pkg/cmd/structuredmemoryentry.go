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

var structuredMemoryEntriesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create an entry in a bucket. The attributes must match the schema of the kind\nversion named in the body, and the kind version's file rule decides whether the\nentry holds a file.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
		&requestflag.Flag[any]{
			Name:     "attributes",
			Usage:    "Attributes of the entry. They must match the kind version's `attributesSchema`, or the request returns `400` with `MEMORY_ATTRIBUTES_INVALID`.",
			Required: true,
			BodyPath: "attributes",
		},
		&requestflag.Flag[string]{
			Name:     "key",
			Usage:    "Key of the entry: 1 to 256 letters, digits, underscores, hyphens, or\nperiods, other than `.` and `..`. A live entry of the same kind with the\nsame key in the bucket returns `409` with `MEMORY_IDENTITY_OCCUPIED`.",
			Required: true,
			BodyPath: "key",
		},
		&requestflag.Flag[string]{
			Name:     "kind-name",
			Usage:    "Name of the entry's kind. An unknown kind returns `400` with `MEMORY_KIND_NOT_FOUND`.",
			Required: true,
			BodyPath: "kindName",
		},
		&requestflag.Flag[int64]{
			Name:     "kind-version-num",
			Usage:    "Number of the kind version the attributes must match. An unknown version returns `400` with `MEMORY_KIND_VERSION_NOT_FOUND`.",
			Required: true,
			BodyPath: "kindVersionNum",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "file",
			Usage:    "File of the entry. Required when the kind version has a file rule, and\nrefused when it has none; either mistake returns `400` with\n`MEMORY_FILE_INVALID`.",
			BodyPath: "file",
		},
	},
	Action:          handleStructuredMemoryEntriesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"file": {
		&requestflag.InnerFlag[string]{
			Name:       "file.input-content",
			Usage:      "Base64-encoded file content, at most 50 MB once decoded. The bytes must be\na file of `inputType`. In the Bem CLI, use `@path/to/file` to embed the\nfile automatically.",
			InnerField: "inputContent",
		},
		&requestflag.InnerFlag[string]{
			Name:       "file.input-type",
			Usage:      "Type of an entry file. bem can add types to this list.",
			InnerField: "inputType",
		},
		&requestflag.InnerFlag[string]{
			Name:       "file.name",
			Usage:      "Name of the file, used when the file is downloaded. At most 255 bytes, with no control characters.",
			InnerField: "name",
		},
	},
})

var structuredMemoryEntriesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get a Memory Entry",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
		&requestflag.Flag[string]{
			Name:      "kind-name",
			Required:  true,
			PathParam: "kindName",
		},
		&requestflag.Flag[string]{
			Name:      "entry-key",
			Required:  true,
			PathParam: "entryKey",
		},
	},
	Action:          handleStructuredMemoryEntriesRetrieve,
	HideHelpCommand: true,
}

var structuredMemoryEntriesList = cli.Command{
	Name:    "list",
	Usage:   "List Memory Entries",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
		&requestflag.Flag[string]{
			Name:      "kind-name",
			Required:  true,
			PathParam: "kindName",
		},
		&requestflag.Flag[string]{
			Name:      "ending-before",
			Usage:     "Cursor: return entries whose `key` sorts before this entry key.",
			QueryPath: "endingBefore",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of entries to return: 1 to 100. Default 50.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "starting-after",
			Usage:     "Cursor: return entries whose `key` sorts after this entry key.",
			QueryPath: "startingAfter",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleStructuredMemoryEntriesList,
	HideHelpCommand: true,
}

var structuredMemoryEntriesDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete an entry. Its key becomes free for a new entry of the same kind in the\nbucket.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
		&requestflag.Flag[string]{
			Name:      "kind-name",
			Required:  true,
			PathParam: "kindName",
		},
		&requestflag.Flag[string]{
			Name:      "entry-key",
			Required:  true,
			PathParam: "entryKey",
		},
	},
	Action:          handleStructuredMemoryEntriesDelete,
	HideHelpCommand: true,
}

func handleStructuredMemoryEntriesCreate(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("bucket-key") && len(unusedArgs) > 0 {
		cmd.Set("bucket-key", unusedArgs[0])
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

	params := bem.StructuredMemoryEntryNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Entries.New(
		ctx,
		cmd.Value("bucket-key").(string),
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
		Title:          "structured-memory:entries create",
		Transform:      transform,
	})
}

func handleStructuredMemoryEntriesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entry-key") && len(unusedArgs) > 0 {
		cmd.Set("entry-key", unusedArgs[0])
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

	params := bem.StructuredMemoryEntryGetParams{
		BucketKey: cmd.Value("bucket-key").(string),
		KindName:  cmd.Value("kind-name").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Entries.Get(
		ctx,
		cmd.Value("entry-key").(string),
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
		Title:          "structured-memory:entries retrieve",
		Transform:      transform,
	})
}

func handleStructuredMemoryEntriesList(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := bem.StructuredMemoryEntryListParams{
		BucketKey: cmd.Value("bucket-key").(string),
	}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.StructuredMemory.Entries.List(
			ctx,
			cmd.Value("kind-name").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:entries list",
			Transform:      transform,
		})
	} else {
		iter := client.StructuredMemory.Entries.ListAutoPaging(
			ctx,
			cmd.Value("kind-name").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:entries list",
			Transform:      transform,
		})
	}
}

func handleStructuredMemoryEntriesDelete(ctx context.Context, cmd *cli.Command) error {
	client := bem.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entry-key") && len(unusedArgs) > 0 {
		cmd.Set("entry-key", unusedArgs[0])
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

	params := bem.StructuredMemoryEntryDeleteParams{
		BucketKey: cmd.Value("bucket-key").(string),
		KindName:  cmd.Value("kind-name").(string),
	}

	return client.StructuredMemory.Entries.Delete(
		ctx,
		cmd.Value("entry-key").(string),
		params,
		options...,
	)
}
