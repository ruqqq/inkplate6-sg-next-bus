# Inkplate 6 SG Next Bus

A Home Assistant add-on (Home Assistant now calls these "apps") that serves a
600x800 PNG of Singapore bus arrival times on port 8090, for an Inkplate 6
e-ink display.

It runs on 64-bit Home Assistant only: `aarch64` (for example a Raspberry Pi 4
with the 64-bit OS) and `amd64`.

## Install

Home Assistant compiles the add-on on your server, so the server needs internet
access and the first install can take several minutes.

1. Open the server's `/addons` folder with the Samba or SSH add-on. Samba shows
   it as a share called `addons`.
2. Copy these files into `/addons/inkplate6-sg-next-bus`: `config.json`,
   `Dockerfile`, `.dockerignore`, `go.mod`, `go.sum`, `main.go`, `run.sh`,
   `arial.ttf` and `README.md`.
3. In Home Assistant, open the add-on store (called the app store in newer
   versions) and choose **Check for updates** from the three-dot menu.
4. Open **Inkplate 6 SG Next Bus** under the local add-ons and select **Install**.
5. Set `datamall_account_key` to your
   [LTA DataMall](https://datamall.lta.gov.sg/) account key and start the add-on.

Adding this repository's URL to the store does not work, because it has no
`repository.json`.

## Update

Replace the files in the existing `/addons` folder, choose **Check for updates**,
then select **Update** on the add-on. Your settings are kept.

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
