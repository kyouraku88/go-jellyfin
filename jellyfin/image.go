package jellyfin

import (
	"context"
	"fmt"
)

// ImageService provides methods for the /Items/{id}/Images and /UserImage endpoints.
type ImageService service

// GetItemImage returns the raw image bytes and content type for an item's image.
func (s *ImageService) GetItemImage(ctx context.Context, itemID, imageType string) ([]byte, string, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID).
		SetPathParam("type", imageType).
		Get("/Items/{id}/Images/{type}")
	if err != nil {
		return nil, "", fmt.Errorf("jellyfin: get item image %s/%s: %w", itemID, imageType, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, "", fmt.Errorf("jellyfin: get item image %s/%s: %w", itemID, imageType, err)
	}

	return resp.Body(), resp.Header().Get("Content-Type"), nil
}

// SetItemImage uploads image data for an item.
func (s *ImageService) SetItemImage(ctx context.Context, itemID, imageType string, data []byte, contentType string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", contentType).
		SetPathParam("id", itemID).
		SetPathParam("type", imageType).
		SetBody(data).
		Post("/Items/{id}/Images/{type}")
	if err != nil {
		return fmt.Errorf("jellyfin: set item image %s/%s: %w", itemID, imageType, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: set item image %s/%s: %w", itemID, imageType, err)
	}

	return nil
}

// DeleteItemImage deletes an item's image.
func (s *ImageService) DeleteItemImage(ctx context.Context, itemID, imageType string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", itemID).
		SetPathParam("type", imageType).
		Delete("/Items/{id}/Images/{type}")
	if err != nil {
		return fmt.Errorf("jellyfin: delete item image %s/%s: %w", itemID, imageType, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: delete item image %s/%s: %w", itemID, imageType, err)
	}

	return nil
}

// GetUserImage returns the raw image bytes and content type for a user's profile image.
func (s *ImageService) GetUserImage(ctx context.Context, userID string) ([]byte, string, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParam("userId", userID).
		Get("/UserImage")
	if err != nil {
		return nil, "", fmt.Errorf("jellyfin: get user image %s: %w", userID, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, "", fmt.Errorf("jellyfin: get user image %s: %w", userID, err)
	}

	return resp.Body(), resp.Header().Get("Content-Type"), nil
}

// SetUserImage uploads a profile image for a user.
func (s *ImageService) SetUserImage(ctx context.Context, userID string, data []byte, contentType string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", contentType).
		SetQueryParam("userId", userID).
		SetBody(data).
		Post("/UserImage")
	if err != nil {
		return fmt.Errorf("jellyfin: set user image %s: %w", userID, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: set user image %s: %w", userID, err)
	}

	return nil
}
