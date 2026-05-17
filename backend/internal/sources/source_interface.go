package sources

import "context"

// RawResult is the unprocessed output from a single source
type RawResult struct {
	SourceName string
	Tier       int
	Raw        map[string]any
	Fields     map[string]SourceField
	Error      error
}

// SourceField is a single decoded field from a source
type SourceField struct {
	Value      any
	Confidence float64
}

// Source is implemented by every data connector
type Source interface {
	Name() string
	Tier() int
	Fetch(ctx context.Context, vin string) RawResult
}
