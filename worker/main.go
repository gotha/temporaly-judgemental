package main

import (
	"log"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/gotha/temporaly-judgemental/activities"
	"github.com/gotha/temporaly-judgemental/workflows"
)

func main() {
	// Create the client object just once per process
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create Temporal client", err)
	}
	defer c.Close()

	// Create worker for the task queue
	w := worker.New(c, "daily-processing-queue", worker.Options{})

	// Register workflow and activities
	w.RegisterWorkflow(workflows.LLMAsAJudgeDailyProcessingWorkflow)
	w.RegisterActivityWithOptions(activities.EventListener, activity.RegisterOptions{
		Name: "event-listener",
	})
	w.RegisterActivityWithOptions(activities.EventProcessor, activity.RegisterOptions{
		Name: "event-processor",
	})
	w.RegisterActivityWithOptions(activities.Reporter, activity.RegisterOptions{
		Name: "reporter",
	})

	// Start listening to the task queue
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
