// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/bem-team/bem-cli/internal/mocktest"
	"github.com/bem-team/bem-cli/internal/requestflag"
)

func TestStructuredMemoryKindsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds", "create",
			"--attributes-schema", "{type: object, properties: {invoiceNumber: {type: string}, totalAmount: {type: number}}, required: [invoiceNumber, totalAmount]}",
			"--name", "invoice",
			"--file", "{inputTypes: [pdf]}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(structuredMemoryKindsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds", "create",
			"--attributes-schema", "{type: object, properties: {invoiceNumber: {type: string}, totalAmount: {type: number}}, required: [invoiceNumber, totalAmount]}",
			"--name", "invoice",
			"--file.input-types", "[pdf]",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"attributesSchema:\n" +
			"  type: object\n" +
			"  properties:\n" +
			"    invoiceNumber:\n" +
			"      type: string\n" +
			"    totalAmount:\n" +
			"      type: number\n" +
			"  required:\n" +
			"    - invoiceNumber\n" +
			"    - totalAmount\n" +
			"name: invoice\n" +
			"file:\n" +
			"  inputTypes:\n" +
			"    - pdf\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"structured-memory:kinds", "create",
		)
	})
}

func TestStructuredMemoryKindsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:kinds", "list",
			"--max-items", "10",
			"--ending-before", "endingBefore",
			"--limit", "0",
			"--starting-after", "startingAfter",
		)
	})
}
