package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
)

// CarQuery provides free spec data for make/model/year trims
type CarQuery struct {
	client *httpclient.Client
}

func NewCarQuery(client *httpclient.Client) *CarQuery {
	return &CarQuery{client: client}
}

func (s *CarQuery) Name() string { return "carquery" }
func (s *CarQuery) Tier() int    { return 3 }

type carQueryResponse struct {
	Trims []carQueryTrim `json:"Trims"`
}

type carQueryTrim struct {
	ModelID          string `json:"model_id"`
	ModelMake        string `json:"model_make_id"`
	ModelName        string `json:"model_name"`
	ModelTrim        string `json:"model_trim"`
	ModelYear        string `json:"model_year"`
	ModelBody        string `json:"model_body"`
	ModelEngineCC    string `json:"model_engine_cc"`
	ModelEngineFuel  string `json:"model_engine_fuel"`
	ModelTransmission string `json:"model_transmission_type"`
	ModelDrive       string `json:"model_drive"`
	ModelDoors       string `json:"model_doors"`
	ModelSeats       string `json:"model_seats"`
	ModelWeightKG    string `json:"model_weight_kg"`
}

// Fetch uses make/model/year decoded from VIN prefix — this is S-4 inference
func (s *CarQuery) FetchByMakeModelYear(ctx context.Context, vehicleMake, model, year string) RawResult {
	params := url.Values{
		"cmd":   {"getTrims"},
		"make":  {vehicleMake},
		"model": {model},
		"year":  {year},
	}
	apiURL := "https://www.carqueryapi.com/api/0.3/?" + params.Encode()

	body, err := s.client.Get(ctx, apiURL, map[string]string{
		"User-Agent": "VINIntelligence/1.0 (vehicle-lookup-service)",
	})
	if err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	var resp carQueryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}
	if len(resp.Trims) == 0 {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("no trims found")}
	}

	t := resp.Trims[0]
	fields := make(map[string]SourceField)
	raw := map[string]any{"trims": resp.Trims}

	// Inferred fields (confidence ≤ 0.5 per PRD §7.4)
	if t.ModelEngineCC != "" {
		fields["engine_displacement_cc"] = SourceField{Value: t.ModelEngineCC, Confidence: 0.50}
	}
	if t.ModelEngineFuel != "" {
		fields["fuel_type"] = SourceField{Value: t.ModelEngineFuel, Confidence: 0.50}
	}
	if t.ModelTransmission != "" {
		fields["transmission_type"] = SourceField{Value: t.ModelTransmission, Confidence: 0.45}
	}
	if t.ModelDrive != "" {
		fields["drivetrain"] = SourceField{Value: t.ModelDrive, Confidence: 0.45}
	}
	if t.ModelDoors != "" {
		fields["doors"] = SourceField{Value: t.ModelDoors, Confidence: 0.50}
	}
	if t.ModelSeats != "" {
		fields["seats"] = SourceField{Value: t.ModelSeats, Confidence: 0.45}
	}
	if t.ModelWeightKG != "" {
		fields["curb_weight_kg"] = SourceField{Value: t.ModelWeightKG, Confidence: 0.45}
	}
	if t.ModelTrim != "" {
		fields["trim"] = SourceField{Value: t.ModelTrim, Confidence: 0.45}
	}
	if t.ModelBody != "" {
		fields["body_style"] = SourceField{Value: t.ModelBody, Confidence: 0.50}
	}

	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Raw: raw, Fields: fields}
}

// FetchByMakeYear ดึงรุ่นแรกที่พบเมื่อยังไม่รู้ model (fallback ทุกยี่ห้อ)
func (s *CarQuery) FetchByMakeYear(ctx context.Context, vehicleMake, year string) RawResult {
	params := url.Values{
		"cmd":  {"getModels"},
		"make": {vehicleMake},
		"year": {year},
	}
	apiURL := "https://www.carqueryapi.com/api/0.3/?" + params.Encode()

	body, err := s.client.Get(ctx, apiURL, map[string]string{
		"User-Agent": "VINIntelligence/1.0 (vehicle-lookup-service)",
	})
	if err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	var resp struct {
		Models []struct {
			ModelName string `json:"model_name"`
		} `json:"Models"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}
	if len(resp.Models) == 0 {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("no models found")}
	}

	firstModel := resp.Models[0].ModelName
	return s.FetchByMakeModelYear(ctx, vehicleMake, firstModel, year)
}

// Fetch satisfies the Source interface but CarQuery requires make/model/year context
func (s *CarQuery) Fetch(ctx context.Context, vin string) RawResult {
	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: fmt.Errorf("carquery requires make/model/year context")}
}
