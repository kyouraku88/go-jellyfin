package jellyfin

import (
	"context"
	"fmt"
	"time"
)

// UserDataService provides methods for the /UserItems, /UserPlayedItems, and
// /UserFavoriteItems endpoints.
type UserDataService service

// UserItemDataDto is a user's per-item state (played, favorite, rating, resume position).
type UserItemDataDto struct {
	ItemID                *string    `json:"ItemId,omitempty"`
	Rating                *float64   `json:"Rating,omitempty"`
	PlayedPercentage      *float64   `json:"PlayedPercentage,omitempty"`
	PlaybackPositionTicks int64      `json:"PlaybackPositionTicks"`
	PlayCount             int        `json:"PlayCount"`
	IsFavorite            *bool      `json:"IsFavorite,omitempty"`
	Played                *bool      `json:"Played,omitempty"`
	LastPlayedDate        *time.Time `json:"LastPlayedDate,omitempty"`
}

// Get returns the current user's per-item state.
func (s *UserDataService) Get(ctx context.Context, itemID string) (*UserItemDataDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&UserItemDataDto{}).
		SetPathParam("id", itemID).
		Get("/UserItems/{id}/UserData")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get user data for item %s: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get user data for item %s: %w", itemID, err)
	}

	return ptrResult[UserItemDataDto](resp)
}

// Update replaces the current user's per-item state.
func (s *UserDataService) Update(ctx context.Context, itemID string, body UserItemDataDto) (*UserItemDataDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&UserItemDataDto{}).
		SetPathParam("id", itemID).
		SetBody(body).
		Post("/UserItems/{id}/UserData")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: update user data for item %s: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: update user data for item %s: %w", itemID, err)
	}

	return ptrResult[UserItemDataDto](resp)
}

// MarkPlayed marks an item as played. Passing WithUserID scopes the mark to
// that user instead of the currently authenticated one.
func (s *UserDataService) MarkPlayed(ctx context.Context, itemID string, opts ...GetItemsOption) error {
	req := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Post("/UserPlayedItems/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: mark item %s played: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: mark item %s played: %w", itemID, err)
	}

	return nil
}

// MarkUnplayed marks an item as unplayed. Passing WithUserID scopes the mark
// to that user instead of the currently authenticated one.
func (s *UserDataService) MarkUnplayed(ctx context.Context, itemID string, opts ...GetItemsOption) error {
	req := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Delete("/UserPlayedItems/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: mark item %s unplayed: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: mark item %s unplayed: %w", itemID, err)
	}

	return nil
}

// MarkFavorite marks an item as a favorite for the current user.
func (s *UserDataService) MarkFavorite(ctx context.Context, itemID string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID).
		Post("/UserFavoriteItems/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: mark item %s favorite: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: mark item %s favorite: %w", itemID, err)
	}

	return nil
}

// UnmarkFavorite removes an item from the current user's favorites.
func (s *UserDataService) UnmarkFavorite(ctx context.Context, itemID string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID).
		Delete("/UserFavoriteItems/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: unmark item %s favorite: %w", itemID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: unmark item %s favorite: %w", itemID, err)
	}

	return nil
}
