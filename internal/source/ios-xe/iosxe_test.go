package iosxe

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/scrapli/scrapligo/driver/netconf"
	"github.com/scrapli/scrapligo/transport"
)

func TestBuildDriverOptionsStrictHostKey(t *testing.T) {
	dir := t.TempDir()
	khFile := filepath.Join(dir, "known_hosts")
	cfgFile := filepath.Join(dir, "ssh_config")
	const testFilePerm = 0o600
	for _, p := range []string{khFile, cfgFile} {
		if err := os.WriteFile(p, []byte(""), testFilePerm); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	t.Run("strict key checking enabled by default", func(t *testing.T) {
		src := &IOSXESource{
			Config: common.Config{
				SourceConfig: &parser.SourceConfig{
					Hostname:       "router.example.com",
					Port:           830,
					Username:       "admin",
					Password:       "secret",
					ValidateCert:   true,
					KnownHostsFile: khFile,
					SSHConfigFile:  cfgFile,
				},
			},
		}
		d, err := netconf.NewDriver(src.SourceConfig.Hostname, src.buildDriverOptions()...)
		if err != nil {
			t.Fatalf("NewDriver() error = %v", err)
		}
		sys, ok := d.Transport.Impl.(*transport.System)
		if !ok {
			t.Fatalf("expected *transport.System, got %T", d.Transport.Impl)
		}
		sshArgs := sys.GetSSHArgs()
		if !sshArgs.StrictKey {
			t.Errorf("StrictKey = false, want true")
		}
		if sshArgs.KnownHostsFile != khFile {
			t.Errorf("KnownHostsFile = %q, want %q", sshArgs.KnownHostsFile, khFile)
		}
		if sshArgs.ConfigFile != cfgFile {
			t.Errorf("ConfigFile = %q, want %q", sshArgs.ConfigFile, cfgFile)
		}
	})

	t.Run("strict key checking disabled only when validateCert is false", func(t *testing.T) {
		src := &IOSXESource{
			Config: common.Config{
				SourceConfig: &parser.SourceConfig{
					Hostname:     "router.example.com",
					Port:         830,
					Username:     "admin",
					Password:     "secret",
					ValidateCert: false,
				},
			},
		}
		d, err := netconf.NewDriver(src.SourceConfig.Hostname, src.buildDriverOptions()...)
		if err != nil {
			t.Fatalf("NewDriver() error = %v", err)
		}
		sys, ok := d.Transport.Impl.(*transport.System)
		if !ok {
			t.Fatalf("expected *transport.System, got %T", d.Transport.Impl)
		}
		if sys.GetSSHArgs().StrictKey {
			t.Errorf("StrictKey = true, want false when validateCert=false")
		}
	})
}

func TestIOSXEPortSpeedToLinkSpeed(t *testing.T) {
	tests := []struct {
		name      string
		portSpeed string
		want      objects.InterfaceSpeed
	}{
		{name: "10 Mbit", portSpeed: "SPEED_10MB", want: 10_000},
		{name: "100 Mbit", portSpeed: "SPEED_100MB", want: 100_000},
		{name: "1 Gbit", portSpeed: "SPEED_1GB", want: 1_000_000},
		{name: "10 Gbit", portSpeed: "SPEED_10GB", want: 10_000_000},
		{name: "25 Gbit", portSpeed: "SPEED_25GB", want: 25_000_000},
		{name: "40 Gbit", portSpeed: "SPEED_40GB", want: 40_000_000},
		{name: "100 Gbit", portSpeed: "SPEED_100GB", want: 100_000_000},
		{name: "unknown speed", portSpeed: "SPEED_400GB", want: 0},
		{name: "empty speed", portSpeed: "", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := iosxePortSpeedToLinkSpeed(tt.portSpeed); got != tt.want {
				t.Errorf("iosxePortSpeedToLinkSpeed(%q) = %d, want %d", tt.portSpeed, got, tt.want)
			}
		})
	}
}

func TestVersionReplyPlatformName(t *testing.T) {
	const replyFormat = `<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" message-id="101">
<data>%s</data></rpc-reply>`
	tests := []struct {
		name string
		data string
		want string
	}{
		{
			name: "version",
			data: `<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><version>17.9</version></native>`,
			want: "IOS-XE 17.9",
		},
		{name: "no version", data: "", want: "IOS-XE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reply versionReply
			if err := xml.Unmarshal(fmt.Appendf(nil, replyFormat, tt.data), &reply); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if got := utils.GeneratePlatformName("IOS-XE", reply.Version, ""); got != tt.want {
				t.Errorf("platform = %q, want %q", got, tt.want)
			}
		})
	}
}
