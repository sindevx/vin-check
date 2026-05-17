package sources

import (
	"context"
	"fmt"
)

// VinBaseline รับประกันข้อมูลขั้นต่ำสำหรับ VIN 17 หลักทุกตัว (ทุกยี่ห้อ / ทุกตลาด)
type VinBaseline struct{}

func NewVinBaseline() *VinBaseline { return &VinBaseline{} }

func (s *VinBaseline) Name() string { return "vin_baseline" }
func (s *VinBaseline) Tier() int    { return 3 }

func (s *VinBaseline) Fetch(_ context.Context, vin string) RawResult {
	return BuildUniversalBaseline(vin)
}

// BuildUniversalBaseline สร้างข้อมูลขั้นต่ำที่ต้องมีเสมอสำหรับ buyer/seller
func BuildUniversalBaseline(vin string) RawResult {
	normalized := normalizeVIN(vin)
	if len(normalized) != 17 {
		return RawResult{
			SourceName: "vin_baseline",
			Tier:       3,
			Error:      fmt.Errorf("invalid VIN length: %d", len(normalized)),
		}
	}

	wmi := normalized[:3]
	vds := normalized[3:9]
	yearChar := rune(normalized[9])

	fields := make(map[string]SourceField)
	raw := map[string]any{"wmi": wmi, "vds": vds, "vis": normalized[9:]}

	info, known := resolveWMI(wmi)
	if !known {
		info = regionFromFirstChar(wmi[0])
		raw["wmi_resolved_by"] = "region_prefix"
	}

	if info.Make != "" && info.Make != "Unknown" {
		fields["make"] = SourceField{Value: info.Make, Confidence: 0.75}
	}
	fields["manufacturer"] = SourceField{Value: info.Manufacturer, Confidence: 0.72}
	fields["country_of_manufacture"] = SourceField{Value: info.Country, Confidence: 0.78}
	raw["region"] = info.Region

	if year := decodeModelYear(yearChar); year != "" {
		fields["model_year"] = SourceField{Value: year, Confidence: 0.80}
	}

	vdsKey := vds
	if len(vdsKey) > 5 {
		vdsKey = vdsKey[:5]
	}

	if info.Make != "" && info.Make != "Unknown" {
		if hint, ok := decodeVDSByMake(info.Make, vds); ok {
			applyVDSHint(fields, hint)
			raw["vds_hint"] = hint
		} else {
			fields["model"] = SourceField{
				Value:      fmt.Sprintf("%s (%s series)", info.Make, vdsKey),
				Confidence: 0.42,
			}
		}
	} else {
		fields["model"] = SourceField{
			Value:      fmt.Sprintf("Vehicle %s-%s", wmi, vdsKey),
			Confidence: 0.35,
		}
	}

	raw["notes"] = []string{
		"Baseline profile from VIN structure (WMI/VDS/year). Verify with registration documents before purchase.",
	}

	return RawResult{
		SourceName: "vin_baseline",
		Tier:       3,
		Raw:        raw,
		Fields:     fields,
	}
}

// regionFromFirstChar ระบุประเทศ/ภูมิภาคจากตัวอักษรแรกของ WMI (ISO 3780)
func regionFromFirstChar(c byte) wmiInfo {
	switch c {
	case '1', '2', '3', '4', '5':
		return wmiInfo{
			Manufacturer: "North America OEM",
			Country:      "United States",
			Region:       "Americas",
		}
	case 'J':
		return wmiInfo{Manufacturer: "Japan OEM", Country: "Japan", Region: "Japan"}
	case 'K':
		return wmiInfo{Manufacturer: "South Korea OEM", Country: "South Korea", Region: "Korea"}
	case 'L':
		return wmiInfo{Manufacturer: "China OEM", Country: "China", Region: "China"}
	case 'M':
		return wmiInfo{Manufacturer: "Thailand / SEA OEM", Country: "Thailand", Region: "SEA"}
	case 'S':
		return wmiInfo{Manufacturer: "United Kingdom OEM", Country: "United Kingdom", Region: "Europe"}
	case 'V':
		return wmiInfo{Manufacturer: "France / EU OEM", Country: "France", Region: "Europe"}
	case 'W':
		return wmiInfo{Manufacturer: "Germany OEM", Country: "Germany", Region: "Europe"}
	case 'Y':
		return wmiInfo{Manufacturer: "Sweden / Finland OEM", Country: "Sweden", Region: "Europe"}
	case 'Z':
		return wmiInfo{Manufacturer: "Italy OEM", Country: "Italy", Region: "Europe"}
	default:
		return wmiInfo{Manufacturer: "International OEM", Country: "Unknown", Region: "Global"}
	}
}

// decodeModelYear ถอดรหัสปีจากตำแหน่งที่ 10 (รอบ 2010+ ก่อน)
func decodeModelYear(ch rune) string {
	if y, ok := modelYear2010Plus[ch]; ok {
		return y
	}
	legacy := map[rune]string{
		'A': "1980", 'B': "1981", 'C': "1982", 'D': "1983", 'E': "1984",
		'F': "1985", 'G': "1986", 'H': "1987", 'J': "1988", 'K': "1989",
		'L': "1990", 'M': "1991", 'N': "1992", 'P': "1993", 'R': "1994",
		'S': "1995", 'T': "1996", 'V': "1997", 'W': "1998", 'X': "1999",
		'Y': "2000", '1': "2001", '2': "2002", '3': "2003", '4': "2004",
		'5': "2005", '6': "2006", '7': "2007", '8': "2008", '9': "2009",
	}
	return legacy[ch]
}
