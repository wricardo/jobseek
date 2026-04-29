package activities

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/wricardo/jobseek/graph/model"
)

type EmailActivity struct{}

type DailyReportInput struct {
	Reports []*model.JobFitReport
}

func (a *EmailActivity) SendDailyEmail(ctx context.Context, input DailyReportInput) error {
	if len(input.Reports) == 0 {
		log.Println("[daily-report] no reports to send")
		return nil
	}

	var sb strings.Builder
	sb.WriteString("=== JobSeek Daily Fit Report ===\n\n")
	for _, r := range input.Reports {
		sb.WriteString(fmt.Sprintf(
			"Job: %s | Candidate: %s | Score: %d | YearsExpMatch: %v\n  %s\n\n",
			r.JobID, r.CandidateID, r.Score, r.YearsExpMatch, r.DetailsTxt,
		))
	}

	// POC: log instead of sending real email
	log.Printf("[daily-report] email content:\n%s", sb.String())
	return nil
}
