package migrator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dummy CloudWatch Dashboard representation
type CWDashboard struct {
	Widgets []interface{} `json:"widgets"`
}

// Dummy Grafana Dashboard representation
type GrafanaDashboard struct {
	Title         string        `json:"title"`
	Panels        []interface{} `json:"panels"`
	SchemaVersion int           `json:"schemaVersion"`
}

func Convert(cwJSON string, title string) (string, error) {
	var cw CWDashboard
	// Try to parse, but even if it fails we will create a dummy Grafana JSON
	// It's possible the input is not a valid CloudWatch JSON
	_ = json.Unmarshal([]byte(cwJSON), &cw)

	grafana := GrafanaDashboard{
		Title:         title,
		Panels:        []interface{}{},
		SchemaVersion: 16,
	}

	for i := range cw.Widgets {
		// Just a dummy mapping
		grafana.Panels = append(grafana.Panels, map[string]interface{}{
			"id":    i,
			"title": fmt.Sprintf("Panel from CW widget %d", i),
			"type":  "graph",
		})
	}

	out, err := json.MarshalIndent(grafana, "", "  ")
	if err != nil {
		return "", err
	}

	return string(out), nil
}

func SaveDashboard(content string, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func GetBaseName(filename string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}
