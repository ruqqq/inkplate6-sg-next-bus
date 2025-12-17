#!/bin/sh
set -e

VERSION=$(jq --raw-output '.version' config.json)

# Build Go binary for ARM
GOOS=linux GOARCH=arm GOARM=7 go build -o inkplate6-sg-next-bus

# Build Docker image for armv7
docker buildx build \
  --platform linux/arm/v7 \
  --build-arg BUILD_FROM=homeassistant/armv7-base:latest \
  -t ruqqq/inkplate6-sg-next-bus-armv7:${VERSION} \
  -t ruqqq/inkplate6-sg-next-bus-armv7:latest \
  --load .
