package cmd

import (
	"context"
	"fmt"

	"github.com/krishnaduttPanchagnula/dashboard-migrator/internal/migrator"
	"github.com/spf13/cobra"
)

var (
	region        string
	from          string
	to            string
	fromFile      string
	fromFolder    string
	output        string
	datasourceUID string
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate dashboards",
	Long:  `Migrate dashboards from AWS to Grafana or locally.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		// Apply custom datasource UID if provided
		if datasourceUID != "" {
			migrator.DefaultCloudWatchDatasource.UID = datasourceUID
		}

		// Case 1: Migrate from AWS
		if from == "aws" && to == "grafana" {
			if region == "" {
				// Default or let SDK handle
			}
			return migrator.MigrateFromAWS(ctx, region)
		}

		// Case 2: Migrate from File
		if fromFile != "" {
			return migrator.MigrateFromFile(ctx, fromFile, output)
		}

		// Case 3: Migrate from Folder
		if fromFolder != "" {
			return migrator.MigrateFromFolder(ctx, fromFolder, output)
		}

		return fmt.Errorf("invalid arguments provided, please check help")
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	migrateCmd.Flags().StringVar(&region, "region", "", "AWS Region")
	migrateCmd.Flags().StringVar(&from, "from", "", "Source (e.g., aws)")
	migrateCmd.Flags().StringVar(&to, "to", "", "Destination (e.g., grafana)")
	migrateCmd.Flags().StringVar(&fromFile, "from-file", "", "Path to source dashboard file")
	migrateCmd.Flags().StringVar(&fromFolder, "from-folder", "", "Path to source dashboard folder")
	migrateCmd.Flags().StringVar(&output, "output", "", "Path to output file or folder")
	migrateCmd.Flags().StringVar(&datasourceUID, "datasource-uid", "", "Grafana CloudWatch datasource UID (default: ${DS_CLOUDWATCH})")
}
