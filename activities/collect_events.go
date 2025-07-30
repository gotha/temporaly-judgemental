package activities

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/activity"
)

func EventListener(ctx context.Context) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Running event listener...")

	// Your event listening logic here
	fmt.Println("Collecting events...")

	return "Events collected successfully", nil
}
