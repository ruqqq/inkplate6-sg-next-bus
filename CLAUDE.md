# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build Commands

```bash
# Build for local development (macOS)
go build -o inkplate6-sg-next-bus

# Run the tests
go test .

# Build the add-on image for this machine
docker build -t inkplate6-sg-next-bus .

# Cross-build the add-on image for a 64-bit Raspberry Pi
docker buildx build --platform linux/arm64 -t inkplate6-sg-next-bus:arm64 --load .
```

## Running Locally

```bash
# Requires LTA DataMall API key
export DATAMALL_ACCOUNT_KEY="your_api_key"
go run main.go
# Server starts on http://localhost:8090
```

## Architecture

This is a Go HTTP server that generates PNG images showing Singapore bus arrival times for display on an Inkplate 6 e-ink device. It runs as a Home Assistant add-on.

**Data Flow:**
1. HTTP request to `/` triggers bus arrival data fetch from LTA DataMall API
2. Bus timings are fetched for 6 hardcoded bus services (defined in `main()`)
3. A 600x800 PNG image is rendered using the `gg` graphics library showing bus numbers and arrival times
4. Image is returned as HTTP response for the Inkplate device to display

**Key Components:**
- `getDatamallBusArrival()` - Calls LTA DataMall v3 BusArrival API
- `render()` - Generates PNG image with bus timing grid layout
- `drawBusTimings()` - Draws individual bus service with label, number, and 3 arrival times

**External Dependencies:**
- LTA DataMall API (requires `DATAMALL_ACCOUNT_KEY` env var)
- `gopkg.in/fogleman/gg.v1` for 2D graphics rendering
- `arial.ttf` font file must be present in working directory

**Deployment:**
- Packaged as Home Assistant add-on (see `config.json`)
- Targets aarch64 and amd64, the only architectures Home Assistant supports
- `.github/workflows/publish.yml` publishes `ghcr.io/ruqqq/inkplate6-sg-next-bus` for the `version` in `config.json` on every push to `master`; a published version is never overwritten, so every release needs a new `version`
- Installed from the custom repository `ruqqq/homeassistant-repository`, which holds a copy of `config.json`; Home Assistant offers an update only once that copy is updated (see "Release" in `README.md`)
- Runs on port 8090
