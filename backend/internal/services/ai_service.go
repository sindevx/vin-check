package services

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/sinkerd/vin-vehicle/internal/dto"
	"github.com/sinkerd/vin-vehicle/internal/sources"
)

// SynthesisService merges multi-source raw results into a canonical VINResult
// using deterministic tier-priority rules — no external API required.
type SynthesisService struct{}

func NewSynthesisService() *SynthesisService { return &SynthesisService{} }

type mergedField struct {
	value      any
	confidence float64
	srcs       []string
}

// Synthesize picks the best value per field (highest tier → highest confidence),
// then assembles the canonical VINResult.
func (s *SynthesisService) Synthesize(_ context.Context, vin string, rawResults []sources.RawResult) (*dto.VINResult, error) {
	// Lowest tier number = highest authority; sort ascending.
	sorted := make([]sources.RawResult, len(rawResults))
	copy(sorted, rawResults)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Tier < sorted[j].Tier
	})

	merged := make(map[string]mergedField)
	for _, r := range sorted {
		if r.Error != nil {
			continue
		}
		for name, sf := range r.Fields {
			if sf.Value == nil {
				continue
			}
			existing, exists := merged[name]
			if !exists {
				merged[name] = mergedField{
					value:      sf.Value,
					confidence: sf.Confidence,
					srcs:       []string{r.SourceName},
				}
			} else {
				newSrcs := append(existing.srcs, r.SourceName) //nolint:gocritic
				newConf := existing.confidence
				newVal := existing.value
				if sf.Confidence > newConf {
					newConf = sf.Confidence
					newVal = sf.Value
				}
				merged[name] = mergedField{value: newVal, confidence: newConf, srcs: newSrcs}
			}
		}
	}

	pick := func(name string) dto.ConfidenceField {
		m, ok := merged[name]
		if !ok || m.value == nil {
			return dto.ConfidenceField{}
		}
		return dto.ConfidenceField{
			Value:      m.value,
			Confidence: m.confidence,
			Sources:    m.srcs,
			Inferred:   m.confidence <= 0.50,
		}
	}

	identity := dto.IdentityGroup{
		Make:                 pick("make"),
		Model:                pick("model"),
		ModelYear:            pick("model_year"),
		Trim:                 pick("trim"),
		BodyStyle:            pick("body_style"),
		CountryOfManufacture: pick("country_of_manufacture"),
		Manufacturer:         pick("manufacturer"),
		PlantCity:            pick("plant_city"),
	}
	specs := dto.SpecsGroup{
		EngineDisplacementCC: pick("engine_displacement_cc"),
		EngineType:           pick("engine_type"),
		FuelType:             pick("fuel_type"),
		TransmissionType:     pick("transmission_type"),
		Drivetrain:           pick("drivetrain"),
		Doors:                pick("doors"),
		Seats:                pick("seats"),
		CurbWeightKG:         pick("curb_weight_kg"),
	}

	// แหล่งที่คืน field จริงเท่านั้น
	sourceSet := make(map[string]struct{})
	for _, r := range sorted {
		if r.Error == nil && len(r.Fields) > 0 {
			sourceSet[r.SourceName] = struct{}{}
		}
	}
	allSrcs := make([]string, 0, len(sourceSet))
	for n := range sourceSet {
		allSrcs = append(allSrcs, n)
	}
	sort.Strings(allSrcs)

	identity.Confidence = avgConfidence(identity.Make, identity.Model, identity.ModelYear, identity.Manufacturer)
	identity.Sources = allSrcs
	specs.Confidence = avgConfidence(specs.EngineType, specs.FuelType, specs.TransmissionType)
	specs.Sources = allSrcs

	// Recalls from nhtsa_recalls source.
	history := dto.HistorySignalsGroup{
		TitleStatus: "unknown",
		OpenRecalls: []dto.RecallItem{},
		Sources:     []string{},
	}
	for _, r := range sorted {
		if r.SourceName == "nhtsa_recalls" && r.Error == nil {
			if raw, ok := r.Raw["recalls"]; ok {
				history.OpenRecalls = parseRecalls(raw)
				history.Sources = []string{"nhtsa_recalls"}
			}
			break
		}
	}
	// หมายเหตุจาก structural / mcp decode
	var noteParts []string
	for _, r := range sorted {
		if r.Error != nil {
			continue
		}
		if r.SourceName == "vin_structural" {
			if notes, ok := r.Raw["notes"].([]string); ok {
				noteParts = append(noteParts, notes...)
			}
		}
	}
	if len(noteParts) > 0 {
		history.Note = strings.Join(noteParts, " · ")
	}

	// Data completeness over key fields.
	keyFields := []dto.ConfidenceField{
		identity.Make, identity.Model, identity.ModelYear, identity.Trim,
		identity.BodyStyle, identity.CountryOfManufacture, identity.Manufacturer,
		specs.EngineType, specs.FuelType, specs.TransmissionType,
		specs.Drivetrain, specs.Doors, specs.Seats, specs.EngineDisplacementCC,
	}
	filled, confSum := 0, 0.0
	for _, f := range keyFields {
		if f.Value != nil {
			filled++
			confSum += f.Confidence
		}
	}
	completeness := float64(filled) / float64(len(keyFields)) * 100
	var overallConf float64
	if filled > 0 {
		overallConf = confSum / float64(filled)
	}

	stopReason := "sources_exhausted"
	if completeness >= 80 {
		stopReason = "rich_profile"
	} else if filled > 0 {
		stopReason = "partial_profile"
	}

	profileTier := tier(completeness, filled)
	if profileTier != "not_found" && history.Note == "" && completeness < 50 {
		history.Note = "Partial data from VIN decode — confirm year, model, and specs with seller documents or inspection before buying."
	}

	return &dto.VINResult{
		VIN:                 vin,
		ProfileTier:         profileTier,
		OverallConfidence:   round2(overallConf),
		DataCompletenessPct: round2(completeness),
		Identity:            identity,
		Specs:               specs,
		HistorySignals:      history,
		MarketHints:         dto.MarketHintsGroup{Sources: []string{}},
		Metadata: dto.ResultMeta{
			StopReason: stopReason,
			QueriedAt:  time.Now(),
		},
	}, nil
}

func avgConfidence(fields ...dto.ConfidenceField) float64 {
	total, n := 0.0, 0
	for _, f := range fields {
		if f.Value != nil {
			total += f.Confidence
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return round2(total / float64(n))
}

// tier — ถ้ามีข้อมูลอย่างน้อย 1 field จะไม่คืน not_found (เหมาะกับ buyer/seller)
func tier(pct float64, filled int) string {
	if filled == 0 {
		return "not_found"
	}
	switch {
	case pct >= 80:
		return "rich"
	case pct >= 50:
		return "standard"
	default:
		return "sparse"
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// parseRecalls marshals the raw recall slice from nhtsa_recalls into RecallItems.
func parseRecalls(v any) []dto.RecallItem {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var raw []struct {
		NHTSACampaignNumber string `json:"NHTSACampaignNumber"`
		Component           string `json:"Component"`
		Summary             string `json:"Summary"`
		Remedy              string `json:"Remedy"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil
	}
	items := make([]dto.RecallItem, 0, len(raw))
	for _, r := range raw {
		items = append(items, dto.RecallItem{
			CampaignID: r.NHTSACampaignNumber,
			Component:  r.Component,
			Summary:    r.Summary,
			Status:     "open",
			RemedyURL:  r.Remedy,
		})
	}
	return items
}
