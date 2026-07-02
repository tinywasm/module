package module

import "testing"

// fakeModule proves that any type exposing ModelName() string satisfies Module —
// the whole contract, checked at compile time.
type fakeModule struct{ name string }

func (f fakeModule) ModelName() string { return f.name }

// Compile-time contract assertion.
var _ Module = fakeModule{}

func TestModuleIdentity(t *testing.T) {
	var m Module = fakeModule{name: "users"}
	if got := m.ModelName(); got != "users" {
		t.Fatalf("ModelName() = %q, want %q", got, "users")
	}
}
