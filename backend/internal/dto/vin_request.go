package dto

type LookupRequest struct {
	VIN           string `json:"vin" binding:"required"`
	MarketHint    string `json:"market_hint"`   // TH, MY, SG, VN
	RequesterRole string `json:"requester_role"` // buyer, seller, dealer
	Options       struct {
		Depth                string `json:"depth"`                  // standard, deep
		IncludeMarketPricing bool   `json:"include_market_pricing"`
		IncludeHistorySignals bool  `json:"include_history_signals"`
		IncludeRecalls       bool   `json:"include_recalls"`
	} `json:"options"`
}

type JobStatusRequest struct {
	JobID string `uri:"job_id" binding:"required"`
}
