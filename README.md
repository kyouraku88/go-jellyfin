# go-jellyfin

A Go client library for the [Jellyfin](https://jellyfin.org/) REST API.

## Installation

```sh
go get github.com/kyouraku88/go-jellyfin
```

## Usage

```go
client, err := jellyfin.New(
    jellyfin.WithBaseURL("http://localhost:8096"),
    jellyfin.WithAPIKey("your-api-key"),
)
if err != nil {
    log.Fatal(err)
}

// Fetch server info
info, err := client.System.GetInfo(ctx)

// Authenticate a user by name/password (when using user auth instead of an API key)
result, err := client.Authentication.AuthenticateByName(ctx, jellyfin.AuthenticateUserByNameRequest{
    Username: "admin",
    Pw:       "hunter2",
})

// List items in the library
items, err := client.Library.GetItems(ctx,
    jellyfin.WithIncludeItemTypes("Movie"),
    jellyfin.WithRecursive(true),
)

// Fetch a single item
item, err := client.Library.GetItem(ctx, itemID)

// Mark an item as played for a user
err = client.UserData.MarkPlayed(ctx, itemID)
```

### Pagination

`Library.GetItems` and other list endpoints use Jellyfin's offset-based pagination (`startIndex` / `limit`), returning a `QueryResult[T]` envelope. Two methods are exposed:

```go
// Single page — explicit control
result, err := client.Library.GetItems(ctx, jellyfin.WithLimit(50), jellyfin.WithStartIndex(100))

// All pages — automatic iteration via range-over-func (Go 1.23+)
for page, err := range client.Library.GetItemsWithPagination(ctx, jellyfin.WithLimit(100)) {
    if err != nil {
        break
    }
    for _, item := range page.Items { ... }
}
```

### Custom HTTP client

```go
client, err := jellyfin.New(
    jellyfin.WithBaseURL("http://localhost:8096"),
    jellyfin.WithAPIKey("your-api-key"),
    jellyfin.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

### Error handling

HTTP errors are returned as `*jellyfin.APIError`, which carries the status code:

```go
var apiErr *jellyfin.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
    // handle 404
}
```

## Dependencies

- [`github.com/go-resty/resty/v2`](https://github.com/go-resty/resty) — HTTP client
