//go:build e2e

package datadog

import "testing"

func TestMergeQueueFailureEvent(t *testing.T) {
	t.Fatal("intentional failure to verify merge queue failure event collection")
}
