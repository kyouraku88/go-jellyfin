package jellyfin

import (
	"context"
	"fmt"
)

// SessionService provides methods for the /Sessions endpoints.
type SessionService service

// PlaybackStartInfo reports that playback has started for an item.
type PlaybackStartInfo struct {
	ItemID        string  `json:"ItemId"`
	SessionID     *string `json:"SessionId,omitempty"`
	PositionTicks *int64  `json:"PositionTicks,omitempty"`
	IsPaused      *bool   `json:"IsPaused,omitempty"`
}

// PlaybackProgressInfo reports playback progress for an item.
type PlaybackProgressInfo struct {
	ItemID        string  `json:"ItemId"`
	SessionID     *string `json:"SessionId,omitempty"`
	PositionTicks *int64  `json:"PositionTicks,omitempty"`
	IsPaused      *bool   `json:"IsPaused,omitempty"`
}

// PlaybackStopInfo reports that playback has stopped for an item.
type PlaybackStopInfo struct {
	ItemID        string  `json:"ItemId"`
	SessionID     *string `json:"SessionId,omitempty"`
	PositionTicks *int64  `json:"PositionTicks,omitempty"`
}

// GetSessions returns the currently active sessions.
func (s *SessionService) GetSessions(ctx context.Context) ([]SessionInfoDto, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&[]SessionInfoDto{}).
		Get("/Sessions")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get sessions: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get sessions: %w", err)
	}

	return derefResult[[]SessionInfoDto](resp)
}

// ReportPlaybackStart notifies the server that playback of an item has started.
func (s *SessionService) ReportPlaybackStart(ctx context.Context, body PlaybackStartInfo) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/Sessions/Playing")
	if err != nil {
		return fmt.Errorf("jellyfin: report playback start: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: report playback start: %w", err)
	}

	return nil
}

// ReportPlaybackProgress notifies the server of playback progress for an item.
func (s *SessionService) ReportPlaybackProgress(ctx context.Context, body PlaybackProgressInfo) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/Sessions/Playing/Progress")
	if err != nil {
		return fmt.Errorf("jellyfin: report playback progress: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: report playback progress: %w", err)
	}

	return nil
}

// ReportPlaybackStopped notifies the server that playback of an item has stopped.
func (s *SessionService) ReportPlaybackStopped(ctx context.Context, body PlaybackStopInfo) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/Sessions/Playing/Stopped")
	if err != nil {
		return fmt.Errorf("jellyfin: report playback stopped: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: report playback stopped: %w", err)
	}

	return nil
}
