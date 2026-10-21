package migrator

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// cwMetricRow is one parsed row of a CloudWatch widget "metrics" array.
type cwMetricRow struct {
	namespace  string
	metricName string
	dimensions map[string][]string
	options    map[string]interface{}
	expression string
	isExpr     bool
}

// metricIDPattern is the id format the CloudWatch datasource accepts for
// metrics that take part in math expressions: a lowercase letter followed by
// letters, digits or underscores.
var metricIDPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9_]*$`)

// parseMetricRows parses the "metrics" array of a CloudWatch metric widget and
// resolves the two shorthands the CloudWatch console uses:
//
//	"."   – reuse the value at the same position of the previous row
//	"..." – reuse the namespace, the metric name and the dimensions of the
//	        previous row. The elements that follow "..." are aligned with the
//	        end of the previous row and overwrite it, "." keeps the value.
func parseMetricRows(rawMetrics []json.RawMessage) []cwMetricRow {
	rows := make([]cwMetricRow, 0, len(rawMetrics))

	var prev []interface{} // resolved elements of the previous row

	for _, raw := range rawMetrics {
		var elems []interface{}
		if err := json.Unmarshal(raw, &elems); err != nil || len(elems) == 0 {
			continue
		}

		// Math expression row: [{"expression": "m1/60", "id": "e1", ...}]
		if obj, ok := elems[0].(map[string]interface{}); ok {
			if _, has := obj["expression"]; has {
				rows = append(rows, cwMetricRow{
					isExpr:     true,
					expression: optString(obj, "expression"),
					options:    obj,
				})
				continue
			}
		}

		// The trailing object holds the per metric options (stat, period,
		// label, visible, id, yAxis).
		positional := elems
		var opts map[string]interface{}
		if last, ok := elems[len(elems)-1].(map[string]interface{}); ok {
			opts = last
			positional = elems[:len(elems)-1]
		}
		if len(positional) == 0 {
			continue
		}

		var resolved []interface{}
		if s, ok := positional[0].(string); ok && s == "..." {
			if len(prev) < 2 {
				continue // nothing to inherit from
			}
			resolved = resolveEllipsis(positional[1:], prev)
		} else {
			resolved = resolveDots(positional, prev)
		}

		row := cwMetricRow{options: opts, dimensions: map[string][]string{}}
		row.namespace, _ = resolved[0].(string)
		if len(resolved) > 1 {
			row.metricName, _ = resolved[1].(string)
		}
		for i := 2; i+1 < len(resolved); i += 2 {
			name, okName := resolved[i].(string)
			value, okValue := resolved[i+1].(string)
			if !okName || !okValue || name == "" {
				continue
			}
			row.dimensions[name] = append(row.dimensions[name], value)
		}
		if row.namespace == "" || row.metricName == "" {
			continue
		}

		rows = append(rows, row)
		prev = resolved
	}

	return rows
}

// resolveDots resolves the "." shorthand: every "." takes the value of the
// previous row at the same position.
func resolveDots(row []interface{}, prev []interface{}) []interface{} {
	resolved := make([]interface{}, len(row))
	copy(resolved, row)
	for i, v := range resolved {
		if s, ok := v.(string); ok && s == "." {
			if i < len(prev) {
				resolved[i] = prev[i]
			} else {
				resolved[i] = nil
			}
		}
	}
	return resolved
}

// resolveEllipsis resolves the "..." shorthand: the namespace and the metric
// name are inherited, the elements that follow "..." are aligned with the end
// of the previous row and overwrite it. A "." keeps the inherited value.
func resolveEllipsis(row []interface{}, prev []interface{}) []interface{} {
	resolved := make([]interface{}, len(prev))
	copy(resolved, prev)

	dims := prev[2:]
	offset := len(dims) - len(row)
	if offset < 0 {
		offset = 0
	}

	for i, v := range row {
		if s, ok := v.(string); ok && s == "." {
			continue // keep the inherited value
		}
		pos := 2 + offset + i
		for pos >= len(resolved) {
			resolved = append(resolved, nil)
		}
		resolved[pos] = v
	}

	return resolved
}

// buildTargets turns parsed metric rows into Grafana CloudWatch datasource
// targets. It also returns, per target refId, the CloudWatch axis the metric
// was pinned to ("left" or "right").
func buildTargets(rows []cwMetricRow, region, period, stat string) ([]GrafanaTarget, map[string]string) {
	targets := make([]GrafanaTarget, 0, len(rows))
	axes := map[string]string{}
	usedRefIDs := map[string]bool{}
	usedIDs := map[string]bool{}
	counter := 0

	// The datasource rejects every query without a statistic. CloudWatch uses
	// "Average" when the widget does not name one.
	if stat == "" {
		stat = "Average"
	}

	for _, row := range rows {
		refID := ""
		metricID := ""
		if row.options != nil {
			metricID = optString(row.options, "id")
		}
		if metricID != "" && !usedRefIDs[metricID] {
			refID = metricID
		}
		if refID == "" {
			refID = nextRefId(counter)
			counter++
		}
		usedRefIDs[refID] = true

		// The metric id has to be unique inside a panel, it is the reference
		// the math expressions use.
		if metricID != "" && usedIDs[metricID] {
			metricID = ""
		}
		if metricID != "" {
			usedIDs[metricID] = true
		}

		target := GrafanaTarget{
			RefId:           refID,
			Datasource:      DefaultCloudWatchDatasource,
			QueryMode:       "Metrics",
			MetricQueryType: intPtr(0),
			Region:          region,
		}

		if row.isExpr {
			// Math expressions only work in the code editor mode; in builder
			// mode the datasource treats the target as a plain metric query.
			target.MetricEditorMode = intPtr(1)
			target.Expression = row.expression
			// The datasource rejects every query without a statistic, even a
			// math expression, so keep the widget default.
			target.Statistic = stat
			target.Id = metricID
			if !metricIDPattern.MatchString(target.Id) {
				target.Id = makeMetricId(refID)
			}
			if r := optString(row.options, "region"); r != "" {
				target.Region = r
			}
			if p := optPeriod(row.options); p != "" {
				target.Period = p
			}
			if s := optString(row.options, "stat"); s != "" {
				target.Statistic = s
			}
		} else {
			target.MetricEditorMode = intPtr(0)
			target.MatchExact = boolPtr(true)
			target.Namespace = row.namespace
			target.MetricName = row.metricName
			target.Dimensions = row.dimensions
			target.Statistic = stat
			target.Period = period
			target.Id = metricID
			if !metricIDPattern.MatchString(target.Id) {
				target.Id = makeMetricId(refID)
			}
			if s := optString(row.options, "stat"); s != "" {
				target.Statistic = s
			}
			if p := optPeriod(row.options); p != "" {
				target.Period = p
			}
			if r := optString(row.options, "region"); r != "" {
				target.Region = r
			}
			if axis := optString(row.options, "yAxis"); axis != "" {
				axes[refID] = axis
			}
		}

		target.Label = optString(row.options, "label")
		if visible, ok := optBool(row.options, "visible"); ok && !visible {
			target.Hide = true
		}

		targets = append(targets, target)
	}

	return targets, axes
}

// ---------------------------------------------------------------
// Option helpers
// ---------------------------------------------------------------

func optString(opts map[string]interface{}, key string) string {
	if opts == nil {
		return ""
	}
	s, _ := opts[key].(string)
	return s
}

func optBool(opts map[string]interface{}, key string) (bool, bool) {
	if opts == nil {
		return false, false
	}
	b, ok := opts[key].(bool)
	return b, ok
}

// optPeriod reads a per metric period, which CloudWatch writes either as a
// number of seconds or as a string ("300", "auto", "5m").
func optPeriod(opts map[string]interface{}) string {
	if opts == nil {
		return ""
	}
	switch v := opts["period"].(type) {
	case float64:
		return fmt.Sprintf("%d", int(v))
	case string:
		return v
	}
	return ""
}
