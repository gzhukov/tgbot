package utils

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

const (
	DeepSeekApiUrl = "https://api.deepseek.com/chat/completions"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Choices []struct {
		Message struct {
			Role string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func DeepSeekRequest(apiKey string, question string) (string, error) {

	requestData := ChatRequest{
		Model: "deepseek-chat",
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: question,
			},
		},
	}

	// Marshal the request data to JSON
	requestBody, err := json.Marshal(requestData)
	if err != nil {
		log.Println("Error marshaling request:", err)
		return "", err
	}

	// Create a new HTTP request
	req, err := http.NewRequest(
		"POST", 
		DeepSeekApiUrl, 
		bytes.NewBuffer(requestBody),
	)
	if err != nil {
		log.Println("Error creating request:", err)
		return "", err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer " + apiKey)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error sending request:", err)
		return "", err
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading response:", err)
		return "", err
	}

	var response ChatResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Println("Error unmarshaling response:", err)
		log.Println("Raw response:", string(body))
		return "", err
	}

	return response.Choices[0].Message.Content, nil

}