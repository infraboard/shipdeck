package dockerrunner

import "testing"

func TestContainerName(t *testing.T) {
	if ContainerName("abc-def") != "devops-abcdef" {
		t.Fatalf("got %s", ContainerName("abc-def"))
	}
}
