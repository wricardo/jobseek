package client

import (
	"go.temporal.io/sdk/client"
)

const TaskQueue = "jobseek-task-queue"

func New() (client.Client, error) {
	return client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
}
