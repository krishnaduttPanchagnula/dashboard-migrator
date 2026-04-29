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
	Metrics  []json.RawMessage `json:"metrics"`
	View     string            `json:"view"`
	Stacked  bool              `json:"stacked"`
	Region   string            `json:"region"`
	Title    string            `json:"title"`
	Period   json.Number       `json:"period"`
	Stat     string            `json:"stat"`
	Markdown string            `json:"markdown"`
	Query    string            `json:"query"`
	Alarms   []string          `json:"alarms"`
}

// CWLogProperties captures the properties specific to CloudWatch log widgets.
type CWLogProperties struct {
	Title  string `json:"title"`
	Query  string `json:"query"`
	Region string `json:"region"`
	View   string `json:"view"`
}

// CWAlarmProperties captures the properties specific to CloudWatch alarm widgets.
type CWAlarmProperties struct {
	Title  string   `json:"title"`
	Alarms []string `json:"alarms"`
}

// CWTextProperties captures the properties specific to CloudWatch text widgets.
type CWTextProperties struct {
	Markdown string `json:"markdown"`
	Title    string `json:"title"`
}

type GrafanaGridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// GrafanaDatasourceRef identifies the datasource for a target.
type GrafanaDatasourceRef struct {
	Type string `json:"type"`
	UID  string `json:"uid"`
}

type GrafanaTarget struct {
	RefId            string                `json:"refId"`
	QueryMode        string                `json:"queryMode,omitempty"`
	MetricQueryType  *int                  `json:"metricQueryType,omitempty"`
	MetricEditorMode *int                  `json:"metricEditorMode,omitempty"`
	Datasource       *GrafanaDatasourceRef `json:"datasource,omitempty"`
	Region           string                `json:"region"`
	Namespace        string                `json:"namespace"`
	MetricName       string                `json:"metricName,omitempty"`
	Dimensions       map[string][]string   `json:"dimensions,omitempty"`
	Statistic        string                `json:"statistic,omitempty"`
	Period           string                `json:"period,omitempty"`
	MatchExact       *bool                 `json:"matchExact,omitempty"`
	Id               string                `json:"id"`
	Expression       string                `json:"expression,omitempty"`
	Label            string                `json:"label,omitempty"`
	Hide             bool                  `json:"hide,omitempty"`
	Alias            string                `json:"alias,omitempty"`
}

type GrafanaPanel struct {
	Id          int                    `json:"id"`
	GridPos     GrafanaGridPos         `json:"gridPos"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Datasource  *GrafanaDatasourceRef  `json:"datasource,omitempty"`
	Targets     []GrafanaTarget        `json:"targets,omitempty"`
	Options     map[string]interface{} `json:"options,omitempty"`
	FieldConfig map[string]interface{} `json:"fieldConfig,omitempty"`
}

// GrafanaInput declares a datasource input variable that Grafana's
// import UI uses to prompt the user to pick the real datasource.
type GrafanaInput struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Type        string `json:"type"`
	PluginId    string `json:"pluginId"`
	PluginName  string `json:"pluginName"`
}

// GrafanaRequires declares a plugin dependency so Grafana knows which
// plugins must be available before the dashboard can be used.
type GrafanaRequires struct {
	Type    string `json:"type"`
	Id      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// GrafanaTemplatingVar is a single entry inside "templating.list".
type GrafanaTemplatingVar struct {
	Current    map[string]interface{} `json:"current"`
	Name       string                 `json:"name"`
	Label      string                 `json:"label"`
	Type       string                 `json:"type"`
	Query      string                 `json:"query"`
	Refresh    int                    `json:"refresh"`
	Regex      string                 `json:"regex"`
	IncludeAll bool                   `json:"includeAll"`
	Options    []interface{}          `json:"options"`
}

// GrafanaTemplating wraps the templating section.
type GrafanaTemplating struct {
	List []GrafanaTemplatingVar `json:"list"`
}

// GrafanaTimeRange is a simple from/to time picker default.
type GrafanaTimeRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type GrafanaDashboard struct {
	Id            *int              `json:"id"`
	UID           *string           `json:"uid"`
	Inputs        []GrafanaInput    `json:"__inputs,omitempty"`
	Requires      []GrafanaRequires `json:"__requires,omitempty"`
	Title         string            `json:"title"`
	Panels        []GrafanaPanel    `json:"panels"`
	SchemaVersion int               `json:"schemaVersion"`
	Templating    GrafanaTemplating `json:"templating"`
	Time          GrafanaTimeRange  `json:"time"`
	Refresh       string            `json:"refresh,omitempty"`
	Timezone      string            `json:"timezone,omitempty"`
	Editable      bool              `json:"editable"`
}

// DefaultCloudWatchDatasource uses the $datasource templating variable.
// This is resolved at runtime by Grafana's template variable system —
// the user picks the CloudWatch datasource from a dropdown at the top
// of the dashboard.  Works with paste, import, API, and provisioning.
var DefaultCloudWatchDatasource = &GrafanaDatasourceRef{
	Type: "cloudwatch",
	UID:  "$datasource",
}

// ---------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------

func extractOptionsObject(row []interface{}) map[string]interface{} {
	if len(row) == 0 {
		return nil
	}
	last := row[len(row)-1]
	if obj, ok := last.(map[string]interface{}); ok {
		return obj
	}
	return nil
}

func isExpressionMetric(raw json.RawMessage) (map[string]interface{}, bool) {
	var row []json.RawMessage
	if err := json.Unmarshal(raw, &row); err != nil || len(row) == 0 {
		return nil, false
	}
	if len(row) == 1 {
		var obj map[string]interface{}
		if err := json.Unmarshal(row[0], &obj); err == nil {
			if _, hasExpr := obj["expression"]; hasExpr {
				return obj, true
			}
		}
	}
	return nil, false
}

func parseRegularMetricRow(raw json.RawMessage) ([]interface{}, error) {
	var row []interface{}
	if err := json.Unmarshal(raw, &row); err != nil {
		return nil, err
	}
	return row, nil
}

func expandEllipsis(row []interface{}, prevNamespace string, prevMetricName string, prevDimensions map[string][]string) (string, string, map[string][]string, map[string]interface{}) {
	opts := extractOptionsObject(row)

	if len(row) >= 1 {
		if s, ok := row[0].(string); ok && s == "..." {
			dims := make(map[string][]string)
			for k, v := range prevDimensions {
				copied := make([]string, len(v))
				copy(copied, v)
				dims[k] = copied
			}
			return prevNamespace, prevMetricName, dims, opts
		}
	}

	return "", "", nil, nil
}

func resolveSingleDots(row []interface{}, prevRow []interface{}) []interface{} {
	resolved := make([]interface{}, len(row))
	copy(resolved, row)
	for j, val := range resolved {
		if s, ok := val.(string); ok && s == "." {
			if j < len(prevRow) {
				resolved[j] = prevRow[j]
			}
		}
	}
	return resolved
}

func intPtr(v int) *int {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

// makeMetricId produces an id that satisfies the CloudWatch GetMetricData
// constraint: must start with a lowercase letter, only [a-z0-9_].
func makeMetricId(refId string) string {
	if len(refId) > 0 && refId[0] >= 'a' && refId[0] <= 'z' {
		return refId
	}
	return fmt.Sprintf("query%s", refId)
}

func nextRefId(counter int) string {
	if counter > 25 {
		return fmt.Sprintf("A%d", counter)
	}
	return string(rune('A' + counter))
}

// ---------------------------------------------------------------
// Metric parsing
// ---------------------------------------------------------------

func parseCWMetrics(rawMetrics []json.RawMessage, defaultRegion string, defaultPeriod string, defaultStat string) []GrafanaTarget {
	var targets []GrafanaTarget

	var prevNamespace, prevMetricName string
	var prevDimensions map[string][]string
	var prevRawRow []interface{}

	refIdCounter := 0

	for _, raw := range rawMetrics {
		// ---- expression metric ----
		if exprObj, isExpr := isExpressionMetric(raw); isExpr {
			target := GrafanaTarget{
				Datasource: DefaultCloudWatchDatasource,
				QueryMode:  "Metrics",
			}

			if expr, ok := exprObj["expression"].(string); ok {
				target.Expression = expr
			}
			if id, ok := exprObj["id"].(string); ok {
				target.Id = id
				target.RefId = id
			} else {
				refId := nextRefId(refIdCounter)
				target.RefId = refId
				target.Id = makeMetricId(refId)
				refIdCounter++
			}
			if label, ok := exprObj["label"].(string); ok {
				target.Label = label
			}
			if region, ok := exprObj["region"].(string); ok {
				target.Region = region
			} else {
				target.Region = defaultRegion
			}
			if visible, ok := exprObj["visible"].(bool); ok && !visible {
				target.Hide = true
			}

			target.MetricQueryType = intPtr(0)
			target.MetricEditorMode = intPtr(0)

			targets = append(targets, target)
			continue
		}

		// ---- regular metric row ----
		row, err := parseRegularMetricRow(raw)
		if err != nil || len(row) < 1 {
			continue
		}

		target := GrafanaTarget{
			Datasource:       DefaultCloudWatchDatasource,
			QueryMode:        "Metrics",
			MetricQueryType:  intPtr(0),
			MetricEditorMode: intPtr(0),
			MatchExact:       boolPtr(true),
			Dimensions:       make(map[string][]string),
		}

		// "..." shorthand
		if s, ok := row[0].(string); ok && s == "..." {
			ns, mn, dims, opts := expandEllipsis(row, prevNamespace, prevMetricName, prevDimensions)
			target.Namespace = ns
			target.MetricName = mn
			target.Dimensions = dims

			applyOptionsToTarget(&target, opts)

			if target.RefId == "" {
				target.RefId = nextRefId(refIdCounter)
				refIdCounter++
			}
			if target.Id == "" {
				target.Id = makeMetricId(target.RefId)
			}

			fillTargetDefaults(&target, defaultRegion, defaultPeriod, defaultStat)
			targets = append(targets, target)
			continue
		}

		// single-dot inheritance
		row = resolveSingleDots(row, prevRawRow)
		prevRawRow = row

		opts := extractOptionsObject(row)

		stringElems := row
		if opts != nil {
			stringElems = row[:len(row)-1]
		}

		if len(stringElems) < 2 {
			continue
		}

		ns, _ := stringElems[0].(string)
		mn, _ := stringElems[1].(string)
		target.Namespace = ns
		target.MetricName = mn

		dims := make(map[string][]string)
		for j := 2; j+1 < len(stringElems); j += 2 {
			dimName, ok1 := stringElems[j].(string)
			dimVal, ok2 := stringElems[j+1].(string)
			if ok1 && ok2 {
				dims[dimName] = []string{dimVal}
			}
		}
		target.Dimensions = dims

		prevNamespace = ns
		prevMetricName = mn
		prevDimensions = make(map[string][]string)
		for k, v := range dims {
			copied := make([]string, len(v))
			copy(copied, v)
			prevDimensions[k] = copied
		}

		applyOptionsToTarget(&target, opts)

		if target.RefId == "" {
			target.RefId = nextRefId(refIdCounter)
			refIdCounter++
		}
		if target.Id == "" {
			target.Id = makeMetricId(target.RefId)
		}

		fillTargetDefaults(&target, defaultRegion, defaultPeriod, defaultStat)
		targets = append(targets, target)
	}

	return targets
}

func applyOptionsToTarget(target *GrafanaTarget, opts map[string]interface{}) {
	if opts == nil {
		return
	}

	if id, ok := opts["id"].(string); ok {
		target.Id = id
		target.RefId = id
	}
	if label, ok := opts["label"].(string); ok {
		target.Label = label
	}
	if region, ok := opts["region"].(string); ok {
		target.Region = region
	}
	if stat, ok := opts["stat"].(string); ok {
		target.Statistic = stat
	}
	if visible, ok := opts["visible"].(bool); ok && !visible {
		target.Hide = true
	}
	if period, ok := opts["period"].(float64); ok {
		target.Period = fmt.Sprintf("%d", int(period))
	}
	if period, ok := opts["period"].(string); ok {
		target.Period = period
	}
}

func fillTargetDefaults(target *GrafanaTarget, defaultRegion string, defaultPeriod string, defaultStat string) {
	if target.Region == "" {
		target.Region = defaultRegion
	}
	if target.Period == "" && defaultPeriod != "" {
		target.Period = defaultPeriod
	}
	if target.Statistic == "" && target.Expression == "" && defaultStat != "" {
		target.Statistic = defaultStat
	}
}

// ---------------------------------------------------------------
// View → panel type mapping
// ---------------------------------------------------------------

func cwViewToGrafanaPanelType(view string) string {
	switch view {
	case "timeSeries":
		return "timeseries"
	case "singleValue":
		return "stat"
	case "table":
		return "table"
	case "gauge":
		return "gauge"
	case "bar":
		return "barchart"
	case "pie":
		return "piechart"
	default:
		return "timeseries"
	}
}

// collectPanelTypes returns the deduplicated set of Grafana panel type
// ids that appear in the converted panels (needed for __requires).
func collectPanelTypes(panels []GrafanaPanel) []string {
	seen := map[string]bool{}
	var types []string
	for _, p := range panels {
		if !seen[p.Type] {
			seen[p.Type] = true
			types = append(types, p.Type)
		}
	}
	return types
}

// panelTypeDisplayName maps internal panel type ids to human-readable names.
func panelTypeDisplayName(t string) string {
	switch t {
	case "timeseries":
		return "Time series"
	case "stat":
		return "Stat"
	case "table":
		return "Table"
	case "gauge":
		return "Gauge"
	case "barchart":
		return "Bar chart"
	case "piechart":
		return "Pie chart"
	case "text":
		return "Text"
	case "logs":
		return "Logs"
	case "alertlist":
		return "Alert list"
	case "graph":
		return "Graph (old)"
	default:
		return t
	}
}

// ---------------------------------------------------------------
// Convert – main entry point
// ---------------------------------------------------------------

func Convert(cwJSON string, title string) (string, error) {
	var cw CWDashboard
	if err := json.Unmarshal([]byte(cwJSON), &cw); err != nil {
		// Return a minimal valid dashboard on parse error rather than failing,
		// so callers get something usable.
		cw = CWDashboard{}
	}

	grafana := GrafanaDashboard{
		Id:  nil,
		UID: nil,
		Inputs: []GrafanaInput{
			{
				Name:        "DS_CLOUDWATCH",
				Label:       "CloudWatch",
				Description: "CloudWatch datasource for migrated panels",
				Type:        "datasource",
				PluginId:    "cloudwatch",
				PluginName:  "CloudWatch",
			},
		},
		Title:         title,
		Panels:        []GrafanaPanel{},
		SchemaVersion: 39,
		Templating: GrafanaTemplating{
			List: []GrafanaTemplatingVar{
				{
					Current:    map[string]interface{}{},
					Name:       "datasource",
					Label:      "Datasource",
					Type:       "datasource",
					Query:      "cloudwatch",
					Refresh:    1,
					Regex:      "",
					IncludeAll: false,
					Options:    []interface{}{},
				},
			},
		},
		Time: GrafanaTimeRange{
			From: "now-6h",
			To:   "now",
		},
		Timezone: "browser",
		Editable: true,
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

		switch w.Type {
		case "metric":
			var props CWProperties
			if err := json.Unmarshal(w.Properties, &props); err == nil {
				panel.Type = cwViewToGrafanaPanelType(props.View)
				panel.Datasource = DefaultCloudWatchDatasource

				if props.Title != "" {
					panel.Title = props.Title
				} else {
					panel.Title = fmt.Sprintf("Panel %d", i+1)
				}

				// Map stacked property
				if props.Stacked {
					panel.FieldConfig = map[string]interface{}{
						"defaults": map[string]interface{}{
							"custom": map[string]interface{}{
								"stacking": map[string]interface{}{
									"mode":  "normal",
									"group": "A",
								},
							},
						},
						"overrides": []interface{}{},
					}
				}

				defaultPeriod := ""
				if props.Period != "" {
					defaultPeriod = props.Period.String()
				}

				targets := parseCWMetrics(props.Metrics, props.Region, defaultPeriod, props.Stat)
				panel.Targets = targets
			} else {
				panel.Type = "timeseries"
				panel.Title = fmt.Sprintf("Panel %d", i+1)
			}

		case "text":
			panel.Type = "text"
			var textProps CWTextProperties
			if err := json.Unmarshal(w.Properties, &textProps); err == nil {
				if textProps.Title != "" {
					panel.Title = textProps.Title
				} else {
					panel.Title = "Text Panel"
				}
				if textProps.Markdown != "" {
					panel.Options = map[string]interface{}{
						"mode":    "markdown",
						"content": textProps.Markdown,
					}
				}
			} else {
				panel.Title = "Text Panel"
			}

		case "log":
			panel.Type = "logs"
			panel.Datasource = DefaultCloudWatchDatasource
			var logProps CWLogProperties
			if err := json.Unmarshal(w.Properties, &logProps); err == nil {
				if logProps.Title != "" {
					panel.Title = logProps.Title
				} else {
					panel.Title = fmt.Sprintf("Panel %d", i+1)
				}
				if logProps.Query != "" {
					region := logProps.Region
					if region == "" {
						region = "default"
					}
					panel.Targets = []GrafanaTarget{
						{
							RefId:      "A",
							Datasource: DefaultCloudWatchDatasource,
							QueryMode:  "Logs",
							Region:     region,
							Id:         "queryA",
							Expression: logProps.Query,
						},
					}
				}
			} else {
				panel.Title = fmt.Sprintf("Panel %d", i+1)
			}

		case "alarm":
			panel.Type = "alertlist"
			var alarmProps CWAlarmProperties
			if err := json.Unmarshal(w.Properties, &alarmProps); err == nil {
				if alarmProps.Title != "" {
					panel.Title = alarmProps.Title
				} else {
					panel.Title = fmt.Sprintf("Panel %d", i+1)
				}
				if len(alarmProps.Alarms) > 0 {
					panel.Options = map[string]interface{}{
						"alertName":       "",
						"dashboardAlerts": false,
						"maxItems":        len(alarmProps.Alarms),
						"tags":            alarmProps.Alarms,
					}
				}
			} else {
				panel.Title = fmt.Sprintf("Panel %d", i+1)
			}

		default:
			panel.Type = "graph"
			panel.Title = fmt.Sprintf("Panel %d", i+1)
		}

		grafana.Panels = append(grafana.Panels, panel)
	}

	// Append per-panel-type __requires entries.
	for _, pt := range collectPanelTypes(grafana.Panels) {
		grafana.Requires = append(grafana.Requires, GrafanaRequires{
			Type:    "panel",
			Id:      pt,
			Name:    panelTypeDisplayName(pt),
			Version: "",
		})
	}

	out, err := json.MarshalIndent(grafana, "", "  ")
	if err != nil {
		return "", err
	}

	return string(out), nil
}

// ---------------------------------------------------------------
// I/O helpers
// ---------------------------------------------------------------

func SaveDashboard(content string, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func GetBaseName(filename string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}
