package migrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/krishnaduttPanchagnula/dashboard-migrator/internal/aws"
	"github.com/krishnaduttPanchagnula/dashboard-migrator/internal/ui"
)

func MigrateFromAWS(ctx context.Context, region string) error {
	client, err := aws.NewDashboardClient(ctx, region)
	if err != nil {
		return fmt.Errorf("failed to init AWS client: %v", err)
	}

	fmt.Println("Fetching dashboards from AWS...")
	dashboards, err := client.ListDashboards(ctx)
	if err != nil {
		return fmt.Errorf("failed to list dashboards: %v", err)
	}

	selected, err := ui.SelectItems(dashboards)
	if err != nil {
		return fmt.Errorf("failed during selection: %v", err)
	}

	if len(selected) == 0 {
		fmt.Println("No dashboards selected.")
		return nil
	}

	fmt.Printf("Migrating %d dashboards...\n", len(selected))

	var wg sync.WaitGroup
	errCh := make(chan error, len(selected))

	for _, name := range selected {
		wg.Add(1)
		go func(dashboardName string) {
			defer wg.Done()
			body, err := client.GetDashboard(ctx, dashboardName)
			if err != nil {
				errCh <- fmt.Errorf("failed to get dashboard %s: %v", dashboardName, err)
				return
			}

			converted, err := Convert(body, dashboardName)
			if err != nil {
				errCh <- fmt.Errorf("failed to convert dashboard %s: %v", dashboardName, err)
				return
			}

			// Output folder is named "grafana" per specs
			filename := filepath.Join("grafana", fmt.Sprintf("%s.json", dashboardName))
			if err := SaveDashboard(converted, filename); err != nil {
				errCh <- fmt.Errorf("failed to save dashboard %s: %v", dashboardName, err)
				return
			}
			fmt.Printf("Migrated: %s -> %s\n", dashboardName, filename)
		}(name)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		fmt.Println("Error:", err)
	}

	fmt.Println("Migration from AWS complete.")
	return nil
}

func MigrateFromFile(ctx context.Context, file string, output string) error {
	body, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %v", file, err)
	}

	baseName := GetBaseName(file)
	converted, err := Convert(string(body), baseName)
	if err != nil {
		return fmt.Errorf("failed to convert file %s: %v", file, err)
	}

	outPath := output
	if outPath == "" {
		outPath = fmt.Sprintf("grafana-%s.json", baseName)
	}

	if err := SaveDashboard(converted, outPath); err != nil {
		return fmt.Errorf("failed to save to %s: %v", outPath, err)
	}

	fmt.Printf("Migrated: %s -> %s\n", file, outPath)
	return nil
}

func MigrateFromFolder(ctx context.Context, folder string, output string) error {
	files, err := os.ReadDir(folder)
	if err != nil {
		return fmt.Errorf("failed to read folder %s: %v", folder, err)
	}

	outDir := output
	if outDir == "" {
		outDir = "grafana-" + filepath.Base(folder)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(files))

	for _, entry := range files {
		if entry.IsDir() {
			continue
		}

		// Only migrate json files (assume .json extension)
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		wg.Add(1)
		go func(filename string) {
			defer wg.Done()
			filePath := filepath.Join(folder, filename)

			body, err := os.ReadFile(filePath)
			if err != nil {
				errCh <- fmt.Errorf("failed to read file %s: %v", filePath, err)
				return
			}

			baseName := GetBaseName(filename)
			converted, err := Convert(string(body), baseName)
			if err != nil {
				errCh <- fmt.Errorf("failed to convert file %s: %v", filePath, err)
				return
			}

			outPath := filepath.Join(outDir, fmt.Sprintf("%s.json", baseName))
			if err := SaveDashboard(converted, outPath); err != nil {
				errCh <- fmt.Errorf("failed to save to %s: %v", outPath, err)
				return
			}
			fmt.Printf("Migrated: %s -> %s\n", filePath, outPath)
		}(entry.Name())
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		fmt.Println("Error:", err)
	}

	fmt.Println("Folder migration complete.")
	return nil
}
