package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
)

type DashboardClient interface {
	ListDashboards(ctx context.Context) ([]string, error)
	GetDashboard(ctx context.Context, name string) (string, error)
}

type cloudwatchClient struct {
	svc *cloudwatch.Client
}

func NewDashboardClient(ctx context.Context, region string) (DashboardClient, error) {
	opts := []func(*config.LoadOptions) error{}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	return &cloudwatchClient{
		svc: cloudwatch.NewFromConfig(cfg),
	}, nil
}

func (c *cloudwatchClient) ListDashboards(ctx context.Context) ([]string, error) {
	var dashboardNames []string
	paginator := cloudwatch.NewListDashboardsPaginator(c.svc, &cloudwatch.ListDashboardsInput{})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get dashboard page: %v", err)
		}
		for _, db := range page.DashboardEntries {
			if db.DashboardName != nil {
				dashboardNames = append(dashboardNames, *db.DashboardName)
			}
		}
	}
	return dashboardNames, nil
}

func (c *cloudwatchClient) GetDashboard(ctx context.Context, name string) (string, error) {
	out, err := c.svc.GetDashboard(ctx, &cloudwatch.GetDashboardInput{
		DashboardName: aws.String(name),
	})
	if err != nil {
		return "", fmt.Errorf("failed to get dashboard body: %v", err)
	}
	if out.DashboardBody == nil {
		return "", fmt.Errorf("dashboard body is nil")
	}
	return *out.DashboardBody, nil
}
