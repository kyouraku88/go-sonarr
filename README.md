# go-sonarr

A Go client library for the [Sonarr](https://sonarr.tv/docs/api/#v3) v3 API.

## Installation

```sh
go get github.com/kyouraku88/go-sonarr
```

## Usage

```go
client, err := sonarr.New(
    sonarr.WithBaseURL("http://localhost:8989"),
    sonarr.WithAPIKey("your-api-key"),
)
if err != nil {
    log.Fatal(err)
}

// Fetch a single series
series, err := client.Series.Get(ctx, 42)

// List all series
allSeries, err := client.Series.List(ctx)

// Add a series
created, err := client.Series.Create(ctx, sonarr.Series{
    TvdbID:           81189,
    QualityProfileID: 1,
    Monitored:        true,
})

// Delete with options
err = client.Series.Delete(ctx, 42, sonarr.WithDeleteFiles(true))
```

### Pagination

Paginated endpoints (Queue, History, ImportListExclusion) expose two methods:

```go
// Single page — explicit control
page, err := client.Queue.List(ctx, sonarr.WithQueuePage(2), sonarr.WithQueuePageSize(50))

// All pages — automatic iteration via range-over-func (Go 1.23+)
for page, err := range client.Queue.ListWithPagination(ctx, sonarr.WithQueuePageSize(100)) {
    if err != nil {
        break
    }
    for _, record := range page.Records { ... }
}
```

### Custom HTTP client

```go
client, err := sonarr.New(
    sonarr.WithBaseURL("http://localhost:8989"),
    sonarr.WithAPIKey("your-api-key"),
    sonarr.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

### Error handling

HTTP errors are returned as `*sonarr.APIError`, which carries the status code:

```go
var apiErr *sonarr.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
    // handle 404
}
```

## Dependencies

- [`github.com/go-resty/resty/v2`](https://github.com/go-resty/resty) — HTTP client
