package jellyfin

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// ShowService provides methods for the /Shows endpoints.
type ShowService service

// GetEpisodesOption is a functional option for ShowService.GetEpisodes.
type GetEpisodesOption func(*resty.Request)

// WithEpisodesUserID scopes episodes to a specific user's view.
func WithEpisodesUserID(id string) GetEpisodesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("userId", id)
	}
}

// WithEpisodesFields requests additional fields to include in each episode.
func WithEpisodesFields(fields ...string) GetEpisodesOption {
	return func(r *resty.Request) {
		for _, f := range fields {
			r.QueryParam.Add("fields", f)
		}
	}
}

// WithEpisodesIsMissing filters episodes on whether they are missing a file.
func WithEpisodesIsMissing(v bool) GetEpisodesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("isMissing", strconv.FormatBool(v))
	}
}

// GetEpisodes returns the episodes of a series.
func (s *ShowService) GetEpisodes(ctx context.Context, seriesID string, opts ...GetEpisodesOption) (*QueryResult[BaseItem], error) {
	req := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		SetPathParam("seriesId", seriesID)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/Shows/{seriesId}/Episodes")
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
