package main

import (
	"log"

	temporalclient "github.com/wricardo/jobseek/temporal/client"
	"github.com/wricardo/jobseek/temporal/activities"
	"github.com/wricardo/jobseek/temporal/workflows"
	"go.temporal.io/sdk/worker"
)

func main() {
	c, err := temporalclient.New()
	if err != nil {
		log.Fatal("unable to create Temporal client:", err)
	}
	defer c.Close()

	w := worker.New(c, temporalclient.TaskQueue, worker.Options{})

	w.RegisterWorkflow(workflows.CreateJobFitReport)
	w.RegisterWorkflow(workflows.SendDailyReport)
	w.RegisterActivity(&activities.FitReportActivity{})
	w.RegisterActivity(&activities.EmailActivity{})

	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatal("worker error:", err)
	}
}
