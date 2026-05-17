package sources

import (
	"context"
	"fmt"
	"strings"
	"unicode"
)

// VinStructural decodes VIN จาก WMI/VDS/VIS เมื่อแหล่ง US (NHTSA) ไม่มีข้อมูล
type VinStructural struct{}

func NewVinStructural() *VinStructural { return &VinStructural{} }

func (s *VinStructural) Name() string { return "vin_structural" }
func (s *VinStructural) Tier() int    { return 2 }

var hondaThailandPlants = map[rune]string{
	'P': "Ayutthaya",
	'A': "Ayutthaya",
	'B': "Bangkok",
}

func (s *VinStructural) Fetch(_ context.Context, vin string) RawResult {
	normalized := normalizeVIN(vin)
	if len(normalized) != 17 {
		return RawResult{
			SourceName: s.Name(),
			Tier:       s.Tier(),
			Error:      fmt.Errorf("invalid VIN length: %d", len(normalized)),
		}
	}

	wmi := normalized[:3]
	vds := normalized[3:9]
	yearChar := rune(normalized[9])
	plantChar := rune(normalized[10])

	info, knownWMI := resolveWMI(wmi)
	fields := make(map[string]SourceField)
	raw := map[string]any{
		"wmi": wmi,
		"vds": vds,
		"vis": normalized[9:],
	}

	if knownWMI {
		if info.Make != "Unknown" {
			fields["make"] = SourceField{Value: info.Make, Confidence: 0.88}
		}
		fields["manufacturer"] = SourceField{Value: info.Manufacturer, Confidence: 0.85}
		fields["country_of_manufacture"] = SourceField{Value: info.Country, Confidence: 0.90}
		raw["region"] = info.Region
	}

	if year := decodeModelYear(yearChar); year != "" {
		fields["model_year"] = SourceField{Value: year, Confidence: 0.82}
	}

	if plant, ok := hondaThailandPlants[plantChar]; ok && strings.HasPrefix(wmi, "MR") {
		fields["plant_city"] = SourceField{Value: plant, Confidence: 0.78}
	}

	vdsKey := vds
	if len(vdsKey) > 5 {
		vdsKey = vdsKey[:5]
	}

	vdsMapped := false
	if knownWMI && info.Make != "Unknown" {
		if hint, ok := decodeVDSByMake(info.Make, vds); ok {
			applyVDSHint(fields, hint)
			raw["vds_hint"] = hint
			vdsMapped = true
		}
	}

	if !vdsMapped && knownWMI && info.Make != "Unknown" {
		fields["model"] = SourceField{
			Value:      fmt.Sprintf("%s (%s series)", info.Make, vdsKey),
			Confidence: 0.45,
		}
		raw["vds_unmapped"] = vdsKey
	} else if !vdsMapped && knownWMI {
		fields["model"] = SourceField{
			Value:      fmt.Sprintf("Vehicle (%s / %s)", wmi, vdsKey),
			Confidence: 0.40,
		}
	}

	notes := []string{}
	if !isNorthAmericanWMI(wmi) {
		notes = append(notes, "Non-US market VIN — NHTSA vPIC may not return full decode data")
	}
	if corrected := suggestCheckDigit(normalized); corrected != "" && corrected != normalized {
		notes = append(notes, fmt.Sprintf("US check-digit correction suggestion: %s", corrected))
		raw["suggested_vin_us_check"] = corrected
	}
	if len(notes) > 0 {
		raw["notes"] = notes
	}

	if len(fields) == 0 {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("no structural fields decoded")}
	}

	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Raw: raw, Fields: fields}
}

func applyVDSHint(fields map[string]SourceField, hint vdsHint) {
	set := func(key string, val string, conf float64) {
		if val != "" {
			fields[key] = SourceField{Value: val, Confidence: conf}
		}
	}
	set("model", hint.Model, 0.62)
	set("body_style", hint.BodyStyle, 0.58)
	set("trim", hint.Trim, 0.50)
	set("engine_displacement_cc", hint.EngineCC, 0.55)
	if hint.EngineLbl != "" {
		set("engine_type", hint.EngineLbl, 0.50)
	} else if hint.EngineCC != "" {
		set("engine_type", hint.EngineCC+" cc", 0.50)
	}
	set("fuel_type", hint.Fuel, 0.55)
	set("transmission_type", hint.Trans, 0.52)
	set("drivetrain", hint.Drive, 0.52)
	set("doors", hint.Doors, 0.55)
	set("seats", hint.Seats, 0.52)
}

type vdsHint struct {
	Model     string
	BodyStyle string
	Trim      string
	EngineCC  string
	EngineLbl string
	Fuel      string
	Trans     string
	Drive     string
	Doors     string
	Seats     string
}

func normalizeVIN(raw string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return unicode.ToUpper(r)
	}, raw)
}

func isNorthAmericanWMI(wmi string) bool {
	if len(wmi) == 0 {
		return false
	}
	ch := wmi[0]
	return ch >= '1' && ch <= '5'
}

var translitMap = map[rune]int{
	'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8,
	'J': 1, 'K': 2, 'L': 3, 'M': 4, 'N': 5, 'P': 7, 'R': 9,
	'S': 2, 'T': 3, 'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9,
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7, '8': 8, '9': 9,
}

var positionWeights = []int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}

func suggestCheckDigit(vin string) string {
	if len(vin) != 17 || isNorthAmericanWMI(vin[:3]) {
		return ""
	}
	sum := 0
	for i, ch := range vin {
		val, ok := translitMap[ch]
		if !ok {
			return ""
		}
		sum += val * positionWeights[i]
	}
	remainder := sum % 11
	var digit byte
	if remainder == 10 {
		digit = 'X'
	} else {
		digit = byte('0' + remainder)
	}
	b := []byte(vin)
	b[8] = digit
	return string(b)
}
