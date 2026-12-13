package openstack

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/image/v2/images"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/networks"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/subnets"
)

func TestCleanPlatformName(t *testing.T) {
	oss := &Source{}
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Should insert space between letters and numbers",
			input:    "almalinux9",
			expected: "Almalinux 9",
		},
		{
			name:     "Should capitalize without numbers",
			input:    "ubuntu",
			expected: "Ubuntu",
		},
		{
			name:     "Should format correctly with capitals in input",
			input:    "CentOS7",
			expected: "Centos 7",
		},
		{
			name:     "Should handle empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := oss.cleanPlatformName(tc.input)
			if result != tc.expected {
				t.Errorf("cleanPlatformName(%q) = %q; expected %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestFindImageNameByID(t *testing.T) {
	oss := &Source{
		Images: []images.Image{
			{ID: "image1-id", Name: "Ubuntu 22.04"},
			{ID: "image2-id", Name: "Debian 11"},
		},
	}

	tests := []struct {
		name     string
		imageID  string
		expected string
	}{
		{
			name:     "Valid existing image ID",
			imageID:  "image1-id",
			expected: "Ubuntu 22.04",
		},
		{
			name:     "Another valid existing image",
			imageID:  "image2-id",
			expected: "Debian 11",
		},
		{
			name:     "Image ID not found",
			imageID:  "nonexistent-id",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := oss.findImageNameByID(tc.imageID)
			if result != tc.expected {
				t.Errorf("findImageNameByID(%q) = %q; expected %q", tc.imageID, result, tc.expected)
			}
		})
	}
}

func TestResolveIPAddressWithMask(t *testing.T) {
	t.Parallel()

	oss := &Source{
		Networks: []networks.Network{
			{ID: "net-a", Name: "corp-a", Subnets: []string{"sub-a-v4", "sub-a-v6"}},
			{ID: "net-b", Name: "corp-b", Subnets: []string{"sub-b-v4", "sub-b-v4-narrow"}},
		},
		Subnets: []subnets.Subnet{
			{ID: "sub-a-v4", NetworkID: "net-a", CIDR: "10.0.0.0/24"},
			{ID: "sub-a-v6", NetworkID: "net-a", CIDR: "2001:db8:1::/48"},
			{ID: "sub-b-v4", NetworkID: "net-b", CIDR: "10.0.0.0/16"},
			{ID: "sub-b-v4-narrow", NetworkID: "net-b", CIDR: "10.0.1.0/26"},
			{ID: "sub-float", NetworkID: "net-ext", CIDR: "198.51.100.0/25"},
		},
	}

	tests := []struct {
		name    string
		netName string
		ip      string
		version int
		want    string
	}{
		{
			name:    "matches IPv4 subnet on named network",
			netName: "corp-a",
			ip:      "10.0.0.15",
			version: 4,
			want:    "10.0.0.15/24",
		},
		{
			name:    "matches IPv6 subnet on named network",
			netName: "corp-a",
			ip:      "2001:db8:1::42",
			version: 6,
			want:    "2001:db8:1::42/48",
		},
		{
			name:    "prefers named network over overlapping subnet on another network",
			netName: "corp-b",
			ip:      "10.0.0.15",
			version: 4,
			want:    "10.0.0.15/16",
		},
		{
			name:    "prefers most specific subnet on same network",
			netName: "corp-b",
			ip:      "10.0.1.10",
			version: 4,
			want:    "10.0.1.10/26",
		},
		{
			name:    "falls back to any matching subnet for floating IP",
			netName: "corp-a",
			ip:      "198.51.100.12",
			version: 4,
			want:    "198.51.100.12/25",
		},
		{
			name:    "falls back to /32 when no IPv4 subnet matches",
			netName: "corp-a",
			ip:      "192.0.2.9",
			version: 4,
			want:    "192.0.2.9/32",
		},
		{
			name:    "falls back to /128 when no IPv6 subnet matches",
			netName: "corp-a",
			ip:      "2001:db8:ffff::9",
			version: 6,
			want:    "2001:db8:ffff::9/128",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := oss.resolveIPAddressWithMask(tt.netName, tt.ip, tt.version)
			if got != tt.want {
				t.Errorf("resolveIPAddressWithMask(%q, %q, %d) = %q, want %q",
					tt.netName, tt.ip, tt.version, got, tt.want)
			}
		})
	}
}

func TestInitSubnets(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2.0/subnets" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"subnets":[{"id":"sub-1","network_id":"net-1","cidr":"10.20.0.0/22","ip_version":4}]}`)
	}))
	defer srv.Close()

	oss := &Source{
		NetworkClient: &gophercloud.ServiceClient{
			ProviderClient: &gophercloud.ProviderClient{HTTPClient: *srv.Client()},
			Endpoint:       srv.URL + "/v2.0/",
		},
	}

	if err := oss.initSubnets(context.Background()); err != nil {
		t.Fatalf("initSubnets() error = %v", err)
	}
	if len(oss.Subnets) != 1 || oss.Subnets[0].CIDR != "10.20.0.0/22" {
		t.Fatalf("Subnets = %+v, want single subnet 10.20.0.0/22", oss.Subnets)
	}
}
