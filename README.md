# seats-aero-go

Golang client for the [Seats.aero Partner API](https://developers.seats.aero/reference/getting-started-p).

## Features

- Typed API client with auth header handling
- Endpoints:
  - `GET /partnerapi/routes`
  - `GET /partnerapi/search` (cached search)
  - `GET /partnerapi/availability` (bulk availability)
- Simple daily request limiter helper (1000/day safe cap)
- Example CLI to find award availability from North America to Delhi (`DEL`)

## Install

```bash
go get github.com/sgn1/seats-aero-go
```

## Quick start

```go
ctx := context.Background()
client := seatsaero.NewClient(seatsaero.Config{
    APIKey: os.Getenv("SEATS_AERO_API_KEY"),
})

routes, err := client.GetRoutes(ctx, seatsaero.RoutesParams{Source: "aeroplan"})
if err != nil {
    log.Fatal(err)
}
fmt.Println(len(routes.Data))
```

## CLI Example: North America -> Delhi

```bash
export SEATS_AERO_API_KEY="<your_key>"
go run ./cmd/na-delhi \
  -source aeroplan \
  -start 2026-03-01 \
  -end 2026-04-15 \
  -cabins business,first
```

Defaults include major North America origins and destination airport `DEL`.

## Security

- **Never hardcode API keys in source control.**
- Pass key via env var `SEATS_AERO_API_KEY`.

## API budget

Seats.aero allows 1000 calls/day. This repo includes an optional local budget tracker for apps/CLIs.
