package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

var OpenAIURL = "https://api.openai.com/v1/chat/completions"

func SendToGPT(apiKey string, state *SystemState) (string, error) {
	systemPrompt := `
Ты SRE инженер. Проанализируй состояние сервера и дай:
1. Диагноз
2. Возможные проблемы
3. Рекомендации
`

	payload := map[string]interface{}{
		"model": "gpt-4.1-mini",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": toJSON(state)},
		},
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", OpenAIURL, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	msg := result["choices"].([]interface{})[0].(map[string]interface{})["message"].(map[string]interface{})["content"].(string)

	return msg, nil
}

func toJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
