// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/bem-team/bem-cli/internal/mocktest"
	"github.com/bem-team/bem-cli/internal/requestflag"
)

func TestEvalTriggerEvaluation(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"eval", "trigger-evaluation",
			"--transformation-id", "tr_01HXAB...",
			"--transformation-id", "tr_01HXCD...",
			"--evaluation-function-version", "{id: id, name: name, versionNum: 0}",
			"--evaluation-version", "0.1.0-gemini",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(evalTriggerEvaluation)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"eval", "trigger-evaluation",
			"--transformation-id", "tr_01HXAB...",
			"--transformation-id", "tr_01HXCD...",
			"--evaluation-function-version.id", "id",
			"--evaluation-function-version.name", "name",
			"--evaluation-function-version.version-num", "0",
			"--evaluation-version", "0.1.0-gemini",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"transformationIDs:\n" +
			"  - tr_01HXAB...\n" +
			"  - tr_01HXCD...\n" +
			"evaluationFunctionVersion:\n" +
			"  id: id\n" +
			"  name: name\n" +
			"  versionNum: 0\n" +
			"evaluationVersion: 0.1.0-gemini\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"eval", "trigger-evaluation",
		)
	})
}
