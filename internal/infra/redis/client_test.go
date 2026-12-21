package redis

import "testing"

func TestCloseNilClient(t *testing.T) {
	var client *Client
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	client = &Client{}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() empty client error = %v", err)
	}
}
