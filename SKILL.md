# HTTP CDP Bridge Skill Integration

This document describes how to integrate the HTTP CDP Bridge into Klaus's sandbox environment as a reusable skill.

## Overview

The HTTP CDP Bridge is a lightweight HTTP-to-Chrome DevTools Protocol (CDP) gateway that allows Klaus to control a local Chrome/Chromium instance via simple HTTP requests instead of managing raw WebSocket connections.

## Installation in Klaus Sandbox

### Prerequisites

- Go 1.21+ installed
- Chrome/Chromium headless binary available in PATH
- Port 18792 available (configurable via `CDP_HTTP_PORT`)

### Setup Steps

1. **Clone the repository:**
   ```bash
   git clone https://github.com/klaus-der-roboter/http-cdp-bridge.git
   cd http-cdp-bridge
   ```

2. **Build the binary:**
   ```bash
   go build -o cdp-bridge ./cmd/bridge
   ```

3. **Start Chrome headless (in background):**
   ```bash
   chromium --headless --disable-gpu --remote-debugging-port=9222 &
   ```

4. **Start the bridge:**
   ```bash
   ./cdp-bridge --chrome-port 9222 --http-port 18792
   ```

The bridge is now listening on `http://localhost:18792`.

## API Endpoints

### Health Check
```bash
GET /health
```
Returns `{"status": "ok", "chrome_connected": true}`

### Navigate
```bash
POST /navigate
Content-Type: application/json

{"url": "https://example.com"}
```

### Click Element
```bash
POST /click
Content-Type: application/json

{"selector": "button.submit"}
```

### Screenshot
```bash
GET /screenshot
```
Returns PNG image binary.

### Execute JavaScript
```bash
POST /eval
Content-Type: application/json

{"script": "document.title"}
```

### Wait for Selector
```bash
POST /wait
Content-Type: application/json

{"selector": ".content", "timeout_ms": 5000}
```

## Usage in Klaus Commands

Once integrated as a skill, Klaus can use the bridge like:

```go
// Pseudo-code for Klaus command handler
func browseWithCDP(url string) error {
    resp, err := http.Post("http://localhost:18792/navigate", 
        "application/json", 
        bytes.NewBufferString(`{"url":"` + url + `"}`))
    // ... handle response
}
```

## Environment Variables

- `CDP_HTTP_PORT` – HTTP bridge port (default: 18792)
- `CDP_CHROME_PORT` – Chrome debugging port (default: 9222)
- `CDP_CHROME_BINARY` – Path to Chrome/Chromium binary (auto-detected if not set)

## Troubleshooting

**Bridge won't start:**
- Check if Chrome is running on the debugging port
- Verify ports 9222 and 18792 are not blocked

**Commands timeout:**
- Increase timeout values in requests
- Verify network connectivity between bridge and Chrome

**Screenshots fail:**
- Ensure Chrome is not running in headless mode incompletely
- Try `--enable-features=NetworkService` when starting Chrome

## Future Enhancements

- [ ] Connection pooling for multiple Chrome instances
- [ ] Request queuing and rate limiting
- [ ] Cookie/session management
- [ ] Proxy support
- [ ] Metrics/logging dashboard
