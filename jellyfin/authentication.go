package jellyfin

import (
	"context"
	"fmt"
)

// AuthenticationService provides methods for the /Users/Authenticate* endpoints.
type AuthenticationService service

// AuthenticateUserByNameRequest is the request body for AuthenticateByName.
type AuthenticateUserByNameRequest struct {
	Username string `json:"Username"`
	Pw       string `json:"Pw"`
}

// AuthenticationResult is returned on successful authentication.
type AuthenticationResult struct {
	User        *UserDto        `json:"User,omitempty"`
	SessionInfo *SessionInfoDto `json:"SessionInfo,omitempty"`
	AccessToken *string         `json:"AccessToken,omitempty"`
	ServerID    *string         `json:"ServerId,omitempty"`
}

// AuthenticateByName authenticates a user by username and password. No API
// key or session token is required for this call: the Authorization header
// carries the client's identity fields (Client, Device, DeviceId, Version)
// without a Token. On success, use the returned AccessToken with WithAPIKey
// to construct an authenticated client.
func (s *AuthenticationService) AuthenticateByName(ctx context.Context, body AuthenticateUserByNameRequest) (*AuthenticationResult, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Authorization", s.noTokenAuthHeader()).
		SetResult(&AuthenticationResult{}).
		SetBody(body).
		Post("/Users/AuthenticateByName")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: authenticate by name: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: authenticate by name: %w", err)
	}

	return ptrResult[AuthenticationResult](resp)
}

// noTokenAuthHeader builds the MediaBrowser Authorization header without a
// Token field, for calls that happen before a token exists.
func (s *AuthenticationService) noTokenAuthHeader() string {
	return fmt.Sprintf(
		`MediaBrowser Client=%q, Device=%q, DeviceId=%q, Version=%q`,
		s.clientName, s.deviceName, s.deviceID, s.version,
	)
}
