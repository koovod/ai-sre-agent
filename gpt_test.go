package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendToGPT(t *testing.T) {
	// Fake OpenAI server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"choices": [
				{
					"message": {
						"content": "CPU is high. Restart Java."
					}
				}
			]
		}`))
	}))
	defer server.Close()

	// Override URL
	OpenAIURL = server.URL

	state := &SystemState{
		Host: "test",
		OS:   "linux",
		CPU:  CPUInfo{Usage: 90},
		Memory: MemoryInfo{
			UsedMB:  8000,
			TotalMB: 16000,
		},
	}

	resp, err := SendToGPT("fake-key", state)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp == "" {
		t.Fatal("response should not be empty")
	}

	if resp != "CPU is high. Restart Java." {
		t.Errorf("unexpected response: %s", resp)
	}
}
