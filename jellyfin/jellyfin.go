// Package jellyfin provides a Go client for the Jellyfin REST API.
package jellyfin

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

// Jellyfin is the top-level client. Use New to construct one.
type Jellyfin struct {
	common service

	System         *SystemService
	Authentication *AuthenticationService
	User           *UserService
	Library        *LibraryService
	Movie          *MovieService
	Show           *ShowService
	Session        *SessionService
	Playlist       *PlaylistService
	UserData       *UserDataService
	Image          *ImageService
}

type service struct {
	client *resty.Client

	clientName string
	deviceName string
	deviceID   string
	version    string
}

// ClientOption configures the client during construction.
type ClientOption func(*clientConfig) error

type clientConfig struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	clientName string
	deviceName string
	deviceID   string
	version    string
}

// WithBaseURL sets the base URL of the Jellyfin server (e.g. "http://localhost:8096").
func WithBaseURL(url string) ClientOption {
	return func(c *clientConfig) error {
		c.baseURL = url
		return nil
	}
}

// WithAPIKey sets the API key used for authentication via the Authorization header.
func WithAPIKey(key string) ClientOption {
	return func(c *clientConfig) error {
		c.apiKey = key
		return nil
	}
}

// WithHTTPClient replaces the default HTTP client (e.g. to set timeouts or a custom transport).
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *clientConfig) error {
		c.httpClient = hc
		return nil
	}
}

// WithClientName overrides the "Client" identity field sent in the Authorization header. Defaults to "go-jellyfin".
func WithClientName(name string) ClientOption {
	return func(c *clientConfig) error {
		c.clientName = name
		return nil
	}
}

// WithDeviceName overrides the "Device" identity field sent in the Authorization header. Defaults to "go-jellyfin".
func WithDeviceName(name string) ClientOption {
	return func(c *clientConfig) error {
		c.deviceName = name
		return nil
	}
}

// WithDeviceID overrides the "DeviceId" identity field sent in the Authorization header. Defaults to "go-jellyfin".
func WithDeviceID(id string) ClientOption {
	return func(c *clientConfig) error {
		c.deviceID = id
		return nil
	}
}

// WithVersion overrides the "Version" identity field sent in the Authorization header. Defaults to "0.0.0".
func WithVersion(v string) ClientOption {
	return func(c *clientConfig) error {
		c.version = v
		return nil
	}
}

// New creates a new Jellyfin client. WithBaseURL and WithAPIKey are required.
func New(opts ...ClientOption) (*Jellyfin, error) {
	cfg := &clientConfig{
		clientName: "go-jellyfin",
		deviceName: "go-jellyfin",
		deviceID:   "go-jellyfin",
		version:    "0.0.0",
	}
	for _, o := range opts {
		if err := o(cfg); err != nil {
			return nil, err
		}
	}

	if cfg.baseURL == "" {
		return nil, errors.New("jellyfin: base URL is required")
	}

	if cfg.apiKey == "" {
		return nil, errors.New("jellyfin: API key is required")
	}

	authHeader := fmt.Sprintf(
		`MediaBrowser Client=%q, Device=%q, DeviceId=%q, Version=%q, Token=%q`,
		cfg.clientName, cfg.deviceName, cfg.deviceID, cfg.version, cfg.apiKey,
	)

	rc := resty.New().
		SetBaseURL(cfg.baseURL).
		SetHeader("Authorization", authHeader)
	if cfg.httpClient != nil {
		rc.SetTransport(cfg.httpClient.Transport)
	}

	j := &Jellyfin{}
	j.common.client = rc
	j.common.clientName = cfg.clientName
	j.common.deviceName = cfg.deviceName
	j.common.deviceID = cfg.deviceID
	j.common.version = cfg.version
	j.System = (*SystemService)(&j.common)
	j.Authentication = (*AuthenticationService)(&j.common)
	j.User = (*UserService)(&j.common)
	j.Library = (*LibraryService)(&j.common)
	j.Movie = (*MovieService)(&j.common)
	j.Show = (*ShowService)(&j.common)
	j.Session = (*SessionService)(&j.common)
	j.Playlist = (*PlaylistService)(&j.common)
	j.UserData = (*UserDataService)(&j.common)
	j.Image = (*ImageService)(&j.common)

	return j, nil
}

// ---------------------------------------------------------------------------
// Shared DTOs
// ---------------------------------------------------------------------------

// UserDto represents a Jellyfin user account. Referenced by AuthenticationService,
// UserService, and SessionService.
type UserDto struct {
	ID                        *string    `json:"Id,omitempty"`
	Name                      *string    `json:"Name,omitempty"`
	ServerID                  *string    `json:"ServerId,omitempty"`
	ServerName                *string    `json:"ServerName,omitempty"`
	PrimaryImageTag           *string    `json:"PrimaryImageTag,omitempty"`
	HasPassword               *bool      `json:"HasPassword,omitempty"`
	HasConfiguredPassword     *bool      `json:"HasConfiguredPassword,omitempty"`
	HasConfiguredEasyPassword *bool      `json:"HasConfiguredEasyPassword,omitempty"`
	EnableAutoLogin           *bool      `json:"EnableAutoLogin,omitempty"`
	LastLoginDate             *time.Time `json:"LastLoginDate,omitempty"`
	LastActivityDate          *time.Time `json:"LastActivityDate,omitempty"`
	PrimaryImageAspectRatio   *float64   `json:"PrimaryImageAspectRatio,omitempty"`
}

// SessionInfoDto describes a client session. Referenced by AuthenticationResult;
// expanded when SessionService is implemented.
type SessionInfoDto struct {
	ID         *string `json:"Id,omitempty"`
	UserID     *string `json:"UserId,omitempty"`
	UserName   *string `json:"UserName,omitempty"`
	Client     *string `json:"Client,omitempty"`
	DeviceName *string `json:"DeviceName,omitempty"`
	DeviceID   *string `json:"DeviceId,omitempty"`
}

// BaseItem is Jellyfin's central media resource — movies, episodes, seasons,
// folders, etc all share this shape. Fields are added incrementally as
// core-subset endpoints need them; see BaseItemDto in the OpenAPI schema for
// the full set.
type BaseItem struct {
	ID                string            `json:"Id"`
	Name              *string           `json:"Name,omitempty"`
	ServerID          *string           `json:"ServerId,omitempty"`
	Type              *string           `json:"Type,omitempty"`
	Overview          *string           `json:"Overview,omitempty"`
	DateCreated       *time.Time        `json:"DateCreated,omitempty"`
	ParentID          *string           `json:"ParentId,omitempty"`
	ProviderIDs       map[string]string `json:"ProviderIds,omitempty"`
	UserData          *UserItemDataDto  `json:"UserData,omitempty"`
	MediaSources      []MediaSourceInfo `json:"MediaSources,omitempty"`
	ProductionYear    *int              `json:"ProductionYear,omitempty"`
	IndexNumber       *int              `json:"IndexNumber,omitempty"`
	IndexNumberEnd    *int              `json:"IndexNumberEnd,omitempty"`
	ParentIndexNumber *int              `json:"ParentIndexNumber,omitempty"`
}

// MediaSourceInfo describes a single media version of an item. Fields are
// added incrementally as core-subset endpoints need them; see
// MediaSourceInfo in the OpenAPI schema for the full set.
type MediaSourceInfo struct {
	Size *int64 `json:"Size,omitempty"`
}

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

// QueryResult is the envelope returned by Jellyfin's offset-paginated
// endpoints.
type QueryResult[T any] struct {
	Items            []T `json:"Items"`
	TotalRecordCount int `json:"TotalRecordCount"`
	StartIndex       int `json:"StartIndex"`
}

// paginate drives automatic pagination by repeatedly calling getPage with an
// injected startIndex option and yielding each page to the caller via
// iter.Seq2. It advances the offset by the number of items in the previous
// page and stops once StartIndex+len(Items) reaches TotalRecordCount.
func paginate[T any, O ~func(*resty.Request)](
	ctx context.Context,
	getPage func(context.Context, ...O) (*QueryResult[T], error),
	opts ...O,
) iter.Seq2[QueryResult[T], error] {
	return func(yield func(QueryResult[T], error) bool) {
		start := 0
		for {
			s := start
			startOpt := O(func(r *resty.Request) {
				r.SetQueryParam("startIndex", strconv.Itoa(s))
			})

			result, err := getPage(ctx, append(slices.Clone(opts), startOpt)...)
			if err != nil {
				yield(QueryResult[T]{}, err)
				return
			}

			if !yield(*result, nil) {
				return
			}

			if len(result.Items) == 0 || result.StartIndex+len(result.Items) >= result.TotalRecordCount {
				return
			}

			start = result.StartIndex + len(result.Items)
		}
	}
}

// ---------------------------------------------------------------------------
// Response helpers
// ---------------------------------------------------------------------------

// derefResult extracts and dereferences a typed value from a resty response.
func derefResult[T any](resp *resty.Response) (T, error) {
	v, ok := resp.Result().(*T)
	if !ok {
		var zero T

		return zero, errors.New("jellyfin: unexpected response type")
	}

	return *v, nil
}

// ptrResult extracts a typed pointer from a resty response.
func ptrResult[T any](resp *resty.Response) (*T, error) {
	v, ok := resp.Result().(*T)
	if !ok {
		return nil, errors.New("jellyfin: unexpected response type")
	}

	return v, nil
}
