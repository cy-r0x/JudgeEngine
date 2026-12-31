package cmd

import "testing"

// The same example is in the server's handlers/cluster/register_node_test.go.
// If one side changes how it signs, one of the two tests fails.
func TestSignNodeMatchesServer(t *testing.T) {
	got := signNode([]byte(`{"targets":["10.0.0.1:8080"]}`), "1700000000", "test-key")
	if want := "b90581f9dc0b151e54c8beeaf62c8118f298cb2b45d2f7f4997d38a5df88e86a"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
