package sources

import (
	"testing"
)

func TestBuildUniversalBaseline(t *testing.T) {
	cases := []struct {
		vin       string
		wantMake  string
		wantModel string
		wantYear  string
	}{
		{"MRHFE1650NP020078", "Honda", "City", "2022"},
		{"JM7TC4WLAJ0114148", "Mazda", "CX-5", "2018"},
		{"JM7BP2SAAM1117287", "Mazda", "Mazda3", "2021"},
		{"KMHXX00XXXX000000", "Hyundai", "", ""},
	}
	for _, tc := range cases {
		r := BuildUniversalBaseline(tc.vin)
		if r.Error != nil {
			t.Fatalf("%s: %v", tc.vin, r.Error)
		}
		if tc.wantMake != "" && r.Fields["make"].Value != tc.wantMake {
			t.Errorf("%s make=%v want %s", tc.vin, r.Fields["make"].Value, tc.wantMake)
		}
		if tc.wantModel != "" && r.Fields["model"].Value != tc.wantModel {
			t.Errorf("%s model=%v want %s", tc.vin, r.Fields["model"].Value, tc.wantModel)
		}
		if tc.wantYear != "" && r.Fields["model_year"].Value != tc.wantYear {
			t.Errorf("%s year=%v want %s", tc.vin, r.Fields["model_year"].Value, tc.wantYear)
		}
		if r.Fields["manufacturer"].Value == nil || r.Fields["manufacturer"].Value == "" {
			t.Errorf("%s: missing manufacturer", tc.vin)
		}
	}
}
