package format

import "encoding/json"

// FormatJSON returns OpenAI-compatible JSON output.
func FormatJSON(r *Result) string {
	out := struct {
		Text string `json:"text"`
	}{Text: r.Text}
	data, _ := json.Marshal(out)
	return string(data)
}

// FormatVerboseJSON returns OpenAI-compatible verbose JSON output.
func FormatVerboseJSON(r *Result) string {
	out := struct {
		Task     string    `json:"task"`
		Language string    `json:"language"`
		Duration float64   `json:"duration"`
		Text     string    `json:"text"`
		Segments []Segment `json:"segments"`
	}{
		Task:     "transcribe",
		Language: r.Language,
		Duration: r.Duration,
		Text:     r.Text,
		Segments: r.Segments,
	}
	if out.Language == "" {
		out.Language = "zh"
	}
	if out.Segments == nil {
		out.Segments = []Segment{}
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	return string(data)
}
