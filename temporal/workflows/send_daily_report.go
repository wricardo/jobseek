package workflows

import (
	"github.com/wricardo/jobseek/temporal/activities"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"time"
)

type SendDailyReportInput = activities.DailyReportInput

// SendDailyReport is registered as a Temporal cron workflow (schedule: "0 9 * * *").
func SendDailyReport(ctx workflow.Context, input SendDailyReportInput) error {
	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 2,
		},
	})

	var act *activities.EmailActivity
	return workflow.ExecuteActivity(actCtx, act.SendDailyEmail, input).Get(ctx, nil)
}
