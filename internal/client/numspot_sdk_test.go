package client

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
)

func TestRegionFromHostOSInvalid(t *testing.T) {
	for _, host := range []string{
		"",
		"https://%",
		"https://localhost",
		"https://objectstorage..numspot.com",
		"https://objectstorage.numspot.com",
		"https://objectstorage.foo.bar.numspot.com",
		"https://api.eu-west-2.numspot.com",
		"http://objectstorage.eu-west-2.numspot.com",
		"https://objectstorage.eu-west-2.numspot.com/bucket",
		"https://objectstorage.eu-west-2.numspot.com.example.org",
	} {
		if _, err := regionFromHostOS(host); !errors.Is(err, errInvalidHostOS) {
			t.Errorf("regionFromHostOS(%q): expected invalid host error, got %v", host, err)
		}
	}
}

func TestSetupS3ClientSigningRegion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ak":"test","sk":"secret"}`))
	}))
	defer server.Close()

	client, err := api.NewClientWithResponses(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := &api.TokenResponse{JSON200: &api.Token200Response{AccessToken: "test"}}
	for _, tc := range []struct {
		host, region string
	}{
		{"https://objectstorage.eu-west-2.numspot.com", "eu-west-2"},
		{"https://objectstorage.eu-west-3.numspot.com/", "eu-west-3"},
		{"https://objectstorage.eu-west-3.numspot.com:443", "eu-west-3"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			sdk := NumspotSDK{Client: client, HostOs: tc.host}
			if err := sdk.setupS3Client(t.Context(), token); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.host, http.NoBody)
			if err := sdk.SignFunc(t.Context(), req); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(req.Header.Get("Authorization"), "/"+tc.region+"/s3/aws4_request") {
				t.Errorf("expected S3 credential scope for %s", tc.region)
			}
		})
	}
}
