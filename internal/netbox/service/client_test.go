package service

import (
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
)

func TestNewNetBoxAPI(t *testing.T) {
	type args struct {
		logger       *logger.Logger
		baseURL      string
		apiToken     string
		validateCert bool
		timeout      int
		caCert       string
	}
	tests := []struct {
		name string
		args args
		want *NetboxClient
	}{
		{
			name: "test new API creation without ssl verify",
			args: args{
				logger:       &logger.Logger{Logger: log.Default()},
				baseURL:      "netbox.example.com",
				apiToken:     "apitoken",
				validateCert: false,
				timeout:      constants.DefaultAPITimeout,
				caCert:       "",
			},
			want: &NetboxClient{
				Logger:   &logger.Logger{Logger: log.Default()},
				BaseURL:  "netbox.example.com",
				APIToken: "apitoken",
				HTTPClient: &http.Client{
					Transport: &http.Transport{
						TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
					},
				},
				Timeout: constants.DefaultAPITimeout,
			},
		},
		{
			name: "test new API creation with ssl verify",
			args: args{
				logger:       &logger.Logger{Logger: log.Default()},
				baseURL:      "netbox.example.com",
				apiToken:     "apitoken",
				validateCert: true,
				timeout:      constants.DefaultAPITimeout,
				caCert:       "",
			},
			want: &NetboxClient{
				Logger:   &logger.Logger{Logger: log.Default()},
				BaseURL:  "netbox.example.com",
				APIToken: "apitoken",
				HTTPClient: &http.Client{Transport: &http.Transport{
					TLSClientConfig: &tls.Config{},
				}},
				Timeout: constants.DefaultAPITimeout,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewNetboxClient(
				tt.args.logger,
				tt.args.baseURL,
				tt.args.apiToken,
				tt.args.validateCert,
				tt.args.timeout,
				tt.args.caCert,
				false,
			)
			if err != nil {
				t.Errorf("NewNetboxClient() error = %v", err)
				return
			}
			if got.BaseURL != tt.want.BaseURL || got.APIToken != tt.want.APIToken ||
				got.Timeout != tt.want.Timeout {
				t.Errorf("NewNetboxClient() got = %v, want %v", got, tt.want)
			}
			if got.HTTPClient == nil {
				t.Errorf("HTTPClient was not initialized")
			}
		})
	}
}

func TestNewNetboxClient_InvalidCACert(t *testing.T) {
	_, err := NewNetboxClient(
		&logger.Logger{Logger: log.Default()},
		"netbox.example.com",
		"apitoken",
		true,
		constants.DefaultAPITimeout,
		"/nonexistent/ca-cert.pem",
		false,
	)
	if err == nil {
		t.Error("expected error for invalid CA cert path, got nil")
	}
}

func TestNetboxAPI_doRequest(t *testing.T) {
	type args struct {
		method string
		path   string
		body   io.Reader
	}
	tests := []struct {
		name         string
		netboxClient *NetboxClient
		args         args
		want         *APIResponse
		wantErr      bool
	}{
		{
			name:         "Test GET /api/status/",
			netboxClient: MockNetboxClient,
			args: args{
				method: http.MethodGet,
				path:   "/api/status/",
				body:   nil,
			},
			want:    &APIResponse{StatusCode: http.StatusOK, Body: []byte(MockVersionResponseJSON)},
			wantErr: false,
		},
		{
			name:         "Test Invalid Request",
			netboxClient: MockNetboxClient,
			args: args{
				method: "\n",
				path:   "/api/status",
				body:   nil,
			},
			want:    nil,
			wantErr: true,
		},
		{
			name:         "Client failure",
			netboxClient: FailingMockNetboxClient,
			args: args{
				method: http.MethodGet,
				path:   "/api/status",
				body:   nil,
			},
			want:    nil,
			wantErr: true,
		},
		{
			name:         "Test ReadALL Error",
			netboxClient: MockNetboxClientWithReadError,
			args: args{
				method: http.MethodGet,
				path:   "/api/read-error",
				body:   nil,
			},
			want:    nil,
			wantErr: true,
		},
	}
	mockServer := CreateMockServer()
	defer mockServer.Close()
	MockNetboxClient.BaseURL = mockServer.URL
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.netboxClient.doRequest(tt.args.method, tt.args.path, tt.args.body)
			if (err != nil) != tt.wantErr {
				t.Errorf("NetboxAPI.doRequest() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NetboxAPI.doRequest() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNetboxClient_AuthorizationHeader(t *testing.T) {
	v2Sample := v2AuthPrefix + "key.val"
	midSample := "custom-" + v2AuthPrefix + "val"
	tests := []struct {
		name       string
		apiToken   string
		wantHeader string
	}{
		{
			name:       "v1 token uses Token scheme",
			apiToken:   "legacy-v1-token-value",
			wantHeader: "Token legacy-v1-token-value",
		},
		{
			name:       "v2 token with nbt_ prefix uses Bearer scheme",
			apiToken:   v2Sample,
			wantHeader: "Bearer " + v2Sample,
		},
		{
			name:       "token containing nbt_ not at prefix uses Token scheme",
			apiToken:   midSample,
			wantHeader: "Token " + midSample,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var receivedAuth string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				receivedAuth = r.Header.Get("Authorization")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, MockVersionResponseJSON)
			}))
			defer srv.Close()

			client, err := NewNetboxClient(
				&logger.Logger{Logger: log.Default()},
				srv.URL,
				tt.apiToken,
				false,
				constants.DefaultAPITimeout,
				"",
				false,
			)
			if err != nil {
				t.Fatalf("NewNetboxClient() error = %v", err)
			}

			if got := client.authorizationHeader(); got != tt.wantHeader {
				t.Errorf("authorizationHeader() = %q, want %q", got, tt.wantHeader)
			}

			resp, err := client.doRequest(http.MethodGet, "/api/status/", nil)
			if err != nil {
				t.Fatalf("doRequest() error = %v", err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("doRequest() status = %d, want %d", resp.StatusCode, http.StatusOK)
			}
			if receivedAuth != tt.wantHeader {
				t.Errorf("Authorization header = %q, want %q", receivedAuth, tt.wantHeader)
			}
		})
	}
}
