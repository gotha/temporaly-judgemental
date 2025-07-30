package activities

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/activity"
)

func Reporter(ctx context.Context) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Generating reports...")

	// Your reporting logic here
	fmt.Println("Generating daily reports...")

	return "Reports generated successfully", nil
}
