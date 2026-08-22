package jellyfin

import (
	"context"
	"fmt"
)

// UserService provides methods for the /Users endpoints.
type UserService service

// GetUsers returns all users on the server.
func (s *UserService) GetUsers(ctx context.Context) ([]UserDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&[]UserDto{}).
		Get("/Users")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get users: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get users: %w", err)
	}

	return derefResult[[]UserDto](resp)
}

// GetPublicUsers returns the users visible without authentication.
func (s *UserService) GetPublicUsers(ctx context.Context) ([]UserDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&[]UserDto{}).
		Get("/Users/Public")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get public users: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get public users: %w", err)
	}

	return derefResult[[]UserDto](resp)
}

// GetCurrentUser returns the user the client is currently authenticated as.
func (s *UserService) GetCurrentUser(ctx context.Context) (*UserDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&UserDto{}).
		Get("/Users/Me")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get current user: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get current user: %w", err)
	}

	return ptrResult[UserDto](resp)
}

// GetByID returns a single user by ID.
func (s *UserService) GetByID(ctx context.Context, id string) (*UserDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&UserDto{}).
		SetPathParam("id", id).
		Get("/Users/{id}")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get user %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get user %s: %w", id, err)
	}

	return ptrResult[UserDto](resp)
}

// Delete removes a user by ID.
func (s *UserService) Delete(ctx context.Context, id string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", id).
		Delete("/Users/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: delete user %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: delete user %s: %w", id, err)
	}

	return nil
}
