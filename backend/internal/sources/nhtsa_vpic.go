package sources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
)

type NHTSAVpic struct {
	client *httpclient.Client
}

func NewNHTSAVpic(client *httpclient.Client) *NHTSAVpic {
	return &NHTSAVpic{client: client}
}

func (s *NHTSAVpic) Name() string { return "nhtsa_vpic" }
func (s *NHTSAVpic) Tier() int    { return 1 }

type vpicResponse struct {
	Results []vpicResult `json:"Results"`
	Message string       `json:"Message"`
}

type vpicResult struct {
	Variable string `json:"Variable"`
	Value    string `json:"Value"`
}

func (s *NHTSAVpic) Fetch(ctx context.Context, vin string) RawResult {
	url := fmt.Sprintf("https://vpic.nhtsa.dot.gov/api/vehicles/decodevin/%s?format=json", vin)
	body, err := s.client.Get(ctx, url, nil)
	if err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	var resp vpicResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	fields := make(map[string]SourceField)
	raw := make(map[string]any)

	for _, r := range resp.Results {
		if r.Value == "" || r.Value == "Not Applicable" || r.Value == "0" {
			continue
		}
		raw[r.Variable] = r.Value

		switch r.Variable {
		case "Make":
			fields["make"] = SourceField{Value: r.Value, Confidence: 0.95}
		case "Model":
			fields["model"] = SourceField{Value: r.Value, Confidence: 0.90}
		case "Model Year":
			fields["model_year"] = SourceField{Value: r.Value, Confidence: 0.95}
		case "Trim":
			fields["trim"] = SourceField{Value: r.Value, Confidence: 0.80}
		case "Body Class":
			fields["body_style"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Manufacturer Name":
			fields["manufacturer"] = SourceField{Value: r.Value, Confidence: 0.95}
		case "Plant Country":
			fields["country_of_manufacture"] = SourceField{Value: r.Value, Confidence: 0.90}
		case "Plant City":
			fields["plant_city"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Engine Displacement (CC)":
			fields["engine_displacement_cc"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Fuel Type - Primary":
			fields["fuel_type"] = SourceField{Value: r.Value, Confidence: 0.90}
		case "Transmission Style":
			fields["transmission_type"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Drive Type":
			fields["drivetrain"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Number of Doors":
			fields["doors"] = SourceField{Value: r.Value, Confidence: 0.90}
		case "Number of Seat Rows":
			fields["seats"] = SourceField{Value: r.Value, Confidence: 0.75}
		case "Engine Number of Cylinders":
			fields["engine_cylinders"] = SourceField{Value: r.Value, Confidence: 0.85}
		case "Engine Model":
			fields["engine_type"] = SourceField{Value: r.Value, Confidence: 0.80}
		}
	}

	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Raw: raw, Fields: fields}
}
