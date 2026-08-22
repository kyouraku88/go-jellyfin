package jellyfin

import (
	"context"
	"fmt"
)

// PlaylistService provides methods for the /Playlists endpoints.
type PlaylistService service

// CreatePlaylistDto is the request body for PlaylistService.Create.
type CreatePlaylistDto struct {
	Name      *string  `json:"Name,omitempty"`
	IDs       []string `json:"Ids,omitempty"`
	UserID    *string  `json:"UserId,omitempty"`
	MediaType *string  `json:"MediaType,omitempty"`
	IsPublic  *bool    `json:"IsPublic,omitempty"`
}

// PlaylistCreationResult is returned after creating a playlist.
type PlaylistCreationResult struct {
	ID *string `json:"Id,omitempty"`
}

// PlaylistDto describes a playlist.
type PlaylistDto struct {
	ID         *string  `json:"Id,omitempty"`
	Name       *string  `json:"Name,omitempty"`
	OpenAccess *bool    `json:"OpenAccess,omitempty"`
	ItemIDs    []string `json:"ItemIds,omitempty"`
}

// Create creates a new playlist.
func (s *PlaylistService) Create(ctx context.Context, body CreatePlaylistDto) (*PlaylistCreationResult, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&PlaylistCreationResult{}).
		SetBody(body).
		Post("/Playlists")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: create playlist: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: create playlist: %w", err)
	}

	return ptrResult[PlaylistCreationResult](resp)
}

// Get returns a playlist by ID.
func (s *PlaylistService) Get(ctx context.Context, id string) (*PlaylistDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&PlaylistDto{}).
		SetPathParam("id", id).
		Get("/Playlists/{id}")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get playlist %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get playlist %s: %w", id, err)
	}

	return ptrResult[PlaylistDto](resp)
}

// GetItems returns the items in a playlist.
func (s *PlaylistService) GetItems(ctx context.Context, id string) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		SetPathParam("id", id).
		Get("/Playlists/{id}/Items")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get playlist items %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get playlist items %s: %w", id, err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// AddItem adds an item to a playlist.
func (s *PlaylistService) AddItem(ctx context.Context, playlistID, itemID string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", playlistID).
		SetQueryParam("ids", itemID).
		Post("/Playlists/{id}/Items")
	if err != nil {
		return fmt.Errorf("jellyfin: add item %s to playlist %s: %w", itemID, playlistID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: add item %s to playlist %s: %w", itemID, playlistID, err)
	}

	return nil
}

// RemoveItem removes a playlist entry from a playlist.
func (s *PlaylistService) RemoveItem(ctx context.Context, playlistID, entryID string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", playlistID).
		SetQueryParam("entryIds", entryID).
		Delete("/Playlists/{id}/Items")
	if err != nil {
		return fmt.Errorf("jellyfin: remove entry %s from playlist %s: %w", entryID, playlistID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: remove entry %s from playlist %s: %w", entryID, playlistID, err)
	}

	return nil
}
