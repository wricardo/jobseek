package workflows

import (
	"github.com/wricardo/jobseek/temporal/activities"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"time"
)

type CreateJobFitReportInput = activities.FitReportInput
type CreateJobFitReportResult = activities.FitReportResult

func CreateJobFitReport(ctx workflow.Context, input CreateJobFitReportInput) (*CreateJobFitReportResult, error) {
	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	})

	var act *activities.FitReportActivity
	var result activities.FitReportResult
	if err := workflow.ExecuteActivity(actCtx, act.GenerateFitReport, input).Get(ctx, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
