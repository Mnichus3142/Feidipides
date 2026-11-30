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

func TestGetContainers(t *testing.T) {
	cli, err := GetClient()
	if err != nil {
		t.Fatalf("Failed to create Docker client: %v", err)
	}
	defer cli.Close()

	items, err := GetContainers(cli)
	if err != nil {
		t.Fatalf("GetContainers failed: %v", err)
	}
	t.Logf("containers: %d", len(items))
}
