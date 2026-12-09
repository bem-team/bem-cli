// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/bem-team/bem-cli/internal/mocktest"
	"github.com/bem-team/bem-cli/internal/requestflag"
)

func TestStructuredMemoryEntriesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:entries", "create",
			"--bucket-key", "bucketKey",
			"--attributes", "{invoiceNumber: INV-2041, totalAmount: 1250.5}",
			"--key", "INV-2041",
			"--kind-name", "invoice",
			"--kind-version-num", "1",
			"--file", "{inputContent: inputContent, inputType: pdf, name: name}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(structuredMemoryEntriesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:entries", "create",
			"--bucket-key", "bucketKey",
			"--attributes", "{invoiceNumber: INV-2041, totalAmount: 1250.5}",
			"--key", "INV-2041",
			"--kind-name", "invoice",
			"--kind-version-num", "1",
			"--file.input-content", "inputContent",
			"--file.input-type", "pdf",
			"--file.name", "name",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"attributes:\n" +
			"  invoiceNumber: INV-2041\n" +
			"  totalAmount: 1250.5\n" +
			"key: INV-2041\n" +
			"kindName: invoice\n" +
			"kindVersionNum: 1\n" +
			"file:\n" +
			"  inputContent: inputContent\n" +
			"  inputType: pdf\n" +
			"  name: name\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"structured-memory:entries", "create",
			"--bucket-key", "bucketKey",
		)
	})
}

func TestStructuredMemoryEntriesRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:entries", "retrieve",
			"--bucket-key", "bucketKey",
			"--kind-name", "kindName",
			"--entry-key", "entryKey",
		)
	})
}

func TestStructuredMemoryEntriesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:entries", "list",
			"--max-items", "10",
			"--bucket-key", "bucketKey",
			"--kind-name", "kindName",
			"--ending-before", "endingBefore",
			"--limit", "0",
			"--starting-after", "startingAfter",
		)
	})
}

func TestStructuredMemoryEntriesDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:entries", "delete",
			"--bucket-key", "bucketKey",
			"--kind-name", "kindName",
			"--entry-key", "entryKey",
		)
	})
}
