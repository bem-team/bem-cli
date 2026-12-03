// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/bem-team/bem-cli/internal/mocktest"
	"github.com/bem-team/bem-cli/internal/requestflag"
)

func TestStructuredMemoryKindsVersionsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds:versions", "create",
			"--kind-name", "kindName",
			"--attributes-schema", "{}",
			"--file", "{inputTypes: [pdf]}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(structuredMemoryKindsVersionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds:versions", "create",
			"--kind-name", "kindName",
			"--attributes-schema", "{}",
			"--file.input-types", "[pdf]",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"attributesSchema: {}\n" +
			"file:\n" +
			"  inputTypes:\n" +
			"    - pdf\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"structured-memory:kinds:versions", "create",
			"--kind-name", "kindName",
		)
	})
}

func TestStructuredMemoryKindsVersionsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds:versions", "retrieve",
			"--kind-name", "kindName",
			"--version-num", "0",
		)
	})
}
