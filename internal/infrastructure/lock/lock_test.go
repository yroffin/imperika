package lock

import "testing"

func TestOneServerAtATime(t *testing.T) {
	dir := t.TempDir()
	first, err := Take(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Take(dir); err == nil {
		t.Error("a second server was accepted")
	}
	first.Close()
	again, err := Take(dir)
	if err != nil {
		t.Fatalf("once the first is stopped: %v", err)
	}
	again.Close()
}
