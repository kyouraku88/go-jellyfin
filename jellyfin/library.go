package jellyfin

import (
	"context"
	"fmt"
	"io"
	"iter"
	"net/http"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// LibraryService provides methods for the /Items and /Library endpoints.
type LibraryService service

// ItemCounts is a summary of item counts by type across the library.
type ItemCounts struct {
	MovieCount      int `json:"MovieCount"`
	SeriesCount     int `json:"SeriesCount"`
	EpisodeCount    int `json:"EpisodeCount"`
	ArtistCount     int `json:"ArtistCount"`
	ProgramCount    int `json:"ProgramCount"`
	TrailerCount    int `json:"TrailerCount"`
	SongCount       int `json:"SongCount"`
	AlbumCount      int `json:"AlbumCount"`
	MusicVideoCount int `json:"MusicVideoCount"`
	BoxSetCount     int `json:"BoxSetCount"`
	BookCount       int `json:"BookCount"`
	ItemCount       int `json:"ItemCount"`
}

// ---------------------------------------------------------------------------
// GetItems
// ---------------------------------------------------------------------------

// GetItemsOption is a functional option for LibraryService.GetItems.
type GetItemsOption func(*resty.Request)

// WithIncludeItemTypes filters results to the given item types (e.g. "Movie", "Series").
func WithIncludeItemTypes(types ...string) GetItemsOption {
	return func(r *resty.Request) {
		for _, t := range types {
			r.QueryParam.Add("includeItemTypes", t)
		}
	}
}

// WithRecursive includes items from all descendant folders when v is true.
func WithRecursive(v bool) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("recursive", strconv.FormatBool(v))
	}
}

// WithParentID filters results to children of the given parent item ID.
func WithParentID(id string) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("parentId", id)
	}
}

// WithSearchTerm filters results to items matching the given search term.
func WithSearchTerm(term string) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("searchTerm", term)
	}
}

// WithStartIndex sets the zero-based offset to start returning results from.
func WithStartIndex(i int) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("startIndex", strconv.Itoa(i))
	}
}

// WithLimit sets the maximum number of results to return.
func WithLimit(n int) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("limit", strconv.Itoa(n))
	}
}

// WithSortBy sets the field(s) results are sorted by.
func WithSortBy(fields ...string) GetItemsOption {
	return func(r *resty.Request) {
		for _, f := range fields {
			r.QueryParam.Add("sortBy", f)
		}
	}
}

// WithSortOrder sets the sort direction ("Ascending" or "Descending").
func WithSortOrder(order string) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortOrder", order)
	}
}

// WithFields requests additional fields to include in each item.
func WithFields(fields ...string) GetItemsOption {
	return func(r *resty.Request) {
		for _, f := range fields {
			r.QueryParam.Add("fields", f)
		}
	}
}

// WithUserID scopes results to a specific user's view (e.g. for user-data-aware filtering).
func WithUserID(id string) GetItemsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("userId", id)
	}
}

// GetItems returns a single page of library items matching the given options.
func (s *LibraryService) GetItems(ctx context.Context, opts ...GetItemsOption) (*QueryResult[BaseItem], error) {
	req := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{})
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/Items")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get items: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get items: %w", err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// GetItemsWithPagination iterates over all pages automatically.
// Use range to consume pages:
//
//	for page, err := range client.Library.GetItemsWithPagination(ctx, jellyfin.WithLimit(100)) {
//	    if err != nil { ... }
//	    for _, item := range page.Items { ... }
//	}
func (s *LibraryService) GetItemsWithPagination(ctx context.Context, opts ...GetItemsOption) iter.Seq2[QueryResult[BaseItem], error] {
	return paginate(ctx, s.GetItems, opts...)
}

// ---------------------------------------------------------------------------
// GetItem / DeleteItem
// ---------------------------------------------------------------------------

// GetItem returns a single library item by ID. Passing WithUserID populates
// the response's UserData for that user.
func (s *LibraryService) GetItem(ctx context.Context, id string, opts ...GetItemsOption) (*BaseItem, error) {
	req := s.client.R().
		SetContext(ctx).
		SetResult(&BaseItem{}).
		SetPathParam("id", id)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/Items/{id}")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get item %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get item %s: %w", id, err)
	}

	return ptrResult[BaseItem](resp)
}

// DeleteItem removes a library item by ID.
func (s *LibraryService) DeleteItem(ctx context.Context, id string) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", id).
		Delete("/Items/{id}")
	if err != nil {
		return fmt.Errorf("jellyfin: delete item %s: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("jellyfin: delete item %s: %w", id, err)
	}

	return nil
}

// ---------------------------------------------------------------------------
// Download
// ---------------------------------------------------------------------------

// Download streams an item's media file. The caller must close the returned
// io.ReadCloser. Unlike other methods, the response body is not buffered
// into memory — this is the one binary/streaming endpoint the client
// supports, for callers that need to proxy large media files.
func (s *LibraryService) Download(ctx context.Context, itemID string) (io.ReadCloser, http.Header, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetDoNotParseResponse(true).
		SetPathParam("id", itemID).
		Get("/Items/{id}/Download")
	if err != nil {
		return nil, nil, fmt.Errorf("jellyfin: download item %s: %w", itemID, err)
	}

	if !resp.IsSuccess() {
		body, _ := io.ReadAll(resp.RawBody())
		_ = resp.RawBody().Close()
		resp.SetBody(body)

		return nil, nil, fmt.Errorf("jellyfin: download item %s: %w", itemID, checkResponse(resp))
	}

	return resp.RawBody(), resp.Header(), nil
}

// ---------------------------------------------------------------------------
// Counts / Resume / Latest / Root / MediaFolders
// ---------------------------------------------------------------------------

// GetItemCounts returns a summary of item counts by type.
func (s *LibraryService) GetItemCounts(ctx context.Context) (*ItemCounts, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&ItemCounts{}).
		Get("/Items/Counts")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get item counts: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get item counts: %w", err)
	}

	return ptrResult[ItemCounts](resp)
}

// GetResumeItems returns items with in-progress playback ("continue watching").
func (s *LibraryService) GetResumeItems(ctx context.Context) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		Get("/UserItems/Resume")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get resume items: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get resume items: %w", err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}

// GetLatestMedia returns the most recently added media items.
func (s *LibraryService) GetLatestMedia(ctx context.Context) ([]BaseItem, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&[]BaseItem{}).
		Get("/Items/Latest")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get latest media: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get latest media: %w", err)
	}

	return derefResult[[]BaseItem](resp)
}

// GetRootFolder returns the root virtual folder.
func (s *LibraryService) GetRootFolder(ctx context.Context) (*BaseItem, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&BaseItem{}).
		Get("/Items/Root")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get root folder: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get root folder: %w", err)
	}

	return ptrResult[BaseItem](resp)
}

// GetMediaFolders returns the top-level media folders (libraries) configured on the server.
func (s *LibraryService) GetMediaFolders(ctx context.Context) (*QueryResult[BaseItem], error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&QueryResult[BaseItem]{}).
		Get("/Library/MediaFolders")
	if err != nil {
		return nil, fmt.Errorf("jellyfin: get media folders: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("jellyfin: get media folders: %w", err)
	}

	return ptrResult[QueryResult[BaseItem]](resp)
}
