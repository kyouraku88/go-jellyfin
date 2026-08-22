package jellyfin

import (
	"context"
	"fmt"
)

// ShowService provides methods for the /Shows endpoints.
type ShowService service

// GetEpisodes returns the episodes of a series.
func (s *ShowService) GetEpisodes(ctx context.Context, seriesID string) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		SetPathParam("seriesId", seriesID).
		Get("/Shows/{seriesId}/Episodes")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get episodes for series %s: %w", seriesID, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get episodes for series %s: %w", seriesID, err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// GetSeasons returns the seasons of a series.
func (s *ShowService) GetSeasons(ctx context.Context, seriesID string) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		SetPathParam("seriesId", seriesID).
		Get("/Shows/{seriesId}/Seasons")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get seasons for series %s: %w", seriesID, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get seasons for series %s: %w", seriesID, err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// GetNextUp returns episodes a user should continue watching next.
func (s *ShowService) GetNextUp(ctx context.Context) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		Get("/Shows/NextUp")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get next up: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get next up: %w", err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// GetUpcoming returns upcoming (unreleased) episodes.
func (s *ShowService) GetUpcoming(ctx context.Context) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		Get("/Shows/Upcoming")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get upcoming episodes: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get upcoming episodes: %w", err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}
