package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sashabaranov/go-openai"
	"github.com/stretchr/testify/assert"
)

func TestAIService_ParseTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"choices": [
				{
					"message": {
						"content": "{\"title\":\"Test Task\",\"description\":\"This is a test task\",\"due_date\":\"2025-12-31T00:00:00Z\",\"priority\":\"high\",\"tags\":[\"test\"]}"
					}
				}
			]
		}`))
	}))
	defer server.Close()

	config := openai.DefaultConfig("test")
	config.BaseURL = server.URL + "/v1"
	client := openai.NewClientWithConfig(config)

	aiService := &AIService{
		client: client,
		cache:  make(map[string]interface{}),
	}

	parsedTask, err := aiService.ParseTask(context.Background(), "Test Task")

	assert.NoError(t, err)
	assert.NotNil(t, parsedTask)
	assert.Equal(t, "Test Task", parsedTask.Title)
	assert.Equal(t, "This is a test task", parsedTask.Description)
	assert.Equal(t, "2025-12-31T00:00:00Z", parsedTask.DueDate)
	assert.Equal(t, "high", parsedTask.Priority)
	assert.Equal(t, []string{"test"}, parsedTask.Tags)
}