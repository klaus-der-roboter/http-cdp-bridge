# HTTP-CDP Bridge

A lightweight HTTP-to-Chrome DevTools Protocol (CDP) bridge written in Go. Exposes CDP functionality via simple REST API endpoints instead of raw WebSocket communication.

## Features

- **HTTP Interface**: Use simple POST/GET requests instead of WebSocket
- **Navigation**: Load URLs via `/navigate`
- **Click**: Click elements via `/click`
- **Screenshots**: Capture page screenshots via `/screenshot`
- **Health Check**: `/health` endpoint

## Building

```bash
go mod download
go build -o http-cdp-bridge main.go
```

## Running

```bash
./http-cdp-bridge
```

Server starts on `http://localhost:18792`

## API Endpoints

### Navigate
```bash
curl -X POST http://localhost:18792/navigate \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
```

### Click
```bash
curl -X POST http://localhost:18792/click \
  -H "Content-Type: application/json" \
  -d '{"selector": "button.submit"}'
```

### Screenshot
```bash
curl -X POST http://localhost:18792/screenshot \
  -H "Content-Type: application/json" \
  -d '{"selector": ""}' > screenshot.png
```

### Health
```bash
curl http://localhost:18792/health
```

## Architecture

- Uses `chromedp` for Chrome DevTools Protocol communication
- Gin web framework for HTTP routing
- JSON request/response format
- Runs against headless Chrome instance

## License

MIT
