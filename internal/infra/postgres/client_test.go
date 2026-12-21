package postgres

import "testing"

func TestCloseNilDB(t *testing.T) {
	if err := Close(nil); err != nil {
		t.Fatalf("Close(nil) error = %v", err)
	}
}
