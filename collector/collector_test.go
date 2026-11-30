package collector

import (
	"testing"
)

func TestCheckHealth(t *testing.T) {
	cli, err := GetClient()
	if err != nil {
		t.Fatalf("Failed to create Docker client: %v", err)
	}

	err = CheckHealth(cli)
	if err != nil {
		t.Errorf("Health check failed: %v", err)
	}
}
