package jellyfin

import (
	"context"
	"fmt"
)

// SystemService provides methods for the /System endpoints.
type SystemService service

// PublicSystemInfo is the subset of server info available without authentication.
type PublicSystemInfo struct {
	LocalAddress           *string `json:"LocalAddress,omitempty"`
	ServerName             *string `json:"ServerName,omitempty"`
	Version                *string `json:"Version,omitempty"`
	ProductName            *string `json:"ProductName,omitempty"`
	OperatingSystem        *string `json:"OperatingSystem,omitempty"`
	ID                     *string `json:"Id,omitempty"`
	StartupWizardCompleted *bool   `json:"StartupWizardCompleted,omitempty"`
}

// SystemInfo is the full server info returned to an authenticated caller.
type SystemInfo struct {
	LocalAddress           *string `json:"LocalAddress,omitempty"`
	ServerName             *string `json:"ServerName,omitempty"`
	Version                *string `json:"Version,omitempty"`
	ProductName            *string `json:"ProductName,omitempty"`
	OperatingSystem        *string `json:"OperatingSystem,omitempty"`
	ID                     *string `json:"Id,omitempty"`
	StartupWizardCompleted *bool   `json:"StartupWizardCompleted,omitempty"`
	HasUpdateAvailable     *bool   `json:"HasUpdateAvailable,omitempty"`
}

// GetPublicInfo returns public server info without requiring authentication.
func (s *SystemService) GetPublicInfo(ctx context.Context) (*PublicSystemInfo, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&PublicSystemInfo{}).
		Get("/System/Info/Public")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get public system info: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get public system info: %w", err)
	}

	return ptrResult[PublicSystemInfo](resp)
}

// GetInfo returns full server info; requires authentication.
func (s *SystemService) GetInfo(ctx context.Context) (*SystemInfo, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&SystemInfo{}).
		Get("/System/Info")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get system info: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get system info: %w", err)
	}

	return ptrResult[SystemInfo](resp)
}

// Ping checks server connectivity, returning the server's plain-text response.
func (s *SystemService) Ping(ctx context.Context) (string, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(new(string)).
		Get("/System/Ping")
	if err != nil {
		return "", fmt.Errorf("jellyfin: ping system: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return "", fmt.Errorf("jellyfin: ping system: %w", err)
	}

	return derefResult[string](resp)
}
