package main

import (
	"fmt"
	"os"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Set OPENAI_API_KEY")
		return
	}

	fmt.Println("Collecting system state...")
	state, err := CollectSystemState()
	if err != nil {
		panic(err)
	}

	fmt.Println("Sending to ChatGPT...")
	diagnosis, err := SendToGPT(apiKey, state)
	if err != nil {
		panic(err)
	}

	fmt.Println("\n===== SRE DIAGNOSIS =====")
	fmt.Println(diagnosis)
}
