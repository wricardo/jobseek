package graph

import (
	"sync"

	"github.com/wricardo/jobseek/graph/model"
	"go.temporal.io/sdk/client"
)

type Resolver struct {
	mu             sync.RWMutex
	jobs           map[string]*model.Job
	candidates     map[string]*model.Candidate
	reports        map[string]*model.JobFitReport
	TemporalClient client.Client
}

func NewResolver() *Resolver {
	return &Resolver{
		jobs:       make(map[string]*model.Job),
		candidates: make(map[string]*model.Candidate),
		reports:    make(map[string]*model.JobFitReport),
	}
}
