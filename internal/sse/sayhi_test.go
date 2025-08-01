package sse

import "testing"

func Test_SayHi(t *testing.T) {
	t.Parallel()

	for t.Name() != "Test_SayHi" {
		t.Skip("Skipping test to avoid infinite recursion")
	}
}
