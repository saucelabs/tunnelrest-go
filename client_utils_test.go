package rest

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strconv"
	"testing"
)

const (
	fullUpdatesURL = "https://saucelabs.com/rest/v1/sah/tunnels/info/updates?" +
		"client_host=linux-arm64&client_version=4.7.1&configuration=" +
		"eyJleHBlcmltZW50YWwiOlsiaHR0cDIiLCJwcm94eSJdLCJqb2Jfd2FpdF90" +
		"aW1lb3V0IjozMDAsImtncF9oYW5kc2hha2VfdGltZW91dCI6MTUsIm1heF9t" +
		"aXNzZWRfYWNrcyI6MzAwLCJjbGllbnRfc3RhdHVzX2ludGVydmFsIjozMCwi" +
		"Y2xpZW50X3N0YXR1c190aW1lb3V0IjoxNSwicmVnaW9ucyI6W3sibmFtZSI6" +
		"InVzLXdlc3QiLCJ1cmwiOiJodHRwczovL2FwaS51cy13ZXN0LTEuc2F1Y2VsY" +
		"WJzLmNvbS9yZXN0L3YxIiwib2F1dGgyX3VybCI6Imh0dHBzOi8vYXBpLnVzLX" +
		"dlc3QtMS5zYXVjZWxhYnMuY29tL29hdXRoL29hdXRoMiJ9XSwic2Nwcm94eV9" +
		"3cml0ZV9saW1pdCI6MTAwLCJzY3Byb3h5X3JlYWRfbGltaXQiOjEwMCwic2Vyd" +
		"mVyX3N0YXR1c19pbnRlcnZhbCI6MTAsInNlcnZlcl9zdGF0dXNfdGltZW91dCI6NSwic3RhcnRfdGltZW91dCI6NDV9" +
		"&region=us-west&tunnel_name=my-tunnel&tunnel_pool=true"
)

func Test_urlGenerator(t *testing.T) {
	jsonConf, err := json.Marshal(scConfiguration)
	baseURL := "https://saucelabs.com/rest/v1"

	if err != nil {
		t.Error(err)
	}

	encodedJSONConf := base64.URLEncoding.EncodeToString(jsonConf)

	type args struct {
		baseURL     string
		paths       []string
		queryParams url.Values
	}
	tests := []struct {
		name       string
		args       args
		wantUpdate string
		wantErr    bool
	}{
		{
			name: "Should work - no query params",
			args: args{
				baseURL: baseURL,
				paths:   []string{tunnelUser, "tunnels/info/updates"},
			},
			wantUpdate: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates",
			wantErr:    false,
		},
		{
			name: "Should work - path with trailing",
			args: args{
				baseURL: baseURL,
				paths:   []string{tunnelUser, "/tunnels/info/updates"},
			},
			wantUpdate: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates",
			wantErr:    false,
		},
		{
			name: "Should work - already with already paths",
			args: args{
				baseURL: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates?asdK=asdV",
				paths:   []string{"blah"},
			},
			wantUpdate: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates/blah?asdK=asdV",
			wantErr:    false,
		},
		{
			name: "Should work - already with query params",
			args: args{
				baseURL: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates?asdK=asdV",
				queryParams: url.Values{
					"mehK": {"mehV"},
				},
			},
			wantUpdate: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates?asdK=asdV&mehK=mehV",
			wantErr:    false,
		},
		{
			name: "Should work - already with paths, and query params",
			args: args{
				baseURL: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates?asdK=asdV",
				paths:   []string{"blah"},
				queryParams: url.Values{
					"mehK": {"mehV"},
				},
			},
			wantUpdate: "https://saucelabs.com/rest/v1/sah/tunnels/info/updates/blah?asdK=asdV&mehK=mehV",
			wantErr:    false,
		},
		{
			name: "Should work - adding paths, and query params",
			args: args{
				baseURL: baseURL,
				paths:   []string{tunnelUser, "tunnels/info/updates"},
				queryParams: url.Values{
					"client_host":    {clientHost},
					"client_version": {clientVersion},
					"configuration":  {encodedJSONConf},
					"region":         {tunnelRegion},
					"tunnel_name":    {tunnelName},
					"tunnel_pool":    {strconv.FormatBool(true)},
				},
			},
			wantUpdate: fullUpdatesURL,
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := generateURL(tt.args.baseURL, tt.args.paths, tt.args.queryParams)
			if (err != nil) != tt.wantErr {
				t.Errorf("generateURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if u != tt.wantUpdate {
				t.Errorf("generateURL() = %v, want %v", u, tt.wantUpdate)
			}
		})
	}
}

func TestProtocolQuery(t *testing.T) {
	tests := []struct {
		name      string
		protocols []Protocol
		want      string
	}{
		{
			"no protocols",
			nil,
			"",
		},
		{
			"one protocol",
			[]Protocol{H2CProtocol},
			"&protocol=h2c",
		},
		{
			"two protocols",
			[]Protocol{H2CProtocol, KGPProtocol},
			"&protocol=h2c,kgp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := protocolQuery(tt.protocols); got != tt.want {
				t.Errorf("protocolQuery() = %v, want %v", got, tt.want)
			}
		})
	}
}
