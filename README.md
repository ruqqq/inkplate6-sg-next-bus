# Inkplate 6 SG Next Bus

A Home Assistant add-on (Home Assistant now calls these "apps") that serves a
600x800 PNG of Singapore bus arrival times on port 8090, for an Inkplate 6
e-ink display.

It runs on 64-bit Home Assistant only: `aarch64` (for example a Raspberry Pi 4
with the 64-bit OS) and `amd64`.

## Install

1. In the Home Assistant add-on store (called the app store in newer versions),
   add `https://github.com/ruqqq/homeassistant-repository` as a repository.
2. Install **Inkplate 6 SG Next Bus**.
3. Set `datamall_account_key` to your
   [LTA DataMall](https://datamall.lta.gov.sg/) account key and start the add-on.

## Update

In the store, choose **Check for updates** from the three-dot menu, then select
**Update** on the add-on. Your settings are kept.

If Home Assistant shows a repair saying the add-on only supports architectures
that are no longer supported, do not press **Submit** on it. That uninstalls the
add-on and deletes its data. Update the add-on instead.

## Test it

Open `http://<home-assistant-address>:8090/`. It should return the bus timings
image.

## Development

```bash
export DATAMALL_ACCOUNT_KEY="your_api_key"
go run main.go
```

To build the image on your computer:

```bash
docker build -t inkplate6-sg-next-bus .
```

### Release

1. Bump `version` in `config.json` and push to `master`. GitHub Actions
   publishes `ghcr.io/ruqqq/inkplate6-sg-next-bus`. A published version is never
   overwritten.
2. Once the workflow passes, copy `config.json` to `inkplate6-sg-next-bus/` in
   [homeassistant-repository](https://github.com/ruqqq/homeassistant-repository)
   and push.
