package sources

import (
	"context"
	"testing"
)

func TestVinStructural_JM7BP2SA(t *testing.T) {
	s := NewVinStructural()
	r := s.Fetch(context.Background(), "JM7BP2SAAM1117287")
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	t.Logf("fields: %+v", r.Fields)
	if r.Fields["make"].Value != "Mazda" {
		t.Errorf("make = %v, want Mazda", r.Fields["make"].Value)
	}
	if r.Fields["model"].Value != "Mazda3" {
		t.Errorf("model = %v, want Mazda3", r.Fields["model"].Value)
	}
	if r.Fields["model_year"].Value != "2021" {
		t.Errorf("year = %v, want 2021", r.Fields["model_year"].Value)
	}
}
