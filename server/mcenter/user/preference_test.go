package user

import "testing"

func TestLastNamespaceExtras(t *testing.T) {
	u := NewUser(NewCreateUserRequest())
	if u.LastNamespace() != "" {
		t.Fatal("empty")
	}
	u.SetLastNamespace(" demo ")
	if u.LastNamespace() != "demo" {
		t.Fatalf("got %q", u.LastNamespace())
	}
	u.SetLastNamespace("")
	if u.LastNamespace() != "" {
		t.Fatal("cleared")
	}
}
