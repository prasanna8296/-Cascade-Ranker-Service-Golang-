package service

import (
	"context"
	"math"
	"sort"
	"time"

	"cascadeService/cascadeService/gen/rankerpb"
	"cascadeService/config"
	"cascadeService/pkg/logger"
	"cascadeService/pkg/metrics"
)

// RankerService implements the gRPC server
type RankerService struct {
	rankerpb.UnimplementedRankerServer
	cfg *config.Config
}

// NewRankerService creates a new instance of RankerService
func NewRankerService(cfg *config.Config) *RankerService {
	return &RankerService{cfg: cfg}
}

// ComputeScore calculates the score given alpha, beta, coeffs, and features
func ComputeScore(alpha, beta float64, coeffs, features map[string]float64) float64 {
	sum := beta
	for f, coeff := range coeffs {
		val := features[f] // missing features default to 0
		sum += coeff * val
	}

	// clamp sum between -20 and 20
	if sum < -20 {
		sum = -20
	} else if sum > 20 {
		sum = 20
	}

	return 1 / (1 + math.Exp(-alpha*sum)) // sigmoid
}

// Search implements the Ranker gRPC method
func (s *RankerService) Search(ctx context.Context, req *rankerpb.RequestSearch) (*rankerpb.SearchResponse, error) {
	start := time.Now()

	logger.Log.Infof("Received Search request with %d candidates", len(req.Candidates))
	metrics.RequestsTotal.Inc()

	// Use request params if provided, otherwise fallback to config
	params := req.Params
	if params == nil {
		params = &rankerpb.CascadeParams{
			Alpha:  s.cfg.Alpha,
			Beta:   s.cfg.Beta,
			Coeffs: s.cfg.Coeffs,
		}
	}

	alpha := params.Alpha
	beta := params.Beta
	coeffs := params.Coeffs

	scored := make([]*rankerpb.ScoredCandidate, 0, len(req.Candidates))
	for _, cand := range req.Candidates {
		score := ComputeScore(alpha, beta, coeffs, cand.Features)

		scored = append(scored, &rankerpb.ScoredCandidate{
			Id:    cand.Id,
			Score: score,
		})
	}

	// Sort candidates by descending score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Apply top_k if requested
	topK := int(req.TopK)
	if topK > 0 && topK < len(scored) {
		scored = scored[:topK]
	}

	latency := time.Since(start).Seconds()
	metrics.RequestLatency.Observe(latency)
	logger.Log.Infof("Search completed in %.4f seconds", latency)

	return &rankerpb.SearchResponse{Candidates: scored}, nil
}
