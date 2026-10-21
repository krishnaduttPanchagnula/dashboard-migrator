package migrator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ---------------------------------------------------------------
// CloudWatch dashboard model
// ---------------------------------------------------------------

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

// CWProperties holds every property the CloudWatch console can attach to a
// widget. Unknown properties are ignored.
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
	Legend   *CWLegend         `json:"legend"`
	YAxis    *CWYAxis          `json:"yAxis"`

	// Alarm annotations drawn on top of a metric widget.
	Annotations *CWAnnotations `json:"annotations"`

	// Log widget: a plain log group + filter instead of a full query.
	LogGroupName  string `json:"logGroupName"`
	FilterPattern string `json:"filterPattern"`

	// Log widget: the log groups the query runs against.
	LogGroupPrefixes *CWLGroupPrefixes `json:"logGroupPrefixes"`
}

// CWLGroupPrefixes holds the log group selection of a log widget.
type CWLGroupPrefixes struct {
	LogGroupPrefix []string `json:"logGroupPrefix"`
}

// CWLegend is the legend placement of a widget.
type CWLegend struct {
	Position string `json:"position"`
}

// CWYAxis holds the min/max of the left and right axis of a widget.
type CWYAxis struct {
	Left  *CWAxisScale `json:"left"`
	Right *CWAxisScale `json:"right"`
}

// CWAxisScale is the scale of a single axis.
type CWAxisScale struct {
	Min *float64 `json:"min"`
	Max *float64 `json:"max"`
}

// CWAnnotations holds the alarm ARNs a metric widget draws as annotations.
type CWAnnotations struct {
	Alarms []string `json:"alarms"`
}

// ---------------------------------------------------------------
// Grafana dashboard model
// ---------------------------------------------------------------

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

// GrafanaTarget is a query of the CloudWatch datasource. The field names
// follow the datasource schema (grafana/grafana-cloudwatch-datasource).
type GrafanaTarget struct {
	RefId            string                `json:"refId"`
	QueryMode        string                `json:"queryMode,omitempty"`
	MetricQueryType  *int                  `json:"metricQueryType,omitempty"`
	MetricEditorMode *int                  `json:"metricEditorMode,omitempty"`
	Datasource       *GrafanaDatasourceRef `json:"datasource,omitempty"`
	Region           string                `json:"region"`
	Namespace        string                `json:"namespace,omitempty"`
	MetricName       string                `json:"metricName,omitempty"`
	Dimensions       map[string][]string   `json:"dimensions,omitempty"`
	Statistic        string                `json:"statistic,omitempty"`
	Period           string                `json:"period,omitempty"`
	MatchExact       *bool                 `json:"matchExact,omitempty"`
	Id               string                `json:"id"`
	Expression       string                `json:"expression,omitempty"`
	Label            string                `json:"label,omitempty"`
	Hide             bool                  `json:"hide,omitempty"`

	// LogGroupPrefixes restricts a Logs query to log groups with these
	// name prefixes.
	LogGroupPrefixes []string `json:"logGroupPrefixes,omitempty"`
}

// GrafanaPanel is a single panel of the migrated dashboard.
type GrafanaPanel struct {
	Id              int                    `json:"id"`
	GridPos         GrafanaGridPos         `json:"gridPos"`
	Type            string                 `json:"type"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description,omitempty"`
	Datasource      *GrafanaDatasourceRef  `json:"datasource,omitempty"`
	Targets         []GrafanaTarget        `json:"targets,omitempty"`
	Transformations []interface{}          `json:"transformations,omitempty"`
	Options         map[string]interface{} `json:"options,omitempty"`
	FieldConfig     map[string]interface{} `json:"fieldConfig,omitempty"`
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
	Hide       int                    `json:"hide"`
	Name       string                 `json:"name"`
	Label      string                 `json:"label"`
	Type       string                 `json:"type"`
	Query      string                 `json:"query"`
	Refresh    int                    `json:"refresh"`
	Regex      string                 `json:"regex"`
	Multi      bool                   `json:"multi"`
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

// GrafanaAnnotationTarget is a CloudWatch annotation query. It is used for
// the alarm annotations CloudWatch draws on top of a metric widget and for the
// alarms of an alarm widget.
type GrafanaAnnotationTarget struct {
	QueryMode       string              `json:"queryMode"`
	RefId           string              `json:"refId"`
	Region          string              `json:"region"`
	Namespace       string              `json:"namespace,omitempty"`
	MetricName      string              `json:"metricName,omitempty"`
	Dimensions      map[string][]string `json:"dimensions,omitempty"`
	Statistic       string              `json:"statistic,omitempty"`
	Period          string              `json:"period,omitempty"`
	PrefixMatching  bool                `json:"prefixMatching,omitempty"`
	ActionPrefix    string              `json:"actionPrefix,omitempty"`
	AlarmNamePrefix string              `json:"alarmNamePrefix,omitempty"`
}

// GrafanaAnnotation is one entry of the dashboard "annotations.list".
type GrafanaAnnotation struct {
	Name       string                   `json:"name"`
	Datasource *GrafanaDatasourceRef    `json:"datasource,omitempty"`
	Enable     bool                     `json:"enable"`
	IconColor  string                   `json:"iconColor,omitempty"`
	Target     *GrafanaAnnotationTarget `json:"target,omitempty"`
}

// GrafanaAnnotations wraps the annotations section.
type GrafanaAnnotations struct {
	List []GrafanaAnnotation `json:"list"`
}

// GrafanaDashboard is the migrated dashboard.
type GrafanaDashboard struct {
	Id            *int               `json:"id"`
	UID           *string            `json:"uid"`
	Inputs        []GrafanaInput     `json:"__inputs,omitempty"`
	Requires      []GrafanaRequires  `json:"__requires,omitempty"`
	Title         string             `json:"title"`
	Tags          []string           `json:"tags,omitempty"`
	Panels        []GrafanaPanel     `json:"panels"`
	Annotations   GrafanaAnnotations `json:"annotations"`
	SchemaVersion int                `json:"schemaVersion"`
	Templating    GrafanaTemplating  `json:"templating"`
	Time          GrafanaTimeRange   `json:"time"`
	Refresh       string             `json:"refresh,omitempty"`
	Timezone      string             `json:"timezone,omitempty"`
	Editable      bool               `json:"editable"`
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
// View → panel type mapping
// ---------------------------------------------------------------

// cwViewToGrafanaPanelType maps a CloudWatch widget view to the Grafana panel
// that renders the same data in the same way.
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
	default:
		return t
	}
}

// ---------------------------------------------------------------
// Panel options / field config
// ---------------------------------------------------------------

// legendOptions builds the legend block of a panel.
func legendOptions(placement string, values bool) map[string]interface{} {
	legend := map[string]interface{}{
		"displayMode": "list",
		"placement":   placement,
		"showLegend":  true,
	}
	if values {
		legend["values"] = []string{"value", "percent"}
	} else {
		legend["calcs"] = []string{}
	}
	return legend
}

// reduceOptions builds the "reduce to a single value" block used by the
// stat, gauge and pie chart panels.
func reduceOptions() map[string]interface{} {
	return map[string]interface{}{
		"calcs":  []string{"lastNotNull"},
		"fields": "",
		"values": false,
	}
}

// panelOptions returns the Grafana panel options for a panel type. The
// options mirror the CloudWatch widget so both render the same data the
// same way.
func panelOptions(panelType string, stacked bool, legendPos string) map[string]interface{} {
	switch panelType {
	case "timeseries":
		return map[string]interface{}{
			"legend":  legendOptions(pickLegendPos(legendPos, "bottom"), false),
			"tooltip": map[string]interface{}{"mode": "multi", "sort": "none"},
		}
	case "stat":
		return map[string]interface{}{
			"reduceOptions": reduceOptions(),
			"colorMode":     "none",
			"graphMode":     "area",
			"textMode":      "auto",
			"justifyMode":   "auto",
			"orientation":   "auto",
			"wideLayout":    true,
		}
	case "gauge":
		return map[string]interface{}{
			"showThresholdLabels":  false,
			"showThresholdMarkers": true,
			"reduceOptions":        reduceOptions(),
		}
	case "piechart":
		return map[string]interface{}{
			"reduceOptions": reduceOptions(),
			"displayLabels": []string{"name", "percent"},
			"legend":        legendOptions(pickLegendPos(legendPos, "right"), true),
			"pieType":       "pie",
			"text":          "none",
			"tooltip":       map[string]interface{}{"mode": "single", "sort": "none"},
		}
	case "barchart":
		stacking := "none"
		if stacked {
			stacking = "normal"
		}
		return map[string]interface{}{
			"orientation": "auto",
			"xField":      "",
			"showValue":   "auto",
			"stacking":    stacking,
			"groupWidth":  0.7,
			"legend":      legendOptions(pickLegendPos(legendPos, "bottom"), false),
			"tooltip":     map[string]interface{}{"mode": "single", "sort": "none"},
		}
	case "table":
		return map[string]interface{}{
			"showHeader": true,
			"cellHeight": "sm",
			"footer": map[string]interface{}{
				"show":      false,
				"reducer":   []string{"sum"},
				"countRows": false,
				"fields":    "",
			},
		}
	case "logs":
		return map[string]interface{}{
			"showTime":           true,
			"showLabels":         false,
			"showCommonLabels":   false,
			"wrapLogMessage":     false,
			"prettifyLogMessage": false,
			"enableLogDetails":   true,
			"dedupStrategy":      "none",
			"sortOrder":          "Descending",
		}
	case "alertlist":
		return map[string]interface{}{
			"alertName":       "",
			"dashboardAlerts": false,
			"maxItems":        20,
			"showInstant":     true,
			"sortOrder":       1,
			"stateFilter":     map[string]interface{}{},
		}
	case "text":
		return map[string]interface{}{
			"mode":    "markdown",
			"content": "",
			"code": map[string]interface{}{
				"language":        "markdown",
				"showLineNumbers": false,
			},
		}
	}
	return map[string]interface{}{}
}

func pickLegendPos(pos, fallback string) string {
	switch pos {
	case "left", "right", "bottom", "top":
		return pos
	}
	return fallback
}

// panelFieldConfig returns the field configuration of a panel type.
func panelFieldConfig(panelType string, stacked bool) map[string]interface{} {
	custom := map[string]interface{}{}

	switch panelType {
	case "timeseries":
		mode := "none"
		if stacked {
			mode = "normal"
		}
		custom = map[string]interface{}{
			"drawStyle":         "line",
			"lineInterpolation": "linear",
			"lineWidth":         2,
			"fillOpacity":       0,
			"gradientMode":      "none",
			"showPoints":        "never",
			"spanNulls":         false,
			"pointSize":         5,
			"axisPlacement":     "auto",
			"scaleDistribution": map[string]interface{}{"type": "linear"},
			"stacking":          map[string]interface{}{"mode": mode, "group": "A"},
			"hideFrom":          map[string]interface{}{"legend": false, "tooltip": false, "viz": false},
			"thresholdsStyle":   map[string]interface{}{"mode": "off"},
		}
	case "barchart":
		custom = map[string]interface{}{
			"lineWidth":         1,
			"fillOpacity":       80,
			"gradientMode":      "none",
			"axisPlacement":     "auto",
			"axisLabel":         "",
			"scaleDistribution": map[string]interface{}{"type": "linear"},
			"hideFrom":          map[string]interface{}{"legend": false, "tooltip": false, "viz": false},
			"thresholdsStyle":   map[string]interface{}{"mode": "off"},
		}
	case "gauge":
		custom = map[string]interface{}{
			"axisPlacement":     "auto",
			"scaleDistribution": map[string]interface{}{"type": "linear"},
			"hideFrom":          map[string]interface{}{"legend": false, "tooltip": false, "viz": false},
		}
	case "piechart":
		custom = map[string]interface{}{
			"hideFrom": map[string]interface{}{"legend": false, "tooltip": false, "viz": false},
		}
	case "table":
		custom = map[string]interface{}{
			"align":       "auto",
			"cellOptions": map[string]interface{}{"type": "auto"},
			"inspect":     false,
			"filterable":  false,
		}
	case "stat":
		custom = map[string]interface{}{
			"axisPlacement":     "auto",
			"scaleDistribution": map[string]interface{}{"type": "linear"},
		}
	}

	defaults := map[string]interface{}{
		"mappings": []interface{}{},
		"unit":     "short",
	}
	if len(custom) > 0 {
		defaults["custom"] = custom
	}

	return map[string]interface{}{
		"defaults":  defaults,
		"overrides": []interface{}{},
	}
}

// applyYAxis maps the CloudWatch axis configuration onto the Grafana field
// config: the left axis becomes the panel default, metrics pinned to the
// right axis get an override.
func applyYAxis(panel *GrafanaPanel, props *CWProperties, axes map[string]string) {
	if props == nil || props.YAxis == nil {
		return
	}

	defaults, _ := panel.FieldConfig["defaults"].(map[string]interface{})
	if defaults == nil {
		defaults = map[string]interface{}{}
		panel.FieldConfig["defaults"] = defaults
	}

	if left := props.YAxis.Left; left != nil {
		if left.Min != nil {
			defaults["min"] = *left.Min
		}
		if left.Max != nil {
			defaults["max"] = *left.Max
		}
	}

	right := props.YAxis.Right
	if right == nil {
		return
	}

	overrides, _ := panel.FieldConfig["overrides"].([]interface{})
	for _, target := range panel.Targets {
		if axes[target.RefId] != "right" {
			continue
		}

		matcher := map[string]interface{}{"id": "byRegex", "options": target.MetricName}
		if target.Label != "" {
			matcher = map[string]interface{}{"id": "byName", "options": target.Label}
		}

		properties := []interface{}{
			map[string]interface{}{"id": "custom.axisPlacement", "value": "right"},
		}
		if right.Min != nil {
			properties = append(properties, map[string]interface{}{"id": "min", "value": *right.Min})
		}
		if right.Max != nil {
			properties = append(properties, map[string]interface{}{"id": "max", "value": *right.Max})
		}

		overrides = append(overrides, map[string]interface{}{
			"matcher":    matcher,
			"properties": properties,
		})
	}
	panel.FieldConfig["overrides"] = overrides
}

// ---------------------------------------------------------------
// Annotations
// ---------------------------------------------------------------

// alarmNameFromARN extracts the alarm name out of a CloudWatch alarm ARN
// (arn:aws:cloudwatch:<region>:<account>:alarm:<name>).
func alarmNameFromARN(arn string) string {
	idx := strings.LastIndex(arn, ":alarm:")
	if idx < 0 {
		return ""
	}
	return arn[idx+len(":alarm:"):]
}

// regionFromARN extracts the region out of a CloudWatch alarm ARN.
func regionFromARN(arn string) string {
	parts := strings.Split(arn, ":")
	if len(parts) > 3 {
		return parts[3]
	}
	return ""
}

// annotationForMetric builds the annotation query CloudWatch uses to draw
// the alarms of a metric on top of a chart.
func annotationForMetric(name string, target GrafanaTarget, region string) GrafanaAnnotation {
	return GrafanaAnnotation{
		Name:       name,
		Datasource: DefaultCloudWatchDatasource,
		Enable:     true,
		IconColor:  "rgba(255, 96, 96, 1)",
		Target: &GrafanaAnnotationTarget{
			QueryMode:  "Annotations",
			RefId:      "annotationQuery",
			Region:     region,
			Namespace:  target.Namespace,
			MetricName: target.MetricName,
			Dimensions: target.Dimensions,
			Statistic:  target.Statistic,
			Period:     target.Period,
		},
	}
}

// annotationForAlarm builds the annotation query for a single alarm of an
// alarm widget.
func annotationForAlarm(arn, statistic string) GrafanaAnnotation {
	region := regionFromARN(arn)
	if region == "" {
		region = "default"
	}
	if statistic == "" {
		statistic = "Average"
	}
	return GrafanaAnnotation{
		Name:       alarmNameFromARN(arn),
		Datasource: DefaultCloudWatchDatasource,
		Enable:     true,
		IconColor:  "rgba(255, 96, 96, 1)",
		Target: &GrafanaAnnotationTarget{
			QueryMode:       "Annotations",
			RefId:           "annotationQuery",
			Region:          region,
			Statistic:       statistic,
			PrefixMatching:  true,
			AlarmNamePrefix: alarmNameFromARN(arn),
		},
	}
}

// ---------------------------------------------------------------
// Convert – main entry point
// ---------------------------------------------------------------

// Convert turns a CloudWatch dashboard body into a Grafana dashboard JSON.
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
		Tags:          []string{"cloudwatch", "migrated"},
		Panels:        []GrafanaPanel{},
		Annotations:   GrafanaAnnotations{List: []GrafanaAnnotation{}},
		SchemaVersion: 39,
		Templating: GrafanaTemplating{
			List: []GrafanaTemplatingVar{
				{
					Current: map[string]interface{}{
						"selected": false,
						"text":     "CloudWatch",
						"value":    "cloudwatch",
					},
					Hide:       0,
					Name:       "datasource",
					Label:      "Datasource",
					Type:       "datasource",
					Query:      "cloudwatch",
					Refresh:    1,
					Regex:      "",
					Multi:      false,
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

		var props CWProperties
		propsErr := json.Unmarshal(w.Properties, &props)

		switch w.Type {
		case "metric":
			if propsErr != nil {
				panel.Type = "timeseries"
				panel.Title = fmt.Sprintf("Panel %d", i+1)
				break
			}

			panel.Type = cwViewToGrafanaPanelType(props.View)
			panel.Title = props.Title
			panel.Datasource = DefaultCloudWatchDatasource

			region := props.Region
			if region == "" {
				region = "default"
			}
			period := props.Period.String()
			if props.Period == "" {
				period = ""
			}

			targets, axes := buildTargets(parseMetricRows(props.Metrics), region, period, props.Stat)
			panel.Targets = targets

			legendPos := ""
			if props.Legend != nil {
				legendPos = props.Legend.Position
			}
			panel.Options = panelOptions(panel.Type, props.Stacked, legendPos)
			panel.FieldConfig = panelFieldConfig(panel.Type, props.Stacked)
			applyYAxis(&panel, &props, axes)

			if panel.Type == "table" {
				panel.Transformations = tableTransformations()
			}

			// Alarm annotations drawn on the CloudWatch chart.
			if props.Annotations != nil && len(props.Annotations.Alarms) > 0 {
				for _, target := range targets {
					if target.Namespace == "" {
						continue
					}
					grafana.Annotations.List = append(grafana.Annotations.List,
						annotationForMetric("alarms", target, region))
				}
			}

		case "text":
			panel.Type = "text"
			panel.Title = props.Title
			panel.Options = panelOptions("text", false, "")
			panel.Options["content"] = props.Markdown

		case "log":
			panel.Type = logPanelType(props.View)
			panel.Title = props.Title
			panel.Datasource = DefaultCloudWatchDatasource

			legendPos := ""
			if props.Legend != nil {
				legendPos = props.Legend.Position
			}
			panel.Options = panelOptions(panel.Type, false, legendPos)
			panel.FieldConfig = panelFieldConfig(panel.Type, false)

			if target := buildLogsTarget(&props); target != nil {
				panel.Targets = []GrafanaTarget{*target}
			}

		case "alarm":
			panel.Type = "alertlist"
			panel.Title = props.Title
			panel.Options = panelOptions("alertlist", false, "")
			panel.Options["maxItems"] = len(props.Alarms)
			if len(props.Alarms) > 0 {
				panel.Options["tags"] = props.Alarms
				panel.Description = "CloudWatch alarms: " + strings.Join(props.Alarms, ", ")
				for _, arn := range props.Alarms {
					grafana.Annotations.List = append(grafana.Annotations.List,
						annotationForAlarm(arn, props.Stat))
				}
			}

		default:
			panel.Type = "timeseries"
			panel.Title = fmt.Sprintf("Panel %d", i+1)
		}

		grafana.Panels = append(grafana.Panels, panel)
	}

	grafana.Requires = append(grafana.Requires, GrafanaRequires{
		Type:    "datasource",
		Id:      "cloudwatch",
		Name:    "CloudWatch",
		Version: "",
	})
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

// logPanelType maps the view of a CloudWatch log widget to a Grafana panel.
// A log widget without a view renders the log lines, so it becomes a logs
// panel; every other view uses the matching chart panel.
func logPanelType(view string) string {
	switch view {
	case "":
		return "logs"
	case "table":
		return "table"
	case "pie":
		return "piechart"
	case "bar":
		return "barchart"
	case "gauge":
		return "gauge"
	case "singleValue":
		return "stat"
	case "timeSeries":
		return "timeseries"
	default:
		return "logs"
	}
}

// buildLogsTarget builds the CloudWatch Logs Insights query of a log widget.
func buildLogsTarget(props *CWProperties) *GrafanaTarget {
	query := props.Query

	if query == "" {
		// A log widget can also be expressed as a log group plus a filter.
		if props.LogGroupName != "" {
			query = fmt.Sprintf("SOURCE '%s' | fields @timestamp, @message", props.LogGroupName)
		}
		if props.FilterPattern != "" {
			query += " | filter " + props.FilterPattern
		}
		if query == "" {
			return nil
		}
		query += " | sort @timestamp desc | limit 100"
	}

	region := props.Region
	if region == "" {
		region = "default"
	}

	target := &GrafanaTarget{
		RefId:      "A",
		Id:         "A",
		Datasource: DefaultCloudWatchDatasource,
		QueryMode:  "Logs",
		Region:     region,
		Expression: query,
	}

	// When the query does not select the log groups itself, the log groups of
	// the widget are passed to the datasource.
	if props.LogGroupPrefixes != nil && !strings.Contains(query, "SOURCE") {
		target.LogGroupPrefixes = props.LogGroupPrefixes.LogGroupPrefix
	}

	return target
}

// tableTransformations reduce a time series to the single value per series so
// the table panel shows one row per metric, the way the CloudWatch table view
// shows one entry per resource.
func tableTransformations() []interface{} {
	return []interface{}{
		map[string]interface{}{
			"id": "reduce",
			"options": map[string]interface{}{
				"reducers": []string{"lastNotNull"},
			},
		},
		map[string]interface{}{
			"id": "organize",
			"options": map[string]interface{}{
				"excludeByName": map[string]interface{}{"Time": true},
				"indexByName":   map[string]interface{}{},
				"renameByName":  map[string]interface{}{},
			},
		},
	}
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
