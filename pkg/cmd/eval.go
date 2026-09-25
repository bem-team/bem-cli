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

var evalTriggerEvaluation = requestflag.WithInnerFlags(cli.Command{
	Name:    "trigger-evaluation",
	Usage:   "**Queue evaluation jobs for a batch of transformations.**",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]string]{
			Name:     "transformation-id",
			Usage:    "Transformation IDs to evaluate. Up to 100 per request.",
			Required: true,
			BodyPath: "transformationIDs",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "evaluation-function-version",
			BodyPath: "evaluationFunctionVersion",
		},
		&requestflag.Flag[string]{
			Name:     "evaluation-version",
			Usage:    "Optional evaluation version (`0.1.0-gemini` or `0.2.0`). When omitted the\nserver's default evaluation version is used. Mutually exclusive with\n`evaluationFunctionVersion`.",
			BodyPath: "evaluationVersion",
		},
	},
	Action:          handleEvalTriggerEvaluation,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"evaluation-function-version": {
		&requestflag.InnerFlag[string]{
			Name:       "evaluation-function-version.id",
			Usage:      "Unique identifier of function. Provide either id or name, not both.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "evaluation-function-version.name",
			Usage:      "Name of function. Must be UNIQUE on a per-environment basis. Provide either id or name, not both.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "evaluation-function-version.version-num",
			Usage:      "Version number of function.",
			InnerField: "versionNum",
		},
	},
})

func handleEvalTriggerEvaluation(ctx context.Context, cmd *cli.Command) error {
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

	params := bem.EvalTriggerEvaluationParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Eval.TriggerEvaluation(ctx, params, options...)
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
		Title:          "eval trigger-evaluation",
		Transform:      transform,
	})
}
