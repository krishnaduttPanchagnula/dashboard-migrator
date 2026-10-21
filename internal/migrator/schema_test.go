package migrator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// ---------------------------------------------------------------------------
// The CloudWatch datasource (grafana/grafana-cloudwatch-datasource) parses the
// JSON of a target into this model. The json tags below are the ones of the
// datasource, so unmarshalling a generated target into this struct proves
// that the field names of the generated dashboard are the ones the datasource
// understands.
// ---------------------------------------------------------------------------

type cloudWatchQuery struct {
	RefId            string              `json:"refId"`
	QueryMode        string              `json:"queryMode"`
	MetricQueryType  *int                `json:"metricQueryType"`
	MetricEditorMode *int                `json:"metricEditorMode"`
	Region           string              `json:"region"`
	Namespace        string              `json:"namespace"`
	MetricName       *string             `json:"metricName"`
	Dimensions       map[string][]string `json:"dimensions"`
	MatchExact       *bool               `json:"matchExact"`
	Period           *string             `json:"period"`
	Statistic        *string             `json:"statistic"`
	Id               string              `json:"id"`
	Expression       *string             `json:"expression"`
	Label            *string             `json:"label"`
	Hide             *bool               `json:"hide"`
}

var datasourceMetricID = regexp.MustCompile(`^[a-z][a-zA-Z0-9_]*$`)

// validateTarget mirrors the checks the datasource runs before it talks to
// AWS. See validateAndSetDefaults in
// pkg/cloudwatch/models/cloudwatch_query.go of the datasource.
func validateTarget(t *testing.T, panel string, raw json.RawMessage) {
	t.Helper()

	var q cloudWatchQuery
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatalf("%s: target is not valid JSON for the datasource: %v", panel, err)
	}

	if q.QueryMode == "Logs" {
		// Log queries carry the Logs Insights query in "expression" and do
		// not go through the metric validation.
		if q.Expression == nil || *q.Expression == "" {
			t.Errorf("%s: log target %s has no query", panel, q.RefId)
		}
		return
	}

	if q.Statistic == nil {
		t.Errorf("%s: target %s has no statistic, the datasource rejects it", panel, q.RefId)
	}
	if q.Id != "" && !datasourceMetricID.MatchString(q.Id) {
		t.Errorf("%s: target %s has an invalid metric id %q", panel, q.RefId, q.Id)
	}
	if q.MetricQueryType != nil && *q.MetricQueryType != 0 && *q.MetricQueryType != 1 {
		t.Errorf("%s: target %s has an invalid metricQueryType %d", panel, q.RefId, *q.MetricQueryType)
	}

	if q.Expression != nil && *q.Expression != "" {
		// Math expressions only run in the code editor mode, in the builder
		// mode the datasource treats the target as a plain metric.
		if q.MetricEditorMode == nil || *q.MetricEditorMode != 1 {
			t.Errorf("%s: expression target %s must use the code editor mode", panel, q.RefId)
		}
		return
	}

	if q.MetricName == nil || *q.MetricName == "" {
		t.Errorf("%s: metric target %s has no metric name", panel, q.RefId)
	}
	if q.Namespace == "" {
		t.Errorf("%s: metric target %s has no namespace", panel, q.RefId)
	}
}

// TestConvert_RealDashboardsAreValidForTheDatasource converts every community
// dashboard in cloudwatch-dashboards and checks that every generated target
// survives the validation of the CloudWatch datasource.
func TestConvert_RealDashboardsAreValidForTheDatasource(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "cloudwatch-dashboards", "*.json"))
	if err != nil {
		t.Fatalf("failed to list dashboards: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no dashboards found in cloudwatch-dashboards")
	}

	viewTypes := map[string]bool{}

	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("failed to read %s: %v", file, err)
		}

		name := filepath.Base(file)
		g := mustConvert(t, string(body), name)

		for _, panel := range g.Panels {
			viewTypes[panel.Type] = true
			for _, target := range panel.Targets {
				raw, err := json.Marshal(target)
				if err != nil {
					t.Fatalf("%s: failed to marshal target: %v", name, err)
				}
				validateTarget(t, name, raw)
			}
		}
	}

	// The community dashboards have to cover every chart type of CloudWatch.
	for _, want := range []string{"timeseries", "stat", "gauge", "piechart", "barchart", "table", "text", "logs", "alertlist"} {
		if !viewTypes[want] {
			t.Errorf("expected the sample dashboards to cover the %q panel", want)
		}
	}
}

// TestConvert_CommittedDashboardsAreUpToDate makes sure the dashboards in
// grafana_dashboards are the output of the current converter.
func TestConvert_CommittedDashboardsAreUpToDate(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join("..", "..", "cloudwatch-dashboards", "*.json"))
	if err != nil {
		t.Fatalf("failed to list dashboards: %v", err)
	}

	for _, source := range sources {
		body, err := os.ReadFile(source)
		if err != nil {
			t.Fatalf("failed to read %s: %v", source, err)
		}

		name := filepath.Base(source)
		want, err := Convert(string(body), name[:len(name)-len(".json")])
		if err != nil {
			t.Fatalf("failed to convert %s: %v", source, err)
		}

		got, err := os.ReadFile(filepath.Join("..", "..", "grafana_dashboards", name))
		if err != nil {
			t.Fatalf("failed to read the generated dashboard %s: %v", name, err)
		}

		if string(got) != want {
			t.Errorf("%s is out of date, run: dm migrate --from-folder ./cloudwatch-dashboards/ --output ./grafana_dashboards/", name)
		}
	}
}
