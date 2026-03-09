package migrator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CWWidget struct {
	Type       string          `json:"type"`
	X          int             `json:"x"`
	Y          int             `json:"y"`
	Width      int             `json:"width"`
	Height     int             `json:"height"`
	Properties json.RawMessage `json:"properties"`
}

type CWDashboard struct {
	Widgets []CWWidget `json:"widgets"`
}

type CWProperties struct {
	Metrics [][]interface{} `json:"metrics"`
	View    string          `json:"view"`
	Stacked bool            `json:"stacked"`
	Region  string          `json:"region"`
	Title   string          `json:"title"`
	Period  int             `json:"period"`
	Stat    string          `json:"stat"`
}

type GrafanaGridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type GrafanaTarget struct {
	RefId      string            `json:"refId"`
	Region     string            `json:"region"`
	Namespace  string            `json:"namespace"`
	MetricName string            `json:"metricName"`
	Dimensions map[string]string `json:"dimensions"`
	Statistic  string            `json:"statistic"`
	Period     string            `json:"period"`
	MatchExact bool              `json:"matchExact"`
}

type GrafanaPanel struct {
	Id      int             `json:"id"`
	GridPos GrafanaGridPos  `json:"gridPos"`
	Type    string          `json:"type"`
	Title   string          `json:"title"`
	Targets []GrafanaTarget `json:"targets,omitempty"`
}

type GrafanaDashboard struct {
	Title         string         `json:"title"`
	Panels        []GrafanaPanel `json:"panels"`
	SchemaVersion int            `json:"schemaVersion"`
}

func parseCWMetrics(metrics [][]interface{}) []GrafanaTarget {
	var targets []GrafanaTarget
	var previousRow []interface{}

	for i, m := range metrics {
		currentRow := make([]interface{}, len(m))
		copy(currentRow, m)

		// Resolve '.' inheritance from the previous metric definition
		for j, val := range currentRow {
			if s, ok := val.(string); ok && s == "." {
				if j < len(previousRow) {
					currentRow[j] = previousRow[j]
				}
			}
		}
		previousRow = currentRow

		if len(currentRow) < 2 {
			continue
		}

		refIdChar := 'A' + i
		if i > 25 {
			refIdChar = 'Z' // Fallback for too many metrics
		}

		target := GrafanaTarget{
			RefId:      string(rune(refIdChar)),
			Dimensions: make(map[string]string),
			MatchExact: true,
		}

		ns, _ := currentRow[0].(string)
		mn, _ := currentRow[1].(string)

		target.Namespace = ns
		target.MetricName = mn

		// Parse dimensions (index 2 onwards, in pairs)
		for j := 2; j < len(currentRow)-1; j += 2 {
			dimName, ok1 := currentRow[j].(string)
			dimVal, ok2 := currentRow[j+1].(string)

			// We only care about string values, not formatting objects like { "color": "#d13212" }
			if ok1 && ok2 {
				target.Dimensions[dimName] = dimVal
			}
		}
		targets = append(targets, target)
	}

	return targets
}

func Convert(cwJSON string, title string) (string, error) {
	var cw CWDashboard
	// We parse whatever valid CW format we can
	_ = json.Unmarshal([]byte(cwJSON), &cw)

	grafana := GrafanaDashboard{
		Title:         title,
		Panels:        []GrafanaPanel{},
		SchemaVersion: 16,
	}

	for i, w := range cw.Widgets {
		panel := GrafanaPanel{
			Id: i + 1,
			GridPos: GrafanaGridPos{
				X: w.X,
				Y: w.Y,
				W: w.Width,
				H: w.Height,
			},
		}

		if w.Type == "metric" {
			panel.Type = "timeseries"
			var props CWProperties
			if err := json.Unmarshal(w.Properties, &props); err == nil {
				if props.Title != "" {
					panel.Title = props.Title
				} else {
					panel.Title = fmt.Sprintf("Panel %d", i+1)
				}

				targets := parseCWMetrics(props.Metrics)
				for j := range targets {
					if targets[j].Region == "" {
						targets[j].Region = props.Region
					}
					if targets[j].Period == "" && props.Period > 0 {
						targets[j].Period = fmt.Sprintf("%d", props.Period)
					}
					if targets[j].Statistic == "" && props.Stat != "" {
						targets[j].Statistic = props.Stat
					}
				}
				panel.Targets = targets
			}
		} else if w.Type == "text" {
			panel.Type = "text"
			panel.Title = "Text Panel"
		} else {
			// Fallback panel type
			panel.Type = "graph"
			panel.Title = fmt.Sprintf("Panel %d", i+1)
		}

		grafana.Panels = append(grafana.Panels, panel)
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
