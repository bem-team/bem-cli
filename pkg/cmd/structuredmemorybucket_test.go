// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/bem-team/bem-cli/internal/mocktest"
)

func TestStructuredMemoryBucketsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:buckets", "create",
			"--key", "supplier-1042",
			"--display-name", "Supplier 1042",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"key: supplier-1042\n" +
			"displayName: Supplier 1042\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"structured-memory:buckets", "create",
		)
	})
}

func TestStructuredMemoryBucketsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:buckets", "retrieve",
			"--bucket-key", "bucketKey",
		)
	})
}

func TestStructuredMemoryBucketsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:buckets", "list",
			"--max-items", "10",
			"--ending-before", "endingBefore",
			"--limit", "0",
			"--starting-after", "startingAfter",
		)
	})
}

func TestStructuredMemoryBucketsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"structured-memory:buckets", "delete",
			"--bucket-key", "bucketKey",
		)
	})
}
