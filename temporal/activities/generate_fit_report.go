package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/wricardo/jobseek/graph/model"
)

type FitReportActivity struct{}

type FitReportInput struct {
	Job       *model.Job
	Candidate *model.Candidate
}

type FitReportResult struct {
	Score         int    `json:"score"`
	DetailsTxt    string `json:"details_txt"`
	YearsExpMatch bool   `json:"years_exp_match"`
}

func (a *FitReportActivity) GenerateFitReport(ctx context.Context, input FitReportInput) (*FitReportResult, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	client := anthropic.NewClient()

	prompt := fmt.Sprintf(`You are a technical recruiter evaluating candidate fit for a job.

Job Title: %s
Job Description: %s

Candidate Resume:
%s

Respond with a JSON object only (no markdown, no extra text):
{
  "score": <0-100 integer fit score>,
  "details_txt": "<2-3 sentence explanation of fit>",
  "years_exp_match": <true if candidate has enough years of experience, false otherwise>
}`,
		input.Job.Title,
		input.Job.JobDescription,
		input.Candidate.ResumeTxt,
	)

	msg, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5_20251001,
		MaxTokens: 512,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude API error: %w", err)
	}

	var result FitReportResult
	raw := msg.Content[0].Text
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("failed to parse claude response %q: %w", raw, err)
	}

	return &result, nil
}
