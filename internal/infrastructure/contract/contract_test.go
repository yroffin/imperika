package contract

import (
	"os"
	"testing"
)

const file = "../../../web/src/api/contract.ts"

// With UPDATE_CONTRACT=1 (make contract), writes the file instead of checking it.
func TestTheContractIsUpToDate(t *testing.T) {
	want, err := TypeScript()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_CONTRACT") == "1" {
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != want {
		t.Errorf("web/src/api/contract.ts is not what the server sends: run `make contract` (%v)", err)
	}
}
