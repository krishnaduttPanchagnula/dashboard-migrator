package migrator

import (
	"encoding/json"
	"testing"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		name          string
		cwJSON        string
		title         string
		expectedTitle string
		expectedCount int
	}{
		{
			name:          "Valid JSON",
			cwJSON:        `{"widgets": [{"type": "metric"}, {"type": "text"}]}`,
			title:         "test-dash",
			expectedTitle: "test-dash",
			expectedCount: 2,
		},
		{
			name:          "Invalid JSON",
			cwJSON:        `{invalid json}`,
			title:         "test-dash-invalid",
			expectedTitle: "test-dash-invalid",
			expectedCount: 0,
		},
		{
			name:          "Empty JSON",
			cwJSON:        `{}`,
			title:         "test-dash-empty",
			expectedTitle: "test-dash-empty",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Convert(tt.cwJSON, tt.title)
			if err != nil {
				t.Fatalf("Convert returned error: %v", err)
			}

			var g GrafanaDashboard
			if err := json.Unmarshal([]byte(res), &g); err != nil {
				t.Fatalf("Failed to parse converted JSON: %v", err)
			}

			if g.Title != tt.expectedTitle {
				t.Errorf("Expected title %s, got %s", tt.expectedTitle, g.Title)
			}

			if len(g.Panels) != tt.expectedCount {
				t.Errorf("Expected %d panels, got %d", tt.expectedCount, len(g.Panels))
			}
		})
	}
}

func TestGetBaseName(t *testing.T) {
	if GetBaseName("file.json") != "file" {
		t.Errorf("expected file")
	}
	if GetBaseName("/path/to/my_dash.cw.json") != "my_dash.cw" {
		t.Errorf("expected my_dash.cw")
	}
}
