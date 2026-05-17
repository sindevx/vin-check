package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
)

// McpVin — แหล่งตรวจสอบ WMI / ปี / VDS จาก mcp.vin (ฟรี, ไม่ต้อง API key)
type McpVin struct {
	client *httpclient.Client
}

func NewMcpVin(client *httpclient.Client) *McpVin {
	return &McpVin{client: client}
}

func (s *McpVin) Name() string { return "mcp_vin" }
func (s *McpVin) Tier() int    { return 2 }

type mcpVinResponse struct {
	VIN        string `json:"vin"`
	Validation struct {
		WMI struct {
			Code         string `json:"code"`
			Country      string `json:"country"`
			Region       string `json:"region"`
			Manufacturer string `json:"manufacturer"`
		} `json:"wmi"`
		VDS  string `json:"vds"`
		Year struct {
			Code          string `json:"code"`
			PossibleYears []int  `json:"possible_years"`
		} `json:"year"`
		Plant      string `json:"plant"`
		Sequential string `json:"sequential"`
	} `json:"validation"`
}

func (s *McpVin) Fetch(ctx context.Context, vin string) RawResult {
	normalized := normalizeVIN(vin)
	if len(normalized) != 17 {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("invalid VIN length")}
	}

	url := fmt.Sprintf("https://mcp.vin/api/vin/%s", normalized)
	body, err := s.client.Get(ctx, url, map[string]string{
		"User-Agent": "VINIntelligence/1.0",
		"Accept":     "application/json",
	})
	if err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	var resp mcpVinResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	fields := make(map[string]SourceField)
	raw := map[string]any{"validation": resp.Validation}

	wmi := resp.Validation.WMI
	if wmi.Code != "" {
		raw["wmi_code"] = wmi.Code
		if info, ok := resolveWMI(wmi.Code); ok {
			fields["make"] = SourceField{Value: info.Make, Confidence: 0.75}
			fields["manufacturer"] = SourceField{Value: info.Manufacturer, Confidence: 0.72}
		}
		if wmi.Country != "" && wmi.Country != "Unknown" {
			fields["country_of_manufacture"] = SourceField{Value: wmi.Country, Confidence: 0.80}
		}
	}

	if year := pickBestYear(resp.Validation.Year.PossibleYears); year != "" {
		fields["model_year"] = SourceField{Value: year, Confidence: 0.78}
	}

	if resp.Validation.VDS != "" {
		raw["vds"] = resp.Validation.VDS
	}

	if len(fields) == 0 {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("mcp.vin returned no usable fields")}
	}

	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Raw: raw, Fields: fields}
}

// pickBestYear เลือกปีที่สมเหตุสมผลที่สุดจากรอบ 30 ปีของรหัส VIN
func pickBestYear(years []int) string {
	if len(years) == 0 {
		return ""
	}
	current := time.Now().Year()
	best, bestDist := years[0], 999
	for _, y := range years {
		if y < 1980 || y > current+1 {
			continue
		}
		dist := current - y
		if dist < 0 {
			dist = -dist
		}
		if dist < bestDist {
			best, bestDist = y, dist
		}
	}
	if bestDist == 999 {
		return strconv.Itoa(years[len(years)-1])
	}
	return strconv.Itoa(best)
}
