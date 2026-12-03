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

var structuredMemoryBucketsCreate = cli.Command{
	Name:    "create",
	Usage:   "Create a Memory Bucket",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "key",
			Usage:    "Key of the bucket: 1 to 128 letters, digits, underscores, or hyphens. A live bucket with the same key returns `409` with `MEMORY_BUCKET_KEY_TAKEN`.",
			Required: true,
			BodyPath: "key",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "Optional human-readable name of the bucket.",
			BodyPath: "displayName",
		},
	},
	Action:          handleStructuredMemoryBucketsCreate,
	HideHelpCommand: true,
}

var structuredMemoryBucketsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get a Memory Bucket",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
	},
	Action:          handleStructuredMemoryBucketsRetrieve,
	HideHelpCommand: true,
}

var structuredMemoryBucketsList = cli.Command{
	Name:    "list",
	Usage:   "List Memory Buckets",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "ending-before",
			Usage:     "Cursor: return buckets whose `key` sorts before this bucket key.",
			QueryPath: "endingBefore",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of buckets to return: 1 to 200. Default 50.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "starting-after",
			Usage:     "Cursor: return buckets whose `key` sorts after this bucket key.",
			QueryPath: "startingAfter",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleStructuredMemoryBucketsList,
	HideHelpCommand: true,
}

var structuredMemoryBucketsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete a bucket and every live entry in it. The bucket key becomes free for a\nnew bucket.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bucket-key",
			Required:  true,
			PathParam: "bucketKey",
		},
	},
	Action:          handleStructuredMemoryBucketsDelete,
	HideHelpCommand: true,
}

func handleStructuredMemoryBucketsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := bem.StructuredMemoryBucketNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Buckets.New(ctx, params, options...)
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
		Title:          "structured-memory:buckets create",
		Transform:      transform,
	})
}

func handleStructuredMemoryBucketsRetrieve(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.StructuredMemory.Buckets.Get(ctx, cmd.Value("bucket-key").(string), options...)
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
		Title:          "structured-memory:buckets retrieve",
		Transform:      transform,
	})
}

func handleStructuredMemoryBucketsList(ctx context.Context, cmd *cli.Command) error {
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

	params := bem.StructuredMemoryBucketListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.StructuredMemory.Buckets.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:buckets list",
			Transform:      transform,
		})
	} else {
		iter := client.StructuredMemory.Buckets.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "structured-memory:buckets list",
			Transform:      transform,
		})
	}
}

func handleStructuredMemoryBucketsDelete(ctx context.Context, cmd *cli.Command) error {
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
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	return client.StructuredMemory.Buckets.Delete(ctx, cmd.Value("bucket-key").(string), options...)
}
