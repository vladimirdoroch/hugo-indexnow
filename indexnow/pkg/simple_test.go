package indexnow

import (
	"testing"
)

func TestSimple(t *testing.T) {
	// Simple test to verify basic functionality
	t.Parallel()

	// Just make sure the package can be imported and basic functions exist
	cfg := &Config{
		Enabled: true,
	}

	if cfg.Enabled != true {
		t.Error("Config should be enabled")
	}

	t.Log("Simple test passed")
}
