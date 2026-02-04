package main

import "testing"

func TestCollectSystemState(t *testing.T) {
	state, err := CollectSystemState()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if state.Host == "" {
		t.Error("host should not be empty")
	}

	if state.OS == "" {
		t.Error("OS should not be empty")
	}

	if state.CPU.Usage < 0 || state.CPU.Usage > 100 {
		t.Errorf("invalid CPU usage: %f", state.CPU.Usage)
	}

	if state.Memory.TotalMB == 0 {
		t.Error("memory total should be > 0")
	}

	if len(state.Disk) == 0 {
		t.Error("should have at least one disk")
	}
}
