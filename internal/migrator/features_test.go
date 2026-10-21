package migrator

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// "..." inheritance
// ---------------------------------------------------------------------------

// The CloudWatch console writes "..." when a row repeats the metric of the
// previous row. The elements that follow "..." are aligned with the end of
// the previous row, "." keeps the inherited value.
func TestConvert_EllipsisOverwritesTheTail(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":6,
			"properties": {
				"metrics": [
					["ContainerInsights","pod_cpu_utilization","PodName","agones-allocator","ClusterName","dgs01","Namespace","agones-system"],
					["...","agones-controller",".",".",".","."],
					["...","dgs-fleet",".",".",".","default"],
					["...","agones-allocator",".","dgs02",".","agones-system"]
				],
				"view": "timeSeries", "region": "us-west-2", "stat": "Average", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "ellipsis-tail")
	targets := g.Panels[0].Targets
	if len(targets) != 4 {
		t.Fatalf("expected 4 targets, got %d", len(targets))
	}

	expected := []map[string]string{
		{"PodName": "agones-allocator", "ClusterName": "dgs01", "Namespace": "agones-system"},
		{"PodName": "agones-controller", "ClusterName": "dgs01", "Namespace": "agones-system"},
		{"PodName": "dgs-fleet", "ClusterName": "dgs01", "Namespace": "default"},
		{"PodName": "agones-allocator", "ClusterName": "dgs02", "Namespace": "agones-system"},
	}

	for i, want := range expected {
		for dim, value := range want {
			got := targets[i].Dimensions[dim]
			if len(got) != 1 || got[0] != value {
				t.Errorf("target %d: dimension %s expected [%s], got %v", i, dim, value, got)
			}
		}
	}
}

// A single value after "..." overwrites the last dimension.
func TestConvert_EllipsisOverwritesTheLastDimension(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":6,
			"properties": {
				"metrics": [
					["IcebergMetadata","partitions.file_count","table_name","icebergdb.metadata_table","partition_name","{A, 0}"],
					["...","{A, 1}"]
				],
				"view": "pie", "region": "us-east-1", "stat": "Average", "period": 300
			}
		}]
	}`
	g := mustConvert(t, cw, "ellipsis-last")
	targets := g.Panels[0].Targets
	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}

	if got := targets[1].Dimensions["partition_name"]; len(got) != 1 || got[0] != "{A, 1}" {
		t.Errorf("expected partition_name [{A, 1}], got %v", got)
	}
	if got := targets[1].Dimensions["table_name"]; len(got) != 1 || got[0] != "icebergdb.metadata_table" {
		t.Errorf("expected table_name to be inherited, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// Statistic
// ---------------------------------------------------------------------------

// The CloudWatch datasource rejects every query without a statistic.
func TestConvert_StatisticDefaultsToAverage(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization"]],
				"view": "timeSeries", "region": "us-east-1"
			}
		}]
	}`
	g := mustConvert(t, cw, "no-stat")
	if got := g.Panels[0].Targets[0].Statistic; got != "Average" {
		t.Errorf("expected the statistic to default to Average, got %q", got)
	}
}

// Math expressions only run in the code editor mode of the datasource.
func TestConvert_ExpressionUsesTheCodeEditorMode(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":12,"height":6,
			"properties": {
				"metrics": [
					[{"expression":"m1/60","label":"TPS","id":"e1"}],
					["AWS/ApiGateway","Count","ApiName","my-api",{"id":"m1","visible":false}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Sum", "period": 60
			}
		}]
	}`
	g := mustConvert(t, cw, "expr-mode")
	expr := g.Panels[0].Targets[0]
	if expr.MetricEditorMode == nil || *expr.MetricEditorMode != 1 {
		t.Errorf("expected the expression to use the code editor mode (1)")
	}
	if expr.MetricQueryType == nil || *expr.MetricQueryType != 0 {
		t.Errorf("expected metricQueryType 0")
	}
	if expr.Statistic == "" {
		t.Error("expected the expression to carry a statistic")
	}

	metric := g.Panels[0].Targets[1]
	if metric.MetricEditorMode == nil || *metric.MetricEditorMode != 0 {
		t.Errorf("expected the metric to use the builder mode (0)")
	}
	if !metric.Hide {
		t.Error("expected the metric to be hidden")
	}
}

// ---------------------------------------------------------------------------
// Log widgets
// ---------------------------------------------------------------------------

func TestConvert_LogWidgetViews(t *testing.T) {
	cases := []struct {
		view     string
		expected string
	}{
		{"", "logs"},
		{"table", "table"},
		{"pie", "piechart"},
		{"bar", "barchart"},
		{"gauge", "gauge"},
		{"singleValue", "stat"},
		{"timeSeries", "timeseries"},
	}

	for _, c := range cases {
		cw := `{"widgets":[{"type":"log","x":0,"y":0,"width":24,"height":6,
			"properties":{"query":"SOURCE '/aws/lambda/x'","region":"us-east-1","view":"` + c.view + `"}}]}`
		g := mustConvert(t, cw, "log-view")
		if g.Panels[0].Type != c.expected {
			t.Errorf("log widget with view %q: expected panel %q, got %q", c.view, c.expected, g.Panels[0].Type)
		}
		if len(g.Panels[0].Targets) != 1 {
			t.Fatalf("log widget with view %q: expected 1 target", c.view)
		}
		target := g.Panels[0].Targets[0]
		if target.QueryMode != "Logs" {
			t.Errorf("log widget: expected queryMode Logs, got %s", target.QueryMode)
		}
		if target.Expression == "" {
			t.Error("log widget: expected the query to be kept")
		}
	}
}

func TestConvert_LogWidgetWithLogGroupAndFilter(t *testing.T) {
	cw := `{"widgets":[{"type":"log","x":0,"y":0,"width":24,"height":6,
		"properties":{"logGroupName":"/aws/lambda/my-function","filterPattern":"ERROR"}}]}`
	g := mustConvert(t, cw, "log-group")
	target := g.Panels[0].Targets[0]
	if target.Expression == "" {
		t.Fatal("expected a query")
	}
	for _, want := range []string{"/aws/lambda/my-function", "ERROR"} {
		if !strings.Contains(target.Expression, want) {
			t.Errorf("expected the query to contain %q, got %q", want, target.Expression)
		}
	}
}

func TestConvert_LogWidgetKeepsTheLogGroupPrefixes(t *testing.T) {
	cw := `{"widgets":[{"type":"log","x":0,"y":0,"width":24,"height":6,
		"properties":{"query":"fields @timestamp, @message","region":"us-east-1",
		"logGroupPrefixes":{"logGroupPrefix":["/aws/lambda"],"accountIds":["All"]}}}]}`
	g := mustConvert(t, cw, "log-prefixes")
	target := g.Panels[0].Targets[0]
	if len(target.LogGroupPrefixes) != 1 || target.LogGroupPrefixes[0] != "/aws/lambda" {
		t.Errorf("expected the log group prefixes to be kept, got %v", target.LogGroupPrefixes)
	}
}

// ---------------------------------------------------------------------------
// Axes, annotations and alarms
// ---------------------------------------------------------------------------

func TestConvert_YAxisBecomesTheFieldConfig(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":6,
			"properties": {
				"metrics": [
					["AWS/EC2","CPUUtilization","InstanceId","i-1"],
					["AWS/EC2","NetworkIn","InstanceId","i-1",{"yAxis":"right","label":"net in"}]
				],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300,
				"yAxis": {"left": {"min": 0}, "right": {"min": -100, "max": 100}}
			}
		}]
	}`
	g := mustConvert(t, cw, "y-axis")
	panel := g.Panels[0]

	defaults, ok := panel.FieldConfig["defaults"].(map[string]interface{})
	if !ok {
		t.Fatal("expected field config defaults")
	}
	if defaults["min"] != float64(0) {
		t.Errorf("expected the left axis min to be 0, got %v", defaults["min"])
	}

	overrides, ok := panel.FieldConfig["overrides"].([]interface{})
	if !ok || len(overrides) != 1 {
		t.Fatalf("expected one override for the right axis, got %v", panel.FieldConfig["overrides"])
	}
	override := overrides[0].(map[string]interface{})
	matcher := override["matcher"].(map[string]interface{})
	if matcher["options"] != "net in" {
		t.Errorf("expected the override to match the label, got %v", matcher)
	}
	properties := override["properties"].([]interface{})
	found := false
	for _, p := range properties {
		prop := p.(map[string]interface{})
		if prop["id"] == "custom.axisPlacement" && prop["value"] == "right" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected the override to move the metric to the right axis, got %v", properties)
	}
}

func TestConvert_MetricAlarmAnnotations(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "metric", "x":0,"y":0,"width":24,"height":6,
			"properties": {
				"metrics": [["AWS/EC2","CPUUtilization","InstanceId","i-1"]],
				"view": "timeSeries", "region": "us-east-1", "stat": "Average", "period": 300,
				"annotations": {"alarms": ["arn:aws:cloudwatch:us-east-1:123456789012:alarm:HighCPU"]}
			}
		}]
	}`
	g := mustConvert(t, cw, "metric-annotations")
	if len(g.Annotations.List) != 1 {
		t.Fatalf("expected 1 annotation query, got %d", len(g.Annotations.List))
	}
	target := g.Annotations.List[0].Target
	if target.QueryMode != "Annotations" {
		t.Errorf("expected queryMode Annotations, got %s", target.QueryMode)
	}
	if target.Namespace != "AWS/EC2" || target.MetricName != "CPUUtilization" {
		t.Errorf("expected the annotation to query the metric of the widget, got %+v", target)
	}
	if target.Statistic != "Average" {
		t.Errorf("expected the annotation statistic Average, got %s", target.Statistic)
	}
}

func TestConvert_AlarmWidgetBecomesAnAnnotationQuery(t *testing.T) {
	cw := `{
		"widgets": [{
			"type": "alarm", "x":0,"y":0,"width":24,"height":4,
			"properties": {
				"title": "Active Alarms",
				"alarms": ["arn:aws:cloudwatch:us-east-1:123456789012:alarm:HighCPU"]
			}
		}]
	}`
	g := mustConvert(t, cw, "alarm-widget")
	if g.Panels[0].Type != "alertlist" {
		t.Errorf("expected an alertlist panel, got %s", g.Panels[0].Type)
	}
	if len(g.Annotations.List) != 1 {
		t.Fatalf("expected 1 annotation query, got %d", len(g.Annotations.List))
	}
	target := g.Annotations.List[0].Target
	if !target.PrefixMatching {
		t.Error("expected the annotation to match the alarm by name")
	}
	if target.AlarmNamePrefix != "HighCPU" {
		t.Errorf("expected the alarm name HighCPU, got %q", target.AlarmNamePrefix)
	}
	if target.Region != "us-east-1" {
		t.Errorf("expected the region us-east-1, got %q", target.Region)
	}
}

// ---------------------------------------------------------------------------
// Text widgets
// ---------------------------------------------------------------------------

func TestConvert_TextWidgetKeepsTheMarkdown(t *testing.T) {
	cw := `{"widgets":[{"type":"text","x":0,"y":0,"width":24,"height":3,
		"properties":{"markdown":"# Title\nsome **text**","title":"About"}}]}`
	g := mustConvert(t, cw, "text")
	panel := g.Panels[0]
	if panel.Type != "text" {
		t.Errorf("expected a text panel, got %s", panel.Type)
	}
	if panel.Options["content"] != "# Title\nsome **text**" {
		t.Errorf("expected the markdown to be kept, got %v", panel.Options["content"])
	}
	if panel.Options["mode"] != "markdown" {
		t.Errorf("expected the markdown mode, got %v", panel.Options["mode"])
	}
}

// ---------------------------------------------------------------------------
// Panel options
// ---------------------------------------------------------------------------

func TestConvert_TableViewGetsTheTransformations(t *testing.T) {
	cw := `{"widgets":[{"type":"metric","x":0,"y":0,"width":24,"height":6,
		"properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"table","region":"us-east-1","stat":"Average","period":300}}]}`
	g := mustConvert(t, cw, "table-transformations")
	if len(g.Panels[0].Transformations) == 0 {
		t.Error("expected the table panel to reduce the series to one row")
	}
}

func TestConvert_StackedChartsUseTheGrafanaStacking(t *testing.T) {
	cw := `{"widgets":[{"type":"metric","x":0,"y":0,"width":24,"height":6,
		"properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"timeSeries","stacked":true,"region":"us-east-1","stat":"Average","period":300}}]}`
	g := mustConvert(t, cw, "stacked")
	defaults := g.Panels[0].FieldConfig["defaults"].(map[string]interface{})
	custom := defaults["custom"].(map[string]interface{})
	stacking := custom["stacking"].(map[string]interface{})
	if stacking["mode"] != "normal" {
		t.Errorf("expected the stacking mode normal, got %v", stacking["mode"])
	}
}

func TestConvert_RequiresTheDatasourceAndThePanelTypes(t *testing.T) {
	g := mustConvert(t, `{"widgets":[{"type":"metric","x":0,"y":0,"width":24,"height":6,
		"properties":{"metrics":[["AWS/EC2","CPUUtilization"]],"view":"pie"}}]}`, "requires")

	foundDatasource := false
	foundPanel := false
	for _, req := range g.Requires {
		if req.Type == "datasource" && req.Id == "cloudwatch" {
			foundDatasource = true
		}
		if req.Type == "panel" && req.Id == "piechart" {
			foundPanel = true
		}
	}
	if !foundDatasource {
		t.Error("expected a datasource requirement for the CloudWatch plugin")
	}
	if !foundPanel {
		t.Error("expected a panel requirement for the pie chart")
	}
}
