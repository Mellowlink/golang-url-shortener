# URL Shortener

A simple URL shortening service built in Go with concurrent-safe ID generation and in-memory storage. 

## Getting Started

### Run the Server
```bash
go run cmd/main.go
```

Server starts on `http://localhost:8080`

### Create a Short URL
```bash
curl -X POST http://localhost:8080/v1/url \
  -H "Content-Type: application/json" \
  -d '{"long_url": "https://www.example.com"}'
```

### Access a Short URL
```bash
curl http://localhost:8080/testID123
```

## Testing

Run all tests:
```bash
go test ./...
```