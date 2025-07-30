package workflows

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func LLMAsAJudgeDailyProcessingWorkflow(ctx workflow.Context) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting daily processing workflow")

	// Configure activity options
	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    10 * time.Minute,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	// Run activities sequentially
	var result string

	err := workflow.ExecuteActivity(ctx, "event-listener").Get(ctx, &result)
	if err != nil {
		logger.Error("Event listener failed", "error", err)
		return "", err
	}

	err = workflow.ExecuteActivity(ctx, "event_processor").Get(ctx, &result)
	if err != nil {
		logger.Error("Event processor failed", "error", err)
		return "", err
	}

	err = workflow.ExecuteActivity(ctx, "reporter").Get(ctx, &result)
	if err != nil {
		logger.Error("Reporter failed", "error", err)
		return "", err
	}

	return "Daily processing completed successfully", nil
}
