# Home Assistant builds this image on the device (config.json has no "image" key).
FROM --platform=$BUILDPLATFORM golang:1.27-alpine3.24 AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /inkplate6-sg-next-bus .

FROM ghcr.io/home-assistant/base:3.24

ENV LANG=C.UTF-8

COPY --from=build /inkplate6-sg-next-bus /
COPY arial.ttf /
COPY --chmod=755 run.sh /

CMD [ "/run.sh" ]
