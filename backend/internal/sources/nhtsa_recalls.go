package sources

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
)

type NHTSARecalls struct {
	client *httpclient.Client
}

func NewNHTSARecalls(client *httpclient.Client) *NHTSARecalls {
	return &NHTSARecalls{client: client}
}

func (s *NHTSARecalls) Name() string { return "nhtsa_recalls" }
func (s *NHTSARecalls) Tier() int    { return 1 }

type recallResponse struct {
	Results []recallResult `json:"results"`
}

type recallResult struct {
	NHTSACampaignNumber string `json:"NHTSACampaignNumber"`
	Component           string `json:"Component"`
	Summary             string `json:"Summary"`
	Remedy              string `json:"Remedy"`
	RemedyDescription   string `json:"RemedyDescription"`
}

func (s *NHTSARecalls) Fetch(ctx context.Context, vin string) RawResult {
	url := fmt.Sprintf("https://api.nhtsa.gov/recalls/recallsByVehicle?vin=%s", vin)
	body, err := s.client.Get(ctx, url, nil)
	if err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	var resp recallResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return RawResult{SourceName: s.Name(), Tier: s.Tier(), Error: err}
	}

	raw := map[string]any{"recalls": resp.Results}
	fields := map[string]SourceField{
		"recall_count": {Value: len(resp.Results), Confidence: 0.95},
		"recalls_raw":  {Value: resp.Results, Confidence: 0.95},
	}

	return RawResult{SourceName: s.Name(), Tier: s.Tier(), Raw: raw, Fields: fields}
}
