package dto

import "time"

// JobState is stored in Redis and returned from GET /vin/jobs/:id
type JobState struct {
	JobID      string       `json:"job_id"`
	Status     string       `json:"status"` // pending, processing, complete, error
	VIN        string       `json:"vin"`
	Result     *VINResult   `json:"result,omitempty"`
	Error      string       `json:"error,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// VINResult is the canonical vehicle profile returned to the client
type VINResult struct {
	ResultID            string          `json:"result_id"`
	VIN                 string          `json:"vin"`
	ProfileTier         string          `json:"profile_tier"` // rich, standard, sparse, not_found
	OverallConfidence   float64         `json:"overall_confidence"`
	DataCompletenessPct float64         `json:"data_completeness_pct"`
	Cached              bool            `json:"cached"`

	Identity       IdentityGroup       `json:"identity"`
	Specs          SpecsGroup          `json:"specs"`
	HistorySignals HistorySignalsGroup `json:"history_signals"`
	MarketHints    MarketHintsGroup    `json:"market_hints"`

	SellerPrompt *SellerPrompt `json:"seller_prompt,omitempty"`
	Metadata     ResultMeta   `json:"metadata"`
}

type ConfidenceField struct {
	Value      any      `json:"value"`
	Confidence float64  `json:"confidence"`
	Sources    []string `json:"sources"`
	Inferred   bool     `json:"inferred,omitempty"`
}

type IdentityGroup struct {
	Make                 ConfidenceField `json:"make"`
	Model                ConfidenceField `json:"model"`
	ModelYear            ConfidenceField `json:"model_year"`
	Trim                 ConfidenceField `json:"trim"`
	BodyStyle            ConfidenceField `json:"body_style"`
	CountryOfManufacture ConfidenceField `json:"country_of_manufacture"`
	Manufacturer         ConfidenceField `json:"manufacturer"`
	PlantCity            ConfidenceField `json:"plant_city"`
	Confidence           float64         `json:"confidence"`
	Sources              []string        `json:"sources"`
}

type SpecsGroup struct {
	EngineDisplacementCC ConfidenceField `json:"engine_displacement_cc"`
	EngineType           ConfidenceField `json:"engine_type"`
	FuelType             ConfidenceField `json:"fuel_type"`
	TransmissionType     ConfidenceField `json:"transmission_type"`
	Drivetrain           ConfidenceField `json:"drivetrain"`
	Doors                ConfidenceField `json:"doors"`
	Seats                ConfidenceField `json:"seats"`
	CurbWeightKG         ConfidenceField `json:"curb_weight_kg"`
	Confidence           float64         `json:"confidence"`
	Sources              []string        `json:"sources"`
}

type HistorySignalsGroup struct {
	TitleStatus  string       `json:"title_status"` // clean, salvage, rebuilt, unknown
	OpenRecalls  []RecallItem `json:"open_recalls"`
	Note         string       `json:"note,omitempty"`
	Sources      []string     `json:"sources"`
}

type RecallItem struct {
	CampaignID   string `json:"campaign_id"`
	Component    string `json:"component"`
	Summary      string `json:"summary"`
	Status       string `json:"status"`
	RemedyURL    string `json:"remedy_url,omitempty"`
}

type MarketHintsGroup struct {
	PriceRangeMin int    `json:"price_range_min,omitempty"`
	PriceRangeMax int    `json:"price_range_max,omitempty"`
	Currency      string `json:"currency,omitempty"`
	Note          string `json:"note,omitempty"`
	Sources       []string `json:"sources"`
}

type SellerPrompt struct {
	RequestedFields []string `json:"requested_fields"`
	Message         string   `json:"message"`
}

type ResultMeta struct {
	StopReason         string    `json:"stop_reason"`
	SourcesQueried     []string  `json:"sources_queried"`
	SourcesSuccessful  []string  `json:"sources_successful"`
	LookupDurationMS   int64     `json:"lookup_duration_ms"`
	QueriedAt          time.Time `json:"queried_at"`
}

// LookupPendingResponse is returned on cache miss (202)
type LookupPendingResponse struct {
	Status           string `json:"status"`
	JobID            string `json:"job_id"`
	EstimatedSeconds int    `json:"estimated_seconds"`
	PollURL          string `json:"poll_url"`
}

// LookupCachedResponse is returned on cache hit (200)
type LookupCachedResponse struct {
	Status string     `json:"status"`
	Cached bool       `json:"cached"`
	Data   *VINResult `json:"data"`
}
