package main

import (
	"context"
	"log"
	"time"

	"github.com/gotha/temporaly-judgemental/workflows"

	"go.temporal.io/sdk/client"
)

func main() {
	// Create the client
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create Temporal client", err)
	}
	defer c.Close()

	// Create schedule
	scheduleHandle, err := c.ScheduleClient().Create(context.Background(), client.ScheduleOptions{
		ID: "daily-processing-schedule",
		Spec: client.ScheduleSpec{
			Intervals: []client.ScheduleIntervalSpec{
				{
					Every: 24 * time.Hour,
				},
			},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        "daily-processing-workflow",
			Workflow:  workflows.LLMAsAJudgeDailyProcessingWorkflow,
			TaskQueue: "daily-processing-queue",
		},
	})
	if err != nil {
		log.Fatalln("Unable to create schedule", err)
	}

	log.Printf("Schedule created successfully: %s", scheduleHandle.GetID())
}
