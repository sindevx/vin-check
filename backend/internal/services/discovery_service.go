package services

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/sinkerd/vin-vehicle/internal/sources"
	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
)

type DiscoveryService struct {
	sources []sources.Source
	carq    *sources.CarQuery
}

func NewDiscoveryService(hc *httpclient.Client) *DiscoveryService {
	return &DiscoveryService{
		sources: []sources.Source{
			sources.NewNHTSAVpic(hc),    // tier 1 — US decode
			sources.NewNHTSARecalls(hc), // tier 1 — US recalls
			sources.NewVinStructural(),  // tier 2 — WMI/VDS
			sources.NewMcpVin(hc),       // tier 2 — WMI/year ข้ามประเทศ
			sources.NewVinBaseline(),    // tier 3 — ข้อมูลขั้นต่ำทุก VIN
		},
		carq: sources.NewCarQuery(hc),
	}
}

type DiscoveryResult struct {
	Results      []sources.RawResult
	DurationMS   int64
	QueriedNames []string
	SuccessNames []string
}

// Discover รันทุกแหล่งแบบขนาน แล้ว fallback CarQuery เมื่อมี make+year
func (d *DiscoveryService) Discover(ctx context.Context, vin string, globalTimeoutMS int) DiscoveryResult {
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(globalTimeoutMS)*time.Millisecond)
	defer cancel()

	var mu sync.Mutex
	var results []sources.RawResult
	var wg sync.WaitGroup

	start := time.Now()
	queried := make([]string, 0, len(d.sources)+1)

	for _, src := range d.sources {
		queried = append(queried, src.Name())
		wg.Add(1)
		go func(s sources.Source) {
			defer wg.Done()
			r := s.Fetch(timeoutCtx, vin)
			mu.Lock()
			results = append(results, r)
			mu.Unlock()
		}(src)
	}
	wg.Wait()

	make, model, year := extractMakeModelYear(results)

	// CarQuery: ลอง make+model+year ก่อน แล้วค่อย make+year (เลือกรุ่นแรก)
	if make != "" && year != "" {
		queried = append(queried, d.carq.Name())
		var cq sources.RawResult
		if model != "" {
			cq = d.carq.FetchByMakeModelYear(timeoutCtx, strings.ToLower(make), strings.ToLower(model), year)
		} else {
			cq = d.carq.FetchByMakeYear(timeoutCtx, strings.ToLower(make), year)
		}
		results = append(results, cq)
	}

	successful := []string{}
	for _, r := range results {
		if r.Error == nil && len(r.Fields) > 0 {
			successful = append(successful, r.SourceName)
		}
	}

	return DiscoveryResult{
		Results:      results,
		DurationMS:   time.Since(start).Milliseconds(),
		QueriedNames: queried,
		SuccessNames: successful,
	}
}

func extractMakeModelYear(results []sources.RawResult) (make, model, year string) {
	priority := []string{"nhtsa_vpic", "vin_structural", "mcp_vin", "carquery", "vin_baseline"}
	for _, srcName := range priority {
		for _, r := range results {
			if r.SourceName != srcName || r.Error != nil {
				continue
			}
			if make == "" {
				if f, ok := r.Fields["make"]; ok {
					if v, ok := f.Value.(string); ok && v != "" && v != "Unknown" {
						make = v
					}
				}
			}
			if model == "" {
				if f, ok := r.Fields["model"]; ok {
					if v, ok := f.Value.(string); ok && v != "" {
						model = v
					}
				}
			}
			if year == "" {
				if f, ok := r.Fields["model_year"]; ok {
					year, _ = f.Value.(string)
				}
			}
		}
	}
	return
}
