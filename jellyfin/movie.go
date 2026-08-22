package jellyfin

import (
	"context"
	"fmt"
)

// MovieService provides methods for the /Movies endpoints.
type MovieService service

// RecommendationDto is a group of recommended items sharing a rationale.
type RecommendationDto struct {
	Items              []BaseItem `json:"Items,omitempty"`
	RecommendationType *string    `json:"RecommendationType,omitempty"`
	BaselineItemName   *string    `json:"BaselineItemName,omitempty"`
	CategoryID         *string    `json:"CategoryId,omitempty"`
}

// GetRecommendations returns movie recommendations grouped by rationale.
func (s *MovieService) GetRecommendations(ctx context.Context) ([]RecommendationDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&[]RecommendationDto{}).
		Get("/Movies/Recommendations")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get movie recommendations: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get movie recommendations: %w", err)
	}

	return derefResult[[]RecommendationDto](resp)
}
