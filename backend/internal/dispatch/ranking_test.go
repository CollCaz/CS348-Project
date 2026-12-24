package dispatch

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/CollCaz/CS348-Project/internal/routing"
	"github.com/stretchr/testify/require"
)

type durationStub struct {
	values  []float64
	err     error
	calls   int
	origins []routing.Point
	target  routing.Point
}

func (s *durationStub) Durations(_ context.Context, origins []routing.Point, target routing.Point) ([]float64, error) {
	s.calls++
	s.origins = origins
	s.target = target
	return s.values, s.err
}

func testCandidates() []candidate {
	return []candidate{
		{ambulanceID: 3, unitNumber: "U3", responderID: 13, responderName: "Third", location: routing.Point{Longitude: 2}},
		{ambulanceID: 1, unitNumber: "U1", responderID: 11, responderName: "First", location: routing.Point{Longitude: 1}},
		{ambulanceID: 2, unitNumber: "U2", responderID: 12, responderName: "Second", location: routing.Point{Longitude: 3}},
	}
}

func TestRankCandidatesByTravelTime(t *testing.T) {
	provider := &durationStub{values: []float64{20, 10, 10}}
	got, err := rankCandidates(t.Context(), testCandidates(), routing.Point{}, provider)
	require.NoError(t, err)
	require.Equal(t, rankingTravelTime, got.RankingMethod)
	require.Equal(t, []int64{1, 2, 3}, []int64{
		got.Candidates[0].AmbulanceID, got.Candidates[1].AmbulanceID, got.Candidates[2].AmbulanceID,
	})
	require.Equal(t, []float64{10, 10, 20}, []float64{
		*got.Candidates[0].EstimatedDurationSeconds,
		*got.Candidates[1].EstimatedDurationSeconds,
		*got.Candidates[2].EstimatedDurationSeconds,
	})
	require.Equal(t, 1, provider.calls)
	require.Equal(t, routing.Point{Longitude: 2}, provider.origins[0])
	require.Equal(t, routing.Point{}, provider.target)
	require.Equal(t, "U1", got.Candidates[0].UnitNumber)
}

func TestRankCandidatesFallsBackAsAGroup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		provider durationProvider
	}{
		{name: "provider error", provider: &durationStub{err: errors.New("unavailable")}},
		{name: "incomplete", provider: &durationStub{values: []float64{1, 2}}},
		{name: "negative", provider: &durationStub{values: []float64{1, -1, 3}}},
		{name: "not a number", provider: &durationStub{values: []float64{1, math.NaN(), 3}}},
		{name: "infinite", provider: &durationStub{values: []float64{1, math.Inf(1), 3}}},
		{name: "disabled", provider: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rankCandidates(t.Context(), testCandidates(), routing.Point{}, tc.provider)
			require.NoError(t, err)
			require.Equal(t, rankingDistance, got.RankingMethod)
			require.Equal(t, []int64{1, 3, 2}, []int64{
				got.Candidates[0].AmbulanceID, got.Candidates[1].AmbulanceID, got.Candidates[2].AmbulanceID,
			})
			for _, candidate := range got.Candidates {
				require.Nil(t, candidate.EstimatedDurationSeconds)
			}
		})
	}
}

func TestRankCandidatesEmpty(t *testing.T) {
	provider := &durationStub{}
	got, err := rankCandidates(t.Context(), nil, routing.Point{}, provider)
	require.NoError(t, err)
	require.Equal(t, rankingDistance, got.RankingMethod)
	require.Empty(t, got.Candidates)
	require.Zero(t, provider.calls)
}

func TestRankCandidatesBreaksDistanceTiesByAmbulanceID(t *testing.T) {
	candidates := []candidate{
		{ambulanceID: 5, location: routing.Point{Longitude: -1}},
		{ambulanceID: 2, location: routing.Point{Longitude: 1}},
	}
	got, err := rankCandidates(t.Context(), candidates, routing.Point{}, nil)
	require.NoError(t, err)
	require.Equal(t, []int64{2, 5}, []int64{got.Candidates[0].AmbulanceID, got.Candidates[1].AmbulanceID})
}

func TestRankCandidatesRejectsInvalidCoordinates(t *testing.T) {
	_, err := rankCandidates(t.Context(), []candidate{{location: routing.Point{Latitude: 91}}}, routing.Point{}, nil)
	require.Error(t, err)
}
