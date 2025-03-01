package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"ai-task-manager/internal/models"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type AIService struct {
	client *genai.GenerativeModel
	cache  map[string]interface{}
	mu     sync.RWMutex
}

type ParsedTask struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	DueDate     string   `json:"due_date"`
	Priority    string   `json:"priority"`
	Tags        []string `json:"tags"`
}

func NewAIService() *AIService {
	apiKey := os.Getenv("GEMINI_API_KEY")
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		panic(err)
	}
	model := client.GenerativeModel("gemini-1.5-flash")
	return &AIService{
		client: model,
		cache:  make(map[string]interface{}),
	}
}

func (s *AIService) getFromCache(key string) (*ParsedTask, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.cache[key]
	if !ok {
		return nil, false
	}
	return val.(*ParsedTask), true
}

func (s *AIService) setToCache(key string, value *ParsedTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[key] = value
}

func (s *AIService) ParseTask(ctx context.Context, naturalText string) (*ParsedTask, error) {
	if cached, ok := s.getFromCache(naturalText); ok {
		return cached, nil
	}

	prompt := fmt.Sprintf(`Parse this task description into a structured format:
"%s"

Return JSON with: title, description, due_date (ISO format or null), priority (low/medium/high), tags (array)`, naturalText)

	resp, err := s.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	var parsedTask ParsedTask
	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates found in AI response")
	}
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].(genai.Text)), &parsedTask); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	s.setToCache(naturalText, &parsedTask)
	return &parsedTask, nil
}

type PrioritySuggestion struct {
	Priority  string `json:"priority"`
	Reasoning string `json:"reasoning"`
}

func (s *AIService) SuggestPriority(ctx context.Context, title, description, dueDate string) (*PrioritySuggestion, error) {
	prompt := fmt.Sprintf(`Analyze the following task details and suggest a priority (low, medium, or high) with a brief reasoning.
Title: "%s"
Description: "%s"
Due Date: "%s"

Return JSON with: priority, reasoning`, title, description, dueDate)

	resp, err := s.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	var suggestion PrioritySuggestion
	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates found in AI response")
	}
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].(genai.Text)), &suggestion); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return &suggestion, nil
}

type Subtask struct {
	Title         string `json:"title"`
	EstimatedTime string `json:"estimated_time"`
}

func (s *AIService) BreakdownTask(ctx context.Context, taskDescription string) ([]Subtask, error) {
	prompt := fmt.Sprintf(`Break down the following complex task into smaller, actionable subtasks with estimated completion times.
Task: "%s"

Return a JSON array of objects, each with: title, estimated_time`, taskDescription)

	resp, err := s.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	var subtasks []Subtask
	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates found in AI response")
	}
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].(genai.Text)), &subtasks); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return subtasks, nil
}

type SmartSearchResponse struct {
	Explanation string             `json:"explanation"`
	Filters     models.TaskFilters `json:"filters"`
}

func (s *AIService) SmartSearch(ctx context.Context, query string) (*SmartSearchResponse, error) {
	prompt := fmt.Sprintf(`Interpret the following user query to find tasks. Today's date is %s.
Query: "%s"

Return a JSON object with two keys:
1. "explanation": A natural language summary of what you are searching for.
2. "filters": A JSON object with the following optional keys for filtering:
   - "status": An array of statuses ('todo', 'in_progress', 'done').
   - "priority": An array of priorities ('low', 'medium', 'high').
   - "start_date": The start of a date range in ISO 8601 format.
   - "end_date": The end of a date range in ISO 8601 format.
   - "keywords": A string of keywords from the query.

Example: "what do I need to do this week" might return filters for status "todo" and "in_progress" and a date range for the current week.
Example: "show me urgent completed tasks" might return filters for priority "high" and status "done".`, time.Now().Format(time.RFC3339), query)

	resp, err := s.client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	var searchResponse SmartSearchResponse
	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates found in AI response")
	}
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].(genai.Text)), &searchResponse); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return &searchResponse, nil
}
