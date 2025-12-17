# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build Commands

```bash
# Build for local development (macOS)
go build -o inkplate6-sg-next-bus

# Build for ARM (Raspberry Pi / Home Assistant)
GOOS=linux GOARCH=arm GOARM=7 go build -o inkplate6-sg-next-bus

# Build Docker image for Home Assistant add-on
./make.sh

# Push Docker image to registry
./push.sh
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
- Targets armv7 architecture (Raspberry Pi)
- Runs on port 8090
