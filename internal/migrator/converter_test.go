package migrator

import (
	"encoding/json"
	"testing"
)

// ---------------------------------------------------------------------------
// helper – parse Convert output into a GrafanaDashboard
// ---------------------------------------------------------------------------

func mustConvert(t *testing.T, cwJSON, title string) GrafanaDashboard {
	t.Helper()
	res, err := Convert(cwJSON, title)
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	var g GrafanaDashboard
	if err := json.Unmarshal([]byte(res), &g); err != nil {
		t.Fatalf("Failed to parse converted JSON: %v", err)
	}
	return g
}

// ---------------------------------------------------------------------------
// Basic / structural tests
// ---------------------------------------------------------------------------

func TestConvert_EmptyJSON(t *testing.T) {
	g := mustConvert(t, `{}`, "empty-dash")
	if g.Title != "empty-dash" {
		t.Errorf("expected title empty-dash, got %s", g.Title)
	}
	if len(g.Panels) != 0 {
		t.Errorf("expected 0 panels, got %d", len(g.Panels))
	}
}

func TestConvert_InvalidJSON(t *testing.T) {
	g := mustConvert(t, `{invalid json}`, "bad-dash")
	if g.Title != "bad-dash" {
		t.Errorf("expected title bad-dash, got %s", g.Title)
	}
	if len(g.Panels) != 0 {
		t.Errorf("expected 0 panels for invalid JSON, got %d", len(g.Panels))
	}
}

func TestConvert_EmptyWidgetsArray(t *testing.T) {
	g := mustConvert(t, `{"widgets":[]}`, "no-widgets")
	if len(g.Panels) != 0 {
		t.Errorf("expected 0 panels, got %d", len(g.Panels))
	}
}

func TestConvert_SchemaVersionAndTemplating(t *testing.T) {
	g := mustConvert(t, `{"widgets":[]}`, "tmpl-test")
	if g.SchemaVersion != 39 {
		t.Errorf("expected schemaVersion 39, got %d", g.SchemaVersion)
	}
	if len(g.Templating.List) != 1 {
		t.Fatalf("expected 1 templating var, got %d", len(g.Templating.List))
	}
	tv := g.Templating.List[0]
	if tv.Name != "datasource" {
		t.Errorf("expected templating var name 'datasource', got %s", tv.Name)
	}
	if tv.Type != "datasource" {
		t.Errorf("expected templating var type 'datasource', got %s", tv.Type)
	}
	if tv.Query != "cloudwatch" {
		t.Errorf("expected templating var query 'cloudwatch', got %s", tv.Query)
	}
}

func TestConvert_TimeRangeDefaults(t *testing.T) {
	g := mustConvert(t, `{"widgets":[]}`, "time-test")
	if g.Time.From != "now-6h" {
		t.Errorf("expected time.from 'now-6h', got %s", g.Time.From)
	}
	if g.Time.To != "now" {
		t.Errorf("expected time.to 'now', got %s", g.Time.To)
	}
	if g.Timezone != "browser" {
		t.Errorf("expected timezone 'browser', got %s", g.Timezone)
	}
	if !g.Editable {
		t.Error("expected editable true")
	}
}

// ---------------------------------------------------------------------------
// Grid position mapping
// ---------------------------------------------------------------------------

func TestConvert_GridPosition(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric",
			"x": 5, "y": 10, "width": 12, "height": 8,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization","InstanceId","i-123"]],
				"view": "timeSeries", "region": "eu-west-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "grid-test")
	if len(g.Panels) != 1 {
		t.Fatalf("expected 1 panel, got %d", len(g.Panels))
	}
	gp := g.Panels[0].GridPos
	if gp.X != 5 || gp.Y != 10 || gp.W != 12 || gp.H != 8 {
		t.Errorf("gridPos mismatch: got x=%d y=%d w=%d h=%d", gp.X, gp.Y, gp.W, gp.H)
	}
}

// ---------------------------------------------------------------------------
// Widget type → panel type
// ---------------------------------------------------------------------------

func TestConvert_WidgetTypeText(t *testing.T) {
	cw := `{"widgets":[{"type":"text","x":0,"y":0,"width":12,"height":3}]}`
	g := mustConvert(t, cw, "text-test")
	if g.Panels[0].Type != "text" {
		t.Errorf("expected panel type 'text', got %s", g.Panels[0].Type)
	}
	if g.Panels[0].Title != "" {
		t.Errorf("expected empty title for widget without title, got %s", g.Panels[0].Title)
	}
}

func TestConvert_WidgetTypeLog(t *testing.T) {
	cw := `{"widgets":[{"type":"log","x":0,"y":0,"width":24,"height":6}]}`
	g := mustConvert(t, cw, "log-test")
	if g.Panels[0].Type != "logs" {
		t.Errorf("expected panel type 'logs', got %s", g.Panels[0].Type)
	}
}

func TestConvert_WidgetTypeAlarm(t *testing.T) {
	cw := `{"widgets":[{"type":"alarm","x":0,"y":0,"width":24,"height":6}]}`
	g := mustConvert(t, cw, "alarm-test")
	if g.Panels[0].Type != "alertlist" {
		t.Errorf("expected panel type 'alertlist', got %s", g.Panels[0].Type)
	}
}

func TestConvert_WidgetTypeUnknownFallback(t *testing.T) {
	cw := `{"widgets":[{"type":"explorer","x":0,"y":0,"width":12,"height":6}]}`
	g := mustConvert(t, cw, "unknown-test")
	if g.Panels[0].Type != "timeseries" {
		t.Errorf("expected fallback panel type 'timeseries', got %s", g.Panels[0].Type)
	}
}

func TestConvert_MixedWidgetTypes(t *testing.T) {
	cw := `{
		"widgets": [
			{"type":"metric","x":0,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300}},
			{"type":"text","x":12,"y":0,"width":12,"height":6},
			{"type":"log","x":0,"y":6,"width":12,"height":6},
			{"type":"alarm","x":12,"y":6,"width":12,"height":6}
		]
	}`
	g := mustConvert(t, cw, "mixed")
	expectedTypes := []string{"timeseries", "text", "logs", "alertlist"}
	if len(g.Panels) != 4 {
		t.Fatalf("expected 4 panels, got %d", len(g.Panels))
	}
	for i, et := range expectedTypes {
		if g.Panels[i].Type != et {
			t.Errorf("panel %d: expected type %s, got %s", i, et, g.Panels[i].Type)
		}
	}
	// Panel IDs should be sequential 1..4
	for i, p := range g.Panels {
		if p.Id != i+1 {
			t.Errorf("panel %d: expected id %d, got %d", i, i+1, p.Id)
		}
	}
}

// ---------------------------------------------------------------------------
// View → panel type mapping
// ---------------------------------------------------------------------------

func TestCwViewToGrafanaPanelType(t *testing.T) {
	cases := []struct {
		view     string
		expected string
	}{
		{"timeSeries", "timeseries"},
		{"singleValue", "stat"},
		{"table", "table"},
		{"gauge", "gauge"},
		{"bar", "barchart"},
		{"pie", "piechart"},
		{"", "timeseries"},
		{"unknownView", "timeseries"},
	}
	for _, c := range cases {
		got := cwViewToGrafanaPanelType(c.view)
		if got != c.expected {
			t.Errorf("cwViewToGrafanaPanelType(%q) = %q, want %q", c.view, got, c.expected)
		}
	}
}

func TestConvert_ViewSingleValue(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "singleValue", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "sv-test")
	if g.Panels[0].Type != "stat" {
		t.Errorf("expected panel type 'stat', got %s", g.Panels[0].Type)
	}
}

func TestConvert_ViewTable(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":5,
			"properties": {
				"metrics": [["AWS/ApiGateway","Count","ApiName","myapi",{"id":"m1"}]],
				"view": "table", "region": "us-east-2", "stat": "Sum", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "table-test")
	if g.Panels[0].Type != "table" {
		t.Errorf("expected panel type 'table', got %s", g.Panels[0].Type)
	}
}

// ---------------------------------------------------------------------------
// Simple metric – namespace, metricName, dimensions, stat, period, region
// ---------------------------------------------------------------------------

func TestConvert_SimpleMetric(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-abc123"]
				],
				"view": "timeSeries",
				"region": "us-west-2",
				"stat": "Average",
				"period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "simple")
	p := g.Panels[0]
	if len(p.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(p.Targets))
	}
	tgt := p.Targets[0]
	if tgt.Namespace != "AWS/EC2" {
		t.Errorf("namespace: expected AWS/EC2, got %s", tgt.Namespace)
	}
	if tgt.MetricName != "CPUUtilization" {
		t.Errorf("metricName: expected CPUUtilization, got %s", tgt.MetricName)
	}
	if tgt.Region != "us-west-2" {
		t.Errorf("region: expected us-west-2, got %s", tgt.Region)
	}
	if tgt.Statistic != "Average" {
		t.Errorf("statistic: expected Average, got %s", tgt.Statistic)
	}
	if tgt.Period != "300" {
		t.Errorf("period: expected 300, got %s", tgt.Period)
	}
	if tgt.RefId != "A" {
		t.Errorf("refId: expected A, got %s", tgt.RefId)
	}
	if tgt.Id != "queryA" {
		t.Errorf("id: expected queryA, got %s", tgt.Id)
	}
	if tgt.MatchExact == nil || !*tgt.MatchExact {
		t.Error("matchExact should be true")
	}
	dims, ok := tgt.Dimensions["InstanceId"]
	if !ok || len(dims) != 1 || dims[0] != "i-abc123" {
		t.Errorf("dimensions: expected InstanceId=[i-abc123], got %v", tgt.Dimensions)
	}
}

func TestConvert_SimpleMetricNoDimensions(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/SNS","SMSMonthToDateSpentUSD"]],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 604800
			}
		}]
	}`
	g := mustConvert(t, cw, "no-dim")
	tgt := g.Panels[0].Targets[0]
	if tgt.Namespace != "AWS/SNS" {
		t.Errorf("namespace: expected AWS/SNS, got %s", tgt.Namespace)
	}
	if tgt.MetricName != "SMSMonthToDateSpentUSD" {
		t.Errorf("metricName: expected SMSMonthToDateSpentUSD, got %s", tgt.MetricName)
	}
	if len(tgt.Dimensions) != 0 {
		t.Errorf("expected 0 dimensions, got %v", tgt.Dimensions)
	}
}

func TestConvert_MultipleSimpleMetrics(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/RDS","CPUUtilization","DBInstanceIdentifier","db-001"],
					["AWS/RDS","CPUUtilization","DBInstanceIdentifier","db-002"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "multi")
	if len(g.Panels[0].Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(g.Panels[0].Targets))
	}
	if g.Panels[0].Targets[0].RefId != "A" {
		t.Errorf("first target refId: expected A, got %s", g.Panels[0].Targets[0].RefId)
	}
	if g.Panels[0].Targets[1].RefId != "B" {
		t.Errorf("second target refId: expected B, got %s", g.Panels[0].Targets[1].RefId)
	}
	if g.Panels[0].Targets[0].Dimensions["DBInstanceIdentifier"][0] != "db-001" {
		t.Errorf("first target dim wrong")
	}
	if g.Panels[0].Targets[1].Dimensions["DBInstanceIdentifier"][0] != "db-002" {
		t.Errorf("second target dim wrong")
	}
}

func TestConvert_MultipleDimensionPairs(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/S3","BucketSizeBytes","BucketName","my-bucket","StorageType","StandardStorage"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "multi-dim")
	tgt := g.Panels[0].Targets[0]
	if tgt.Dimensions["BucketName"][0] != "my-bucket" {
		t.Errorf("BucketName dim wrong: %v", tgt.Dimensions["BucketName"])
	}
	if tgt.Dimensions["StorageType"][0] != "StandardStorage" {
		t.Errorf("StorageType dim wrong: %v", tgt.Dimensions["StorageType"])
	}
}

// ---------------------------------------------------------------------------
// Datasource references
// ---------------------------------------------------------------------------

func TestConvert_DatasourceOnPanelAndTargets(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "ds-test")
	p := g.Panels[0]
	if p.Datasource == nil || p.Datasource.UID != "$datasource" || p.Datasource.Type != "cloudwatch" {
		t.Errorf("panel datasource wrong: %+v", p.Datasource)
	}
	tgt := p.Targets[0]
	if tgt.Datasource == nil || tgt.Datasource.UID != "$datasource" || tgt.Datasource.Type != "cloudwatch" {
		t.Errorf("target datasource wrong: %+v", tgt.Datasource)
	}
	if tgt.QueryMode != "Metrics" {
		t.Errorf("queryMode: expected Metrics, got %s", tgt.QueryMode)
	}
	if tgt.MetricQueryType == nil || *tgt.MetricQueryType != 0 {
		t.Errorf("metricQueryType: expected 0")
	}
	if tgt.MetricEditorMode == nil || *tgt.MetricEditorMode != 0 {
		t.Errorf("metricEditorMode: expected 0")
	}
}

// ---------------------------------------------------------------------------
// Title handling
// ---------------------------------------------------------------------------

func TestConvert_TitleFromProperties(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300,
				"title": "My Custom Title"
			}
		}]
	}`
	g := mustConvert(t, cw, "title-test")
	if g.Panels[0].Title != "My Custom Title" {
		t.Errorf("expected 'My Custom Title', got %s", g.Panels[0].Title)
	}
}

func TestConvert_TitleFallbackWhenMissing(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "fallback-title")
	if g.Panels[0].Title != "" {
		t.Errorf("expected empty title, got %s", g.Panels[0].Title)
	}
}

// ---------------------------------------------------------------------------
// Single-dot (.) inheritance
// ---------------------------------------------------------------------------

func TestConvert_SingleDotInheritance(t *testing.T) {
	// "." means "copy from the same position of the previous metric row"
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/SNS","NumberOfMessagesPublished","TopicName","my-topic"],
					[".","PublishSize",".","." ]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "dot-test")
	if len(g.Panels[0].Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(g.Panels[0].Targets))
	}
	t0 := g.Panels[0].Targets[0]
	t1 := g.Panels[0].Targets[1]

	// First metric: explicit
	if t0.Namespace != "AWS/SNS" || t0.MetricName != "NumberOfMessagesPublished" {
		t.Errorf("target 0 wrong: ns=%s mn=%s", t0.Namespace, t0.MetricName)
	}
	if t0.Dimensions["TopicName"][0] != "my-topic" {
		t.Errorf("target 0 dim wrong: %v", t0.Dimensions)
	}

	// Second metric: "." inherits namespace and dim from previous
	if t1.Namespace != "AWS/SNS" {
		t.Errorf("target 1 namespace: expected AWS/SNS (inherited), got %s", t1.Namespace)
	}
	if t1.MetricName != "PublishSize" {
		t.Errorf("target 1 metricName: expected PublishSize, got %s", t1.MetricName)
	}
	if t1.Dimensions["TopicName"][0] != "my-topic" {
		t.Errorf("target 1 dim: expected TopicName=my-topic (inherited), got %v", t1.Dimensions)
	}
}

func TestConvert_SingleDotChainedInheritance(t *testing.T) {
	// Multiple chained "." rows
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/SNS","NumberOfMessagesPublished","TopicName","topic-A"],
					[".","PublishSize",".","."],
					[".","NumberOfNotificationsFailed",".","."]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "chain-dot")
	targets := g.Panels[0].Targets
	if len(targets) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(targets))
	}
	for i, tgt := range targets {
		if tgt.Namespace != "AWS/SNS" {
			t.Errorf("target %d: namespace expected AWS/SNS, got %s", i, tgt.Namespace)
		}
		if tgt.Dimensions["TopicName"][0] != "topic-A" {
			t.Errorf("target %d: dim expected topic-A, got %v", i, tgt.Dimensions["TopicName"])
		}
	}
	if targets[0].MetricName != "NumberOfMessagesPublished" {
		t.Errorf("target 0 metricName wrong")
	}
	if targets[1].MetricName != "PublishSize" {
		t.Errorf("target 1 metricName wrong")
	}
	if targets[2].MetricName != "NumberOfNotificationsFailed" {
		t.Errorf("target 2 metricName wrong")
	}
}

func TestConvert_SingleDotDimensionValueChange(t *testing.T) {
	// "." for namespace but explicit new dimension value
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/SNS","NumberOfNotificationsFailed","TopicName","topic-A"],
					[".","NumberOfNotificationsFailed",".","topic-B"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "dot-dim-change")
	targets := g.Panels[0].Targets
	if targets[0].Dimensions["TopicName"][0] != "topic-A" {
		t.Errorf("target 0: expected topic-A")
	}
	if targets[1].Dimensions["TopicName"][0] != "topic-B" {
		t.Errorf("target 1: expected topic-B, got %v", targets[1].Dimensions["TopicName"])
	}
}

// ---------------------------------------------------------------------------
// Ellipsis (...) inheritance
// ---------------------------------------------------------------------------

func TestConvert_EllipsisInheritance(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":8,
			"properties": {
				"metrics": [
					["AWS/ApiGateway","Latency","ApiName","my-api","Method","POST",{"stat":"p50","label":"p50"}],
					["...",{"stat":"p90","label":"p90"}],
					["...",{"stat":"p99","label":"p99"}]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "p99", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "ellipsis-test")
	targets := g.Panels[0].Targets
	if len(targets) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(targets))
	}

	// All should inherit namespace, metricName, and dimensions from first
	for i, tgt := range targets {
		if tgt.Namespace != "AWS/ApiGateway" {
			t.Errorf("target %d: namespace expected AWS/ApiGateway, got %s", i, tgt.Namespace)
		}
		if tgt.MetricName != "Latency" {
			t.Errorf("target %d: metricName expected Latency, got %s", i, tgt.MetricName)
		}
		if tgt.Dimensions["ApiName"][0] != "my-api" {
			t.Errorf("target %d: dim ApiName expected my-api", i)
		}
		if tgt.Dimensions["Method"][0] != "POST" {
			t.Errorf("target %d: dim Method expected POST", i)
		}
	}

	// Per-metric stat overrides
	if targets[0].Statistic != "p50" {
		t.Errorf("target 0 stat: expected p50, got %s", targets[0].Statistic)
	}
	if targets[1].Statistic != "p90" {
		t.Errorf("target 1 stat: expected p90, got %s", targets[1].Statistic)
	}
	if targets[2].Statistic != "p99" {
		t.Errorf("target 2 stat: expected p99, got %s", targets[2].Statistic)
	}

	// Labels
	if targets[0].Label != "p50" {
		t.Errorf("target 0 label: expected p50, got %s", targets[0].Label)
	}
	if targets[1].Label != "p90" {
		t.Errorf("target 1 label: expected p90, got %s", targets[1].Label)
	}
	if targets[2].Label != "p99" {
		t.Errorf("target 2 label: expected p99, got %s", targets[2].Label)
	}
}

func TestConvert_EllipsisWithExplicitDimensionOverride(t *testing.T) {
	// "..." followed by a new explicit dimension value
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":6,"height":6,
			"properties": {
				"metrics": [
					["AWS/SNS","NumberOfMessagesPublished","TopicName","topic-A"],
					["...","topic-B"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "ellipsis-dim")
	targets := g.Panels[0].Targets
	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}
	// Second target should inherit namespace, metricName, and dimensions from first
	if targets[1].Namespace != "AWS/SNS" {
		t.Errorf("target 1 namespace: expected AWS/SNS, got %s", targets[1].Namespace)
	}
	if targets[1].MetricName != "NumberOfMessagesPublished" {
		t.Errorf("target 1 metricName: expected NumberOfMessagesPublished, got %s", targets[1].MetricName)
	}
}

// ---------------------------------------------------------------------------
// Math expression metrics
// ---------------------------------------------------------------------------

func TestConvert_MathExpression(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":14,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"m1/60","label":"TPS","id":"e1","region":"us-east-2"}],
					["AWS/ApiGateway","Count","ApiName","my-api",{"id":"m1","visible":false,"region":"us-east-2"}]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Sum", "period": 60,
				"title": "Transactions Per Second"
			}
		}]
	}`
	g := mustConvert(t, cw, "expr-test")
	targets := g.Panels[0].Targets
	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}

	// Expression target
	expr := targets[0]
	if expr.Expression != "m1/60" {
		t.Errorf("expression: expected m1/60, got %s", expr.Expression)
	}
	if expr.Id != "e1" {
		t.Errorf("id: expected e1, got %s", expr.Id)
	}
	if expr.RefId != "e1" {
		t.Errorf("refId: expected e1, got %s", expr.RefId)
	}
	if expr.Label != "TPS" {
		t.Errorf("label: expected TPS, got %s", expr.Label)
	}
	if expr.Region != "us-east-2" {
		t.Errorf("region: expected us-east-2, got %s", expr.Region)
	}
	// The datasource rejects queries without a statistic, so expressions keep
	// the statistic of the widget.
	if expr.Statistic != "Sum" {
		t.Errorf("expression target statistic: expected Sum, got %s", expr.Statistic)
	}

	// Regular metric target (hidden, used by expression)
	metric := targets[1]
	if metric.Id != "m1" {
		t.Errorf("metric id: expected m1, got %s", metric.Id)
	}
	if metric.RefId != "m1" {
		t.Errorf("metric refId: expected m1, got %s", metric.RefId)
	}
	if !metric.Hide {
		t.Error("metric should be hidden (visible: false)")
	}
	if metric.Statistic != "Sum" {
		t.Errorf("metric statistic: expected Sum, got %s", metric.Statistic)
	}
}

func TestConvert_MathExpressionNoIdFallback(t *testing.T) {
	// Expression without an explicit id — should get auto-generated
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"METRICS('m1') / 100","label":"Normalized"}]
				],
				"view": "timeSeries", "region": "eu-west-1", "stat": "Sum", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "expr-no-id")
	tgt := g.Panels[0].Targets[0]
	if tgt.RefId == "" {
		t.Error("refId should not be empty")
	}
	if tgt.Id == "" {
		t.Error("id should not be empty")
	}
	if tgt.Expression != "METRICS('m1') / 100" {
		t.Errorf("expression wrong: %s", tgt.Expression)
	}
}

func TestConvert_MultipleExpressions(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":4,
			"properties": {
				"metrics": [
					[{"expression":"(m2 + m3) / m1 * 100","label":"Total Error Rate %","id":"e1","region":"us-east-2"}],
					[{"expression":"m2 / m1 * 100","label":"4XX Error Rate %","id":"e2","region":"us-east-2"}],
					[{"expression":"m3 / m1 * 100","label":"5XX Error Rate %","id":"e3","region":"us-east-2"}],
					["AWS/ApiGateway","Count","ApiName","my-api",{"id":"m1","visible":false,"region":"us-east-2"}],
					[".","4XXError",".",".",".",".",".",".",".",".",".",{"id":"m2","visible":false,"region":"us-east-2"}],
					[".","5XXError",".",".",".",".",".",".",".",".",".",{"id":"m3","visible":false,"region":"us-east-2"}]
				],
				"view": "singleValue", "region": "us-east-2", "stat": "Average", "period": 300,
				"title": "Error Rate (%)"
			}
		}]
	}`
	g := mustConvert(t, cw, "multi-expr")
	p := g.Panels[0]

	// Panel type from singleValue → stat
	if p.Type != "stat" {
		t.Errorf("expected panel type stat, got %s", p.Type)
	}

	targets := p.Targets
	if len(targets) != 6 {
		t.Fatalf("expected 6 targets, got %d", len(targets))
	}

	// First 3 are expressions
	exprIds := []string{"e1", "e2", "e3"}
	for i := 0; i < 3; i++ {
		if targets[i].Id != exprIds[i] {
			t.Errorf("target %d id: expected %s, got %s", i, exprIds[i], targets[i].Id)
		}
		if targets[i].Expression == "" {
			t.Errorf("target %d should have an expression", i)
		}
	}

	// Last 3 are hidden metric targets
	metricIds := []string{"m1", "m2", "m3"}
	for i := 3; i < 6; i++ {
		if targets[i].Id != metricIds[i-3] {
			t.Errorf("target %d id: expected %s, got %s", i, metricIds[i-3], targets[i].Id)
		}
		if !targets[i].Hide {
			t.Errorf("target %d should be hidden", i)
		}
	}
}

// ---------------------------------------------------------------------------
// Per-metric option overrides (stat, region, label, visible, id)
// ---------------------------------------------------------------------------

func TestConvert_PerMetricStatOverride(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-123",{"stat":"p95"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "stat-override")
	tgt := g.Panels[0].Targets[0]
	// Per-metric stat should override widget-level stat
	if tgt.Statistic != "p95" {
		t.Errorf("expected stat p95 (per-metric override), got %s", tgt.Statistic)
	}
}

func TestConvert_PerMetricRegionOverride(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-123",{"region":"ap-southeast-1"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "region-override")
	tgt := g.Panels[0].Targets[0]
	if tgt.Region != "ap-southeast-1" {
		t.Errorf("expected region ap-southeast-1 (per-metric override), got %s", tgt.Region)
	}
}

func TestConvert_PerMetricLabelOverride(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-123",{"label":"My CPU"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "label-override")
	tgt := g.Panels[0].Targets[0]
	if tgt.Label != "My CPU" {
		t.Errorf("expected label 'My CPU', got %s", tgt.Label)
	}
}

func TestConvert_PerMetricIdOverride(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-123",{"id":"m1"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "id-override")
	tgt := g.Panels[0].Targets[0]
	if tgt.Id != "m1" {
		t.Errorf("expected id m1, got %s", tgt.Id)
	}
	if tgt.RefId != "m1" {
		t.Errorf("expected refId m1, got %s", tgt.RefId)
	}
}

func TestConvert_HiddenMetric(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-123",{"id":"m1","visible":false}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "hidden")
	tgt := g.Panels[0].Targets[0]
	if !tgt.Hide {
		t.Error("expected target to be hidden (visible: false)")
	}
}

// ---------------------------------------------------------------------------
// Default filling (region, period, stat from widget properties)
// ---------------------------------------------------------------------------

func TestConvert_DefaultsAppliedFromWidgetProperties(t *testing.T) {
	// Metric row has no options → should get defaults from widget-level properties
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/ECS","CPUUtilization","ServiceName","my-svc","ClusterName","my-cluster"]
				],
				"view": "timeSeries", "region": "eu-central-1", "stat": "Maximum", "period": 120
			}
		}]
	}`
	g := mustConvert(t, cw, "defaults")
	tgt := g.Panels[0].Targets[0]
	if tgt.Region != "eu-central-1" {
		t.Errorf("region: expected eu-central-1, got %s", tgt.Region)
	}
	if tgt.Statistic != "Maximum" {
		t.Errorf("statistic: expected Maximum, got %s", tgt.Statistic)
	}
	if tgt.Period != "120" {
		t.Errorf("period: expected 120, got %s", tgt.Period)
	}
}

func TestConvert_DefaultStatAppliedToExpressions(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"m1 * 2","id":"e1"}],
					["AWS/EC2","CPUUtilization",{"id":"m1"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Sum", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "no-stat-on-expr")
	expr := g.Panels[0].Targets[0]
	if expr.Statistic != "Sum" {
		t.Errorf("expression should carry the widget statistic, got %s", expr.Statistic)
	}
	metric := g.Panels[0].Targets[1]
	if metric.Statistic != "Sum" {
		t.Errorf("regular metric should get default stat Sum, got %s", metric.Statistic)
	}
}

func TestConvert_ExpressionDefaultRegionFromWidget(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"m1 * 2","id":"e1"}]
				],
				"view": "timeSeries", "region": "ap-northeast-1", "stat": "Sum", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "expr-default-region")
	tgt := g.Panels[0].Targets[0]
	if tgt.Region != "ap-northeast-1" {
		t.Errorf("expression should inherit widget region, got %s", tgt.Region)
	}
}

// ---------------------------------------------------------------------------
// SEARCH expression (used in CW auto-scaling dashboards)
// ---------------------------------------------------------------------------

func TestConvert_SearchExpression(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"SEARCH('AutoScalingGroupName=\"my-asg\" MetricName=\"CPUUtilization\"','Average',300)"}]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300,
				"title": "ASG CPU"
			}
		}]
	}`
	g := mustConvert(t, cw, "search-expr")
	tgt := g.Panels[0].Targets[0]
	if tgt.Expression == "" {
		t.Error("SEARCH expression should be preserved")
	}
	if tgt.Region != "us-east-2" {
		t.Errorf("region: expected us-east-2, got %s", tgt.Region)
	}
}

// ---------------------------------------------------------------------------
// SNS-style dashboard (heavy single-dot + ellipsis)
// ---------------------------------------------------------------------------

func TestConvert_SNSStyleDashboard(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":6,"height":6,
			"properties": {
				"metrics": [
					["AWS/SNS","SMSMonthToDateSpentUSD"],
					[".","NumberOfMessagesPublished","TopicName","536797838742:phone"],
					[".","PublishSize",".","."],
					[".","NumberOfMessagesPublished",".","guidance-events-dev"],
					[".","PublishSize",".","."],
					[".","NumberOfNotificationsFailed",".","."],
					[".","NumberOfNotificationsDelivered",".","."],
					[".","NumberOfNotificationsFailed",".","zenda-events-dev"],
					[".","NumberOfNotificationsDelivered",".","."],
					[".","PublishSize",".","."],
					[".","NumberOfMessagesPublished",".","."],
					["...","zenda-events-staging"],
					[".","PublishSize",".","."],
					[".","NumberOfNotificationsDelivered",".","."],
					[".","NumberOfNotificationsFailed",".","."],
					[".","NumberOfNotificationsDelivered","PhoneNumber","PhoneNumberDirect"],
					[".","NumberOfNotificationsFailed",".","."]
				],
				"view": "timeSeries", "stacked": false,
				"region": "us-east-2", "stat": "Average", "period": 604800,
				"title": "Zenda SNS Metrics"
			}
		}]
	}`
	g := mustConvert(t, cw, "sns-dash")
	p := g.Panels[0]

	if p.Title != "Zenda SNS Metrics" {
		t.Errorf("title: expected 'Zenda SNS Metrics', got %s", p.Title)
	}

	targets := p.Targets
	if len(targets) != 17 {
		t.Fatalf("expected 17 targets, got %d", len(targets))
	}

	// Target 0: no dimensions, just namespace + metricName
	if targets[0].Namespace != "AWS/SNS" || targets[0].MetricName != "SMSMonthToDateSpentUSD" {
		t.Errorf("target 0 wrong: ns=%s mn=%s", targets[0].Namespace, targets[0].MetricName)
	}

	// Target 1: explicit TopicName
	if targets[1].Namespace != "AWS/SNS" || targets[1].MetricName != "NumberOfMessagesPublished" {
		t.Errorf("target 1 wrong: ns=%s mn=%s", targets[1].Namespace, targets[1].MetricName)
	}
	if targets[1].Dimensions["TopicName"][0] != "536797838742:phone" {
		t.Errorf("target 1 dim wrong: %v", targets[1].Dimensions)
	}

	// Target 2: "." inherits → AWS/SNS, PublishSize, TopicName=536797838742:phone
	if targets[2].MetricName != "PublishSize" {
		t.Errorf("target 2 metricName: expected PublishSize, got %s", targets[2].MetricName)
	}
	if targets[2].Dimensions["TopicName"][0] != "536797838742:phone" {
		t.Errorf("target 2 dim: expected 536797838742:phone, got %v", targets[2].Dimensions["TopicName"])
	}

	// Target 3: "." with new TopicName → guidance-events-dev
	if targets[3].MetricName != "NumberOfMessagesPublished" {
		t.Errorf("target 3 metricName wrong")
	}
	if targets[3].Dimensions["TopicName"][0] != "guidance-events-dev" {
		t.Errorf("target 3 dim: expected guidance-events-dev, got %v", targets[3].Dimensions["TopicName"])
	}

	// Target 7: "." with new TopicName → zenda-events-dev
	if targets[7].Dimensions["TopicName"][0] != "zenda-events-dev" {
		t.Errorf("target 7 dim: expected zenda-events-dev, got %v", targets[7].Dimensions["TopicName"])
	}

	// Target 11: "..." with new value "zenda-events-staging"
	// This should inherit namespace + metricName from previous regular metric
	// and keep TopicName dimension
	if targets[11].Namespace != "AWS/SNS" {
		t.Errorf("target 11 namespace: expected AWS/SNS, got %s", targets[11].Namespace)
	}

	// Target 15: "." with different dimension key PhoneNumber
	if targets[15].MetricName != "NumberOfNotificationsDelivered" {
		t.Errorf("target 15 metricName: expected NumberOfNotificationsDelivered, got %s", targets[15].MetricName)
	}
	if targets[15].Dimensions["PhoneNumber"][0] != "PhoneNumberDirect" {
		t.Errorf("target 15 dim: expected PhoneNumber=PhoneNumberDirect, got %v", targets[15].Dimensions)
	}

	// All targets should have region, stat, period filled in
	for i, tgt := range targets {
		if tgt.Region != "us-east-2" {
			t.Errorf("target %d region: expected us-east-2, got %s", i, tgt.Region)
		}
		if tgt.Statistic != "Average" {
			t.Errorf("target %d statistic: expected Average, got %s", i, tgt.Statistic)
		}
		if tgt.Period != "604800" {
			t.Errorf("target %d period: expected 604800, got %s", i, tgt.Period)
		}
	}
}

// ---------------------------------------------------------------------------
// CWAgent custom namespace
// ---------------------------------------------------------------------------

func TestConvert_CWAgentNamespace(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["CWAgent","mem_used_percent","AutoScalingGroupName","my-asg"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300,
				"title": "Memory Usage"
			}
		}]
	}`
	g := mustConvert(t, cw, "cwagent")
	tgt := g.Panels[0].Targets[0]
	if tgt.Namespace != "CWAgent" {
		t.Errorf("namespace: expected CWAgent, got %s", tgt.Namespace)
	}
	if tgt.MetricName != "mem_used_percent" {
		t.Errorf("metricName: expected mem_used_percent, got %s", tgt.MetricName)
	}
	if tgt.Dimensions["AutoScalingGroupName"][0] != "my-asg" {
		t.Errorf("dim wrong: %v", tgt.Dimensions)
	}
}

// ---------------------------------------------------------------------------
// ApplicationELB with a long LoadBalancer dimension value
// ---------------------------------------------------------------------------

func TestConvert_ALBMetrics(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":8,"height":6,
			"properties": {
				"metrics": [
					["AWS/ApplicationELB","RequestCount","LoadBalancer","app/my-lb/abc123def456"]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Sum", "period": 300,
				"title": "Request Count"
			}
		}]
	}`
	g := mustConvert(t, cw, "alb")
	tgt := g.Panels[0].Targets[0]
	if tgt.Dimensions["LoadBalancer"][0] != "app/my-lb/abc123def456" {
		t.Errorf("LoadBalancer dim wrong: %v", tgt.Dimensions)
	}
}

// ---------------------------------------------------------------------------
// S3 singleValue panel with two buckets
// ---------------------------------------------------------------------------

func TestConvert_S3SingleValue(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/S3","BucketSizeBytes","BucketName","bucket-a","StorageType","StandardStorage"],
					["AWS/S3","BucketSizeBytes","BucketName","bucket-b","StorageType","StandardStorage"]
				],
				"view": "singleValue", "region": "us-east-2", "stat": "Average", "period": 300,
				"title": "S3 Bucket Size"
			}
		}]
	}`
	g := mustConvert(t, cw, "s3-sv")
	p := g.Panels[0]
	if p.Type != "stat" {
		t.Errorf("expected panel type 'stat', got %s", p.Type)
	}
	if len(p.Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(p.Targets))
	}
	if p.Targets[0].Dimensions["BucketName"][0] != "bucket-a" {
		t.Error("first target bucket wrong")
	}
	if p.Targets[1].Dimensions["BucketName"][0] != "bucket-b" {
		t.Error("second target bucket wrong")
	}
}

// ---------------------------------------------------------------------------
// __requires populated from panel types
// ---------------------------------------------------------------------------

func TestConvert_RequiresPopulated(t *testing.T) {
	cw := `{
		"widgets": [
			{"type":"metric","x":0,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300}},
			{"type":"metric","x":12,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"singleValue","region":"us-east-1","stat":"Average","period":300}},
			{"type":"text","x":0,"y":6,"width":24,"height":3}
		]
	}`
	g := mustConvert(t, cw, "requires-test")
	if len(g.Requires) < 2 {
		t.Fatalf("expected at least 2 __requires entries, got %d", len(g.Requires))
	}

	typeIds := map[string]bool{}
	for _, r := range g.Requires {
		typeIds[r.Id] = true
	}
	for _, expected := range []string{"timeseries", "stat", "text"} {
		if !typeIds[expected] {
			t.Errorf("__requires missing panel type: %s", expected)
		}
	}
}

func TestConvert_RequiresDeduplication(t *testing.T) {
	// Two timeSeries panels should only produce one __requires entry for timeseries
	cw := `{
		"widgets": [
			{"type":"metric","x":0,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300}},
			{"type":"metric","x":12,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","NetworkIn"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300}}
		]
	}`
	g := mustConvert(t, cw, "dedup-test")
	count := 0
	for _, r := range g.Requires {
		if r.Id == "timeseries" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected exactly 1 timeseries __requires entry, got %d", count)
	}
}

// ---------------------------------------------------------------------------
// Multiple panels (full dashboard scenario)
// ---------------------------------------------------------------------------

func TestConvert_FullDashboard(t *testing.T) {
	cw := `{
		"widgets": [
			{
				"type": "metric", "x":0,"y":0,"width":14,"height":6,
				"properties": {
					"metrics": [
						[{"expression":"m1/60","label":"Card Transactions","id":"e1","region":"us-east-2"}],
						["AWS/ApiGateway","Count","ApiName","payments","Resource","/api/v1/auth","Stage","api","Method","POST",{"label":"TPS","id":"m1","visible":false,"region":"us-east-2"}]
					],
					"view": "timeSeries", "region": "us-east-2", "stat": "Sum", "period": 60,
					"title": "TPS"
				}
			},
			{
				"type": "metric", "x":0,"y":6,"width":12,"height":8,
				"properties": {
					"metrics": [
						["AWS/ApiGateway","Latency","ApiName","payments","Method","POST",{"stat":"p50","label":"p50"}],
						["...",{"stat":"p90","label":"p90"}],
						["...",{"label":"p99"}]
					],
					"view": "timeSeries", "region": "us-east-2", "stat": "p99", "period": 60,
					"title": "Latency Percentiles"
				}
			},
			{
				"type": "metric", "x":0,"y":14,"width":12,"height":6,
				"properties": {
					"metrics": [
						["AWS/ECS","CPUUtilization","ServiceName","my-svc","ClusterName","my-cluster"]
					],
					"view": "timeSeries", "region": "us-east-2"
				}
			},
			{
				"type": "metric", "x":0,"y":20,"width":24,"height":5,
				"properties": {
					"metrics": [
						["AWS/ApiGateway","Count","ApiName","payments",{"id":"m1"}]
					],
					"view": "table", "region": "us-east-2", "stat": "Sum", "period": 60
				}
			}
		]
	}`
	g := mustConvert(t, cw, "full-dashboard")

	if len(g.Panels) != 4 {
		t.Fatalf("expected 4 panels, got %d", len(g.Panels))
	}

	// Panel 1: TPS with expression + hidden metric
	p1 := g.Panels[0]
	if p1.Title != "TPS" {
		t.Errorf("panel 1 title wrong: %s", p1.Title)
	}
	if len(p1.Targets) != 2 {
		t.Fatalf("panel 1: expected 2 targets, got %d", len(p1.Targets))
	}
	if p1.Targets[0].Expression != "m1/60" {
		t.Errorf("panel 1 target 0: expression wrong")
	}
	if !p1.Targets[1].Hide {
		t.Errorf("panel 1 target 1: should be hidden")
	}

	// Panel 2: Latency with ellipsis
	p2 := g.Panels[1]
	if p2.Title != "Latency Percentiles" {
		t.Errorf("panel 2 title wrong: %s", p2.Title)
	}
	if len(p2.Targets) != 3 {
		t.Fatalf("panel 2: expected 3 targets, got %d", len(p2.Targets))
	}
	if p2.Targets[0].Statistic != "p50" {
		t.Errorf("panel 2 target 0 stat: expected p50, got %s", p2.Targets[0].Statistic)
	}
	if p2.Targets[1].Statistic != "p90" {
		t.Errorf("panel 2 target 1 stat: expected p90, got %s", p2.Targets[1].Statistic)
	}
	if p2.Targets[2].Statistic != "p99" {
		t.Errorf("panel 2 target 2 stat: expected p99, got %s", p2.Targets[2].Statistic)
	}

	// Panel 3: ECS - no title → empty title (CloudWatch renders no title either)
	p3 := g.Panels[2]
	if p3.Title != "" {
		t.Errorf("panel 3 title: expected '', got %s", p3.Title)
	}

	// Panel 4: table view
	p4 := g.Panels[3]
	if p4.Type != "table" {
		t.Errorf("panel 4 type: expected table, got %s", p4.Type)
	}
}

// ---------------------------------------------------------------------------
// Helper function tests
// ---------------------------------------------------------------------------

func TestGetBaseName(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"file.json", "file"},
		{"/path/to/my_dash.cw.json", "my_dash.cw"},
		{"no-extension", "no-extension"},
		{"a/b/c/dashboard.json", "dashboard"},
		{".hidden.json", ".hidden"},
	}
	for _, c := range cases {
		got := GetBaseName(c.input)
		if got != c.expected {
			t.Errorf("GetBaseName(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

func TestMakeMetricId(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"A", "queryA"},
		{"B", "queryB"},
		{"m1", "m1"},
		{"e1", "e1"},
		{"abc", "abc"},
		{"Z", "queryZ"},
	}
	for _, c := range cases {
		got := makeMetricId(c.input)
		if got != c.expected {
			t.Errorf("makeMetricId(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

func TestNextRefId(t *testing.T) {
	if nextRefId(0) != "A" {
		t.Errorf("expected A for 0")
	}
	if nextRefId(1) != "B" {
		t.Errorf("expected B for 1")
	}
	if nextRefId(25) != "Z" {
		t.Errorf("expected Z for 25")
	}
	// Beyond 25 should not panic
	r := nextRefId(26)
	if r == "" {
		t.Errorf("expected non-empty for 26")
	}
}

func TestPanelTypeDisplayName(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"timeseries", "Time series"},
		{"stat", "Stat"},
		{"table", "Table"},
		{"gauge", "Gauge"},
		{"barchart", "Bar chart"},
		{"piechart", "Pie chart"},
		{"text", "Text"},
		{"logs", "Logs"},
		{"alertlist", "Alert list"},
		{"custom", "custom"},
	}
	for _, c := range cases {
		got := panelTypeDisplayName(c.input)
		if got != c.expected {
			t.Errorf("panelTypeDisplayName(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

// ---------------------------------------------------------------------------
// Edge cases
// ---------------------------------------------------------------------------

func TestConvert_MetricWidgetWithNoMetrics(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300,
				"title": "Empty Metrics"
			}
		}]
	}`
	g := mustConvert(t, cw, "empty-metrics")
	if len(g.Panels) != 1 {
		t.Fatalf("expected 1 panel, got %d", len(g.Panels))
	}
	if len(g.Panels[0].Targets) != 0 {
		t.Errorf("expected 0 targets, got %d", len(g.Panels[0].Targets))
	}
	if g.Panels[0].Title != "Empty Metrics" {
		t.Errorf("title wrong: %s", g.Panels[0].Title)
	}
}

func TestConvert_MetricWidgetWithBrokenProperties(t *testing.T) {
	// Properties is not valid JSON for CWProperties
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": "not-a-json-object"
		}]
	}`
	g := mustConvert(t, cw, "broken-props")
	// Should still produce a panel, just with fallback type and title
	if len(g.Panels) != 1 {
		t.Fatalf("expected 1 panel, got %d", len(g.Panels))
	}
	if g.Panels[0].Type != "timeseries" {
		t.Errorf("expected fallback type timeseries, got %s", g.Panels[0].Type)
	}
	if g.Panels[0].Title != "Panel 1" {
		t.Errorf("expected fallback title 'Panel 1', got %s", g.Panels[0].Title)
	}
}

func TestConvert_LargeNumberOfMetrics(t *testing.T) {
	// 30 metrics in one panel — tests refId generation beyond Z
	metricsJSON := ""
	for i := 0; i < 30; i++ {
		if i > 0 {
			metricsJSON += ","
		}
		metricsJSON += `["AWS/EC2","CPUUtilization","InstanceId","` +
			"i-" + string(rune('a'+i%26)) + `"]`
	}
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":12,
			"properties": {
				"metrics": [` + metricsJSON + `],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "many-metrics")
	targets := g.Panels[0].Targets
	if len(targets) != 30 {
		t.Fatalf("expected 30 targets, got %d", len(targets))
	}

	// First 26 should have A-Z refIds
	for i := 0; i < 26; i++ {
		expected := string(rune('A' + i))
		if targets[i].RefId != expected {
			t.Errorf("target %d refId: expected %s, got %s", i, expected, targets[i].RefId)
		}
	}

	// All targets should have non-empty ids
	for i, tgt := range targets {
		if tgt.Id == "" {
			t.Errorf("target %d has empty id", i)
		}
	}
}

func TestConvert_OutputIsValidJSON(t *testing.T) {
	cw := `{
		"widgets": [
			{"type":"metric","x":0,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300}},
			{"type":"text","x":0,"y":6,"width":24,"height":3}
		]
	}`
	res, err := Convert(cw, "json-valid")
	if err != nil {
		t.Fatalf("Convert error: %v", err)
	}
	// Must be valid JSON
	if !json.Valid([]byte(res)) {
		t.Error("Convert output is not valid JSON")
	}
}

func TestConvert_NoPeriodOrStatInWidget(t *testing.T) {
	// Widget properties have no stat or period; metric has none either
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization","InstanceId","i-123"]],
				"view": "timeSeries", "region": "us-east-1"
			}
		}]
	}`
	g := mustConvert(t, cw, "no-period-stat")
	tgt := g.Panels[0].Targets[0]
	// Should still have region
	if tgt.Region != "us-east-1" {
		t.Errorf("region wrong: %s", tgt.Region)
	}
	// Period and stat may be empty but should not cause errors
	// (Grafana will use its own defaults)
}

func TestConvert_SingleDotCombinedWithOptions(t *testing.T) {
	// "." inheritance combined with options object at the end
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					["AWS/ApiGateway","Count","ApiName","my-api","Resource","/api","Stage","api","Method","POST",{"id":"m1","visible":false,"region":"us-east-2"}],
					[".","4XXError",".",".",".",".",".",".",".",".",{"id":"m2","visible":false,"region":"us-east-2"}]
				],
				"view": "timeSeries", "region": "us-east-2", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "dot-with-opts")
	targets := g.Panels[0].Targets
	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}
	// Both should be hidden
	if !targets[0].Hide {
		t.Error("target 0 should be hidden")
	}
	if !targets[1].Hide {
		t.Error("target 1 should be hidden")
	}
	// Second target should inherit namespace via "."
	if targets[1].Namespace != "AWS/ApiGateway" {
		t.Errorf("target 1 namespace: expected AWS/ApiGateway, got %s", targets[1].Namespace)
	}
	if targets[1].MetricName != "4XXError" {
		t.Errorf("target 1 metricName: expected 4XXError, got %s", targets[1].MetricName)
	}
	if targets[1].Id != "m2" {
		t.Errorf("target 1 id: expected m2, got %s", targets[1].Id)
	}
}

// ---------------------------------------------------------------------------
// Text widget with markdown content
// ---------------------------------------------------------------------------

func TestConvert_TextWidgetWithMarkdown(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "text", "x":0, "y":0, "width":24, "height":3,
			"properties": {
				"markdown": "# Hello\nThis is **bold** text.",
				"title": "My Notes"
			}
		}]
	}`
	g := mustConvert(t, cw, "text-md")
	p := g.Panels[0]
	if p.Type != "text" {
		t.Errorf("expected type text, got %s", p.Type)
	}
	if p.Title != "My Notes" {
		t.Errorf("expected title 'My Notes', got %s", p.Title)
	}
	if p.Options == nil {
		t.Fatal("expected options to be set for text panel")
	}
	if p.Options["mode"] != "markdown" {
		t.Errorf("expected options.mode=markdown, got %v", p.Options["mode"])
	}
	if p.Options["content"] != "# Hello\nThis is **bold** text." {
		t.Errorf("expected markdown content, got %v", p.Options["content"])
	}
}

func TestConvert_TextWidgetNoTitle(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "text", "x":0, "y":0, "width":24, "height":3,
			"properties": {"markdown": "some text"}
		}]
	}`
	g := mustConvert(t, cw, "text-no-title")
	if g.Panels[0].Title != "" {
		t.Errorf("expected empty title, got %s", g.Panels[0].Title)
	}
}

// ---------------------------------------------------------------------------
// Log widget with query
// ---------------------------------------------------------------------------

func TestConvert_LogWidgetWithQuery(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "log", "x":0, "y":0, "width":24, "height":8,
			"properties": {
				"query": "SOURCE '/aws/lambda/my-func' | fields @timestamp, @message",
				"region": "us-west-2",
				"title": "Lambda Logs"
			}
		}]
	}`
	g := mustConvert(t, cw, "log-query")
	p := g.Panels[0]
	if p.Type != "logs" {
		t.Errorf("expected type logs, got %s", p.Type)
	}
	if p.Title != "Lambda Logs" {
		t.Errorf("expected title 'Lambda Logs', got %s", p.Title)
	}
	if p.Datasource == nil || p.Datasource.Type != "cloudwatch" {
		t.Errorf("expected cloudwatch datasource on log panel")
	}
	if len(p.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(p.Targets))
	}
	tgt := p.Targets[0]
	if tgt.QueryMode != "Logs" {
		t.Errorf("expected queryMode Logs, got %s", tgt.QueryMode)
	}
	if tgt.Region != "us-west-2" {
		t.Errorf("expected region us-west-2, got %s", tgt.Region)
	}
	if tgt.Expression != "SOURCE '/aws/lambda/my-func' | fields @timestamp, @message" {
		t.Errorf("expected log query in expression, got %s", tgt.Expression)
	}
}

// ---------------------------------------------------------------------------
// Alarm widget with ARNs
// ---------------------------------------------------------------------------

func TestConvert_AlarmWidgetWithAlarms(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "alarm", "x":0, "y":0, "width":24, "height":4,
			"properties": {
				"title": "Active Alarms",
				"alarms": [
					"arn:aws:cloudwatch:us-east-1:123456789012:alarm:HighCPU",
					"arn:aws:cloudwatch:us-east-1:123456789012:alarm:HighMem"
				]
			}
		}]
	}`
	g := mustConvert(t, cw, "alarm-arns")
	p := g.Panels[0]
	if p.Type != "alertlist" {
		t.Errorf("expected type alertlist, got %s", p.Type)
	}
	if p.Title != "Active Alarms" {
		t.Errorf("expected title 'Active Alarms', got %s", p.Title)
	}
	if p.Options == nil {
		t.Fatal("expected options to be set for alarm panel")
	}
	tags, ok := p.Options["tags"].([]interface{})
	if !ok || len(tags) != 2 {
		t.Fatalf("expected 2 alarm tags, got %v", p.Options["tags"])
	}
}

// ---------------------------------------------------------------------------
// Stacked property mapping
// ---------------------------------------------------------------------------

func TestConvert_StackedProperty(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0, "y":0, "width":24, "height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization","InstanceId","i-123"]],
				"view": "timeSeries", "stacked": true,
				"region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "stacked")
	p := g.Panels[0]
	if p.FieldConfig == nil {
		t.Fatal("expected fieldConfig to be set for stacked panel")
	}
	defaults, ok := p.FieldConfig["defaults"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fieldConfig.defaults")
	}
	custom, ok := defaults["custom"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fieldConfig.defaults.custom")
	}
	stacking, ok := custom["stacking"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fieldConfig.defaults.custom.stacking")
	}
	if stacking["mode"] != "normal" {
		t.Errorf("expected stacking mode normal, got %v", stacking["mode"])
	}
}

func TestConvert_NotStackedNoFieldConfig(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0, "y":0, "width":12, "height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "timeSeries", "stacked": false,
				"region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "not-stacked")
	defaults, ok := g.Panels[0].FieldConfig["defaults"].(map[string]interface{})
	if !ok {
		t.Fatal("expected fieldConfig defaults")
	}
	custom, ok := defaults["custom"].(map[string]interface{})
	if !ok {
		t.Fatal("expected custom field config")
	}
	stacking, ok := custom["stacking"].(map[string]interface{})
	if !ok || stacking["mode"] != "none" {
		t.Errorf("expected stacking mode none, got %v", custom["stacking"])
	}
}

// ---------------------------------------------------------------------------
// __inputs present in output
// ---------------------------------------------------------------------------

func TestConvert_InputsPresent(t *testing.T) {
	g := mustConvert(t, `{"widgets":[]}`, "inputs-test")
	if len(g.Inputs) != 1 {
		t.Fatalf("expected 1 __inputs entry, got %d", len(g.Inputs))
	}
	if g.Inputs[0].PluginId != "cloudwatch" {
		t.Errorf("expected pluginId cloudwatch, got %s", g.Inputs[0].PluginId)
	}
}

// ---------------------------------------------------------------------------
// id and uid should be nil (null in JSON)
// ---------------------------------------------------------------------------

func TestConvert_IdAndUidNull(t *testing.T) {
	res, err := Convert(`{"widgets":[]}`, "null-test")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(res), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["id"] != nil {
		t.Errorf("expected id to be null, got %v", raw["id"])
	}
	if raw["uid"] != nil {
		t.Errorf("expected uid to be null, got %v", raw["uid"])
	}
}

// ---------------------------------------------------------------------------
// Comprehensive dashboard (all widget types)
// ---------------------------------------------------------------------------

func TestConvert_ComprehensiveDashboard(t *testing.T) {
	cw := `{
		"widgets": [
			{"type":"metric","x":0,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","region":"us-east-1","stat":"Average","period":300,"title":"TS"}},
			{"type":"metric","x":12,"y":0,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"singleValue","region":"us-east-1","stat":"Average","period":300,"title":"SV"}},
			{"type":"metric","x":0,"y":6,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"gauge","region":"us-east-1","stat":"Average","period":300,"title":"GA"}},
			{"type":"metric","x":12,"y":6,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/EC2","NetworkIn"],[".", "NetworkOut", ".", "."]],"view":"pie","region":"us-east-1","stat":"Sum","period":300,"title":"PI"}},
			{"type":"metric","x":0,"y":12,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/Lambda","Invocations","FunctionName","f"]],"view":"bar","region":"us-east-1","stat":"Sum","period":300,"title":"BA"}},
			{"type":"metric","x":12,"y":12,"width":12,"height":6,
			 "properties":{"metrics":[["AWS/ApiGateway","Count","ApiName","a"]],"view":"table","region":"us-east-1","stat":"Sum","period":60,"title":"TB"}},
			{"type":"text","x":0,"y":18,"width":24,"height":3,
			 "properties":{"markdown":"# Hello","title":"TXT"}},
			{"type":"log","x":0,"y":21,"width":24,"height":8,
			 "properties":{"query":"fields @timestamp","region":"us-east-1","title":"LOG"}},
			{"type":"alarm","x":0,"y":29,"width":24,"height":4,
			 "properties":{"title":"ALM","alarms":["arn:aws:cloudwatch:us-east-1:123:alarm:Test"]}}
		]
	}`
	g := mustConvert(t, cw, "comprehensive")
	if len(g.Panels) != 9 {
		t.Fatalf("expected 9 panels, got %d", len(g.Panels))
	}

	expectedTypes := []string{"timeseries", "stat", "gauge", "piechart", "barchart", "table", "text", "logs", "alertlist"}
	expectedTitles := []string{"TS", "SV", "GA", "PI", "BA", "TB", "TXT", "LOG", "ALM"}
	for i, p := range g.Panels {
		if p.Type != expectedTypes[i] {
			t.Errorf("panel %d: expected type %s, got %s", i, expectedTypes[i], p.Type)
		}
		if p.Title != expectedTitles[i] {
			t.Errorf("panel %d: expected title %s, got %s", i, expectedTitles[i], p.Title)
		}
	}
}

// ---------------------------------------------------------------------------
// View types: gauge, pie, bar
// ---------------------------------------------------------------------------

func TestConvert_ViewGauge(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "gauge", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "gauge-test")
	if g.Panels[0].Type != "gauge" {
		t.Errorf("expected panel type 'gauge', got %s", g.Panels[0].Type)
	}
}

func TestConvert_ViewPie(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","NetworkIn"],[".", "NetworkOut", ".", "."]],
				"view": "pie", "region": "us-east-1", "stat": "Sum", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "pie-test")
	if g.Panels[0].Type != "piechart" {
		t.Errorf("expected panel type 'piechart', got %s", g.Panels[0].Type)
	}
}

func TestConvert_ViewBar(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/Lambda","Invocations","FunctionName","f"]],
				"view": "bar", "region": "us-east-1", "stat": "Sum", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "bar-test")
	if g.Panels[0].Type != "barchart" {
		t.Errorf("expected panel type 'barchart', got %s", g.Panels[0].Type)
	}
}
