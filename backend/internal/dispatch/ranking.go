package dispatch

import (
	"context"
	"math"
	"sort"

	"github.com/CollCaz/CS348-Project/internal/routing"
)

const (
	rankingTravelTime = "travel_time"
	rankingDistance   = "distance"
)

type candidate struct {
	ambulanceID   int64
	unitNumber    string
	responderID   int64
	responderName string
	location      routing.Point
}

type rankedCandidate struct {
	AmbulanceID              int64    `json:"ambulance_id"`
	UnitNumber               string   `json:"unit_number"`
	ResponderID              int64    `json:"responder_id"`
	ResponderName            string   `json:"responder_name"`
	DistanceMeters           float64  `json:"distance_meters"`
	EstimatedDurationSeconds *float64 `json:"estimated_duration_seconds"`
}

type ranking struct {
	RankingMethod string            `json:"ranking_method"`
	Candidates    []rankedCandidate `json:"candidates"`
}

type durationProvider interface {
	Durations(context.Context, []routing.Point, routing.Point) ([]float64, error)
}

func rankCandidates(ctx context.Context, candidates []candidate, incident routing.Point, provider durationProvider) (ranking, error) {
	result := ranking{RankingMethod: rankingDistance, Candidates: make([]rankedCandidate, len(candidates))}
	if len(candidates) == 0 {
		return result, nil
	}

	origins := make([]routing.Point, len(candidates))
	for i, candidate := range candidates {
		distance, err := routing.HaversineMeters(candidate.location, incident)
		if err != nil {
			return ranking{}, err
		}
		origins[i] = candidate.location
		result.Candidates[i] = rankedCandidate{
			AmbulanceID: candidate.ambulanceID, UnitNumber: candidate.unitNumber,
			ResponderID: candidate.responderID, ResponderName: candidate.responderName,
			DistanceMeters: distance,
		}
	}

	if provider != nil {
		durations, err := provider.Durations(ctx, origins, incident)
		if err == nil && len(durations) == len(candidates) {
			valid := true
			for _, duration := range durations {
				if duration < 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
					valid = false
					break
				}
			}
			if valid {
				result.RankingMethod = rankingTravelTime
				for i, duration := range durations {
					result.Candidates[i].EstimatedDurationSeconds = &duration
				}
			}
		}
	}

	sort.Slice(result.Candidates, func(i, j int) bool {
		a, b := result.Candidates[i], result.Candidates[j]
		if result.RankingMethod == rankingTravelTime && *a.EstimatedDurationSeconds != *b.EstimatedDurationSeconds {
			return *a.EstimatedDurationSeconds < *b.EstimatedDurationSeconds
		}
		if result.RankingMethod == rankingDistance && a.DistanceMeters != b.DistanceMeters {
			return a.DistanceMeters < b.DistanceMeters
		}
		return a.AmbulanceID < b.AmbulanceID
	})
	return result, nil
}
