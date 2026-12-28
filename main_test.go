package main

import (
	"bytes"
	"errors"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fetch runs updateBusArrivals for one service against a fake DataMall
// response and returns the displayed times and the log output.
func fetch(t *testing.T, body string, fetchErr error) ([]string, string) {
	t.Helper()

	transport, key := http.DefaultTransport, DatamallAccountKey
	var logs bytes.Buffer
	log.SetOutput(&logs)
	DatamallAccountKey = "secret-key"
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		if fetchErr != nil {
			return nil, fetchErr
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: ioutil.NopCloser(strings.NewReader(body))}, nil
	})
	defer func() {
		http.DefaultTransport, DatamallAccountKey = transport, key
		log.SetOutput(os.Stderr)
	}()

	data := Data{Services: []Service{{Label: "tampines", BusStopCode: "58581", ServiceNo: "969"}}}
	updateBusArrivals(&data)

	times := []string{}
	for _, timing := range data.Services[0].Timings {
		times = append(times, timing.Format("15:04"))
	}
	if strings.Contains(logs.String(), "secret-key") {
		t.Errorf("log contains the account key: %s", logs.String())
	}
	return times, logs.String()
}

func response(first, second, third string) string {
	return `{"BusStopCode":"58581","Services":[{"ServiceNo":"969","Operator":"SMRT",` +
		`"NextBus":{"EstimatedArrival":"` + first + `"},` +
		`"NextBus2":{"EstimatedArrival":"` + second + `"},` +
		`"NextBus3":{"EstimatedArrival":"` + third + `"}}]}`
}

func TestUpdateBusArrivals(t *testing.T) {
	const a, b, c = "2024-08-14T16:55:22+08:00", "2024-08-14T17:15:22+08:00", "2024-08-14T17:30:22+08:00"

	tests := []struct {
		name, body string
		err        error
		want       string
		wantLog    string
	}{
		{name: "three buses", body: response(a, b, c), want: "16:55 17:15 17:30"},
		{name: "empty third bus", body: response(a, b, ""), want: "16:55 17:15"},
		{name: "last bus only", body: response(a, "", ""), want: "16:55"},
		{name: "no buses", body: response("", "", ""), want: ""},
		{name: "invalid time", body: response(a, "soon", c), want: "16:55 17:30", wantLog: "soon"},
		{name: "not in operation", body: `{"BusStopCode":"58581","Services":[]}`, want: "", wantLog: "Unable to find service 969"},
		{name: "request fails", err: errors.New("no network"), want: "", wantLog: "no network"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			times, logs := fetch(t, test.body, test.err)
			if got := strings.Join(times, " "); got != test.want {
				t.Errorf("times = %q, want %q", got, test.want)
			}
			if test.wantLog == "" && logs != "" {
				t.Errorf("unexpected log: %s", logs)
			}
			if !strings.Contains(logs, test.wantLog) {
				t.Errorf("log = %q, want it to contain %q", logs, test.wantLog)
			}
		})
	}
}
