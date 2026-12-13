package vmware

import (
	"context"
	"slices"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

func TestVmwareConnectionStateToDeviceStatus(t *testing.T) {
	tests := []struct {
		name  string
		state types.HostSystemConnectionState
		want  *objects.DeviceStatus
	}{
		{name: "connected", state: "connected", want: &objects.DeviceStatusActive},
		{name: "disconnected", state: "disconnected", want: &objects.DeviceStatusOffline},
		{name: "not responding", state: "notResponding", want: &objects.DeviceStatusOffline},
		{name: "empty", state: "", want: &objects.DeviceStatusOffline},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := vmwareConnectionStateToDeviceStatus(tt.state)
			if *got != *tt.want {
				t.Errorf("vmwareConnectionStateToDeviceStatus(%q) = %v, want %v", tt.state, *got, *tt.want)
			}
		})
	}
}

func TestCollectVMInterfaceDataMatchesGuestNicMacCaseInsensitively(t *testing.T) {
	testLogger, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	vc := &VmwareSource{
		Config: common.Config{
			Logger:       testLogger,
			Ctx:          context.WithValue(context.Background(), constants.CtxSourceKey, "test"),
			SourceConfig: &parser.SourceConfig{Name: "test"},
		},
	}
	netboxVM := &objects.VM{Name: "vm1", Host: &objects.Device{Name: "host1"}}

	tests := []struct {
		name     string
		hwMac    string
		guestMac string
		wantIPv4 []vmwareGuestIP
		wantIPv6 []vmwareGuestIP
		wantMac  string
		wantUp   bool
	}{
		{
			name:     "case-only mismatch lower guest",
			hwMac:    "00:50:56:AB:CD:EF",
			guestMac: "00:50:56:ab:cd:ef",
			wantIPv4: []vmwareGuestIP{{address: "10.0.0.5/24", status: &objects.IPAddressStatusDHCP}},
			wantIPv6: []vmwareGuestIP{{address: "fd00::5/64", status: &objects.IPAddressStatusSLAAC}},
			wantMac:  "00:50:56:AB:CD:EF",
			wantUp:   true,
		},
		{
			name:     "case-only mismatch lower hardware",
			hwMac:    "00:50:56:ab:cd:ef",
			guestMac: "00:50:56:AB:CD:EF",
			wantIPv4: []vmwareGuestIP{{address: "10.0.0.5/24", status: &objects.IPAddressStatusDHCP}},
			wantIPv6: []vmwareGuestIP{{address: "fd00::5/64", status: &objects.IPAddressStatusSLAAC}},
			wantMac:  "00:50:56:AB:CD:EF",
			wantUp:   true,
		},
		{
			name:     "exact match",
			hwMac:    "00:50:56:ab:cd:ef",
			guestMac: "00:50:56:ab:cd:ef",
			wantIPv4: []vmwareGuestIP{{address: "10.0.0.5/24", status: &objects.IPAddressStatusDHCP}},
			wantIPv6: []vmwareGuestIP{{address: "fd00::5/64", status: &objects.IPAddressStatusSLAAC}},
			wantMac:  "00:50:56:AB:CD:EF",
			wantUp:   true,
		},
		{
			name:     "different mac",
			hwMac:    "00:50:56:ab:cd:ef",
			guestMac: "00:50:56:ab:cd:00",
			wantIPv4: []vmwareGuestIP{},
			wantIPv6: []vmwareGuestIP{},
			wantMac:  "00:50:56:AB:CD:EF",
			wantUp:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card := &types.VirtualEthernetCard{
				VirtualDevice: types.VirtualDevice{
					Backing:     &types.VirtualEthernetCardNetworkBackingInfo{},
					Connectable: &types.VirtualDeviceConnectInfo{Connected: false},
					DeviceInfo:  &types.Description{Label: "Network adapter 1"},
				},
				MacAddress: tt.hwMac,
			}
			vmwareVM := mo.VirtualMachine{
				Guest: &types.GuestInfo{
					Net: []types.GuestNicInfo{{
						MacAddress: tt.guestMac,
						Connected:  true,
						IpConfig: &types.NetIpConfigInfo{
							IpAddress: []types.NetIpConfigInfoIpAddress{
								{
									IpAddress:    "10.0.0.5",
									PrefixLength: 24,
									Origin:       string(types.NetIpConfigInfoIpAddressOriginDhcp),
								},
								{
									IpAddress:    "fd00::5",
									PrefixLength: 64,
									Origin:       string(types.NetIpConfigInfoIpAddressOriginLinklayer),
								},
							},
						},
					}},
				},
			}

			ipv4, ipv6, iface, mac, err := vc.collectVMInterfaceData(nil, netboxVM, vmwareVM, card)
			if err != nil {
				t.Fatalf("collectVMInterfaceData() error = %v", err)
			}
			if !slices.Equal(ipv4, tt.wantIPv4) {
				t.Errorf("ipv4 = %v, want %v", ipv4, tt.wantIPv4)
			}
			if !slices.Equal(ipv6, tt.wantIPv6) {
				t.Errorf("ipv6 = %v, want %v", ipv6, tt.wantIPv6)
			}
			if mac != tt.wantMac {
				t.Errorf("mac = %q, want %q", mac, tt.wantMac)
			}
			if iface.Enabled != tt.wantUp {
				t.Errorf("enabled = %v, want %v", iface.Enabled, tt.wantUp)
			}
		})
	}
}

func TestExtractVirtualEthernetCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		device  types.BaseVirtualDevice
		wantMAC string
	}{
		{
			name:    "VirtualPCNet32",
			device:  &types.VirtualPCNet32{VirtualEthernetCard: types.VirtualEthernetCard{MacAddress: "00:50:56:00:00:01"}},
			wantMAC: "00:50:56:00:00:01",
		},
		{
			name: "VirtualVmxnet3",
			device: &types.VirtualVmxnet3{
				VirtualVmxnet: types.VirtualVmxnet{
					VirtualEthernetCard: types.VirtualEthernetCard{MacAddress: "00:50:56:00:00:02"},
				},
			},
			wantMAC: "00:50:56:00:00:02",
		},
		{
			name: "VirtualVmxnet3Vrdma",
			device: &types.VirtualVmxnet3Vrdma{
				VirtualVmxnet3: types.VirtualVmxnet3{
					VirtualVmxnet: types.VirtualVmxnet{
						VirtualEthernetCard: types.VirtualEthernetCard{MacAddress: "00:50:56:00:00:03"},
					},
				},
			},
			wantMAC: "00:50:56:00:00:03",
		},
		{
			name:    "VirtualE1000e",
			device:  &types.VirtualE1000e{VirtualEthernetCard: types.VirtualEthernetCard{MacAddress: "00:50:56:00:00:04"}},
			wantMAC: "00:50:56:00:00:04",
		},
		{
			name:    "VirtualEthernetCard base",
			device:  &types.VirtualEthernetCard{MacAddress: "00:50:56:00:00:05"},
			wantMAC: "00:50:56:00:00:05",
		},
		{
			name:    "non-ethernet device returns nil",
			device:  &types.VirtualDisk{},
			wantMAC: "",
		},
		{
			name:    "nil device returns nil",
			device:  nil,
			wantMAC: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := extractVirtualEthernetCard(tt.device)
			if tt.wantMAC == "" {
				if got != nil {
					t.Fatalf("extractVirtualEthernetCard() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("extractVirtualEthernetCard() = nil, want MAC %q", tt.wantMAC)
			}
			if got.MacAddress != tt.wantMAC {
				t.Errorf("MacAddress = %q, want %q", got.MacAddress, tt.wantMAC)
			}
		})
	}
}

func TestVmwareIPStatuses(t *testing.T) {
	t.Parallel()

	t.Run("host IPv4", func(t *testing.T) {
		t.Parallel()
		if got := vmwareHostIPv4Status(&types.HostIpConfig{Dhcp: true}); *got != objects.IPAddressStatusDHCP {
			t.Errorf("DHCP host IPv4 = %v, want DHCP", *got)
		}
		if got := vmwareHostIPv4Status(&types.HostIpConfig{Dhcp: false}); *got != objects.IPAddressStatusActive {
			t.Errorf("static host IPv4 = %v, want Active", *got)
		}
		if got := vmwareHostIPv4Status(nil); *got != objects.IPAddressStatusActive {
			t.Errorf("nil host IPv4 = %v, want Active", *got)
		}
	})

	t.Run("host IPv6", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			in   types.HostIpConfigIpV6Address
			want objects.IPAddressStatus
		}{
			{
				name: "deprecated overrides origin",
				in: types.HostIpConfigIpV6Address{
					Origin:   string(types.HostIpConfigIpV6AddressConfigTypeDhcp),
					DadState: string(types.HostIpConfigIpV6AddressStatusDeprecated),
				},
				want: objects.IPAddressStatusDeprecated,
			},
			{
				name: "dhcp origin",
				in:   types.HostIpConfigIpV6Address{Origin: string(types.HostIpConfigIpV6AddressConfigTypeDhcp)},
				want: objects.IPAddressStatusDHCP,
			},
			{
				name: "linklayer origin maps to SLAAC",
				in:   types.HostIpConfigIpV6Address{Origin: string(types.HostIpConfigIpV6AddressConfigTypeLinklayer)},
				want: objects.IPAddressStatusSLAAC,
			},
			{
				name: "manual defaults to active",
				in:   types.HostIpConfigIpV6Address{Origin: string(types.HostIpConfigIpV6AddressConfigTypeManual)},
				want: objects.IPAddressStatusActive,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if got := vmwareHostIPv6Status(tc.in); *got != tc.want {
					t.Errorf("vmwareHostIPv6Status() = %v, want %v", *got, tc.want)
				}
			})
		}
	})

	t.Run("guest IP", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			in   types.NetIpConfigInfoIpAddress
			want objects.IPAddressStatus
		}{
			{
				name: "deprecated state",
				in: types.NetIpConfigInfoIpAddress{
					Origin: string(types.NetIpConfigInfoIpAddressOriginLinklayer),
					State:  string(types.NetIpConfigInfoIpAddressStatusDeprecated),
				},
				want: objects.IPAddressStatusDeprecated,
			},
			{
				name: "dhcp origin",
				in:   types.NetIpConfigInfoIpAddress{Origin: string(types.NetIpConfigInfoIpAddressOriginDhcp)},
				want: objects.IPAddressStatusDHCP,
			},
			{
				name: "linklayer origin",
				in:   types.NetIpConfigInfoIpAddress{Origin: string(types.NetIpConfigInfoIpAddressOriginLinklayer)},
				want: objects.IPAddressStatusSLAAC,
			},
			{
				name: "empty defaults to active",
				in:   types.NetIpConfigInfoIpAddress{},
				want: objects.IPAddressStatusActive,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if got := vmwareGuestIPStatus(tc.in); *got != tc.want {
					t.Errorf("vmwareGuestIPStatus() = %v, want %v", *got, tc.want)
				}
			})
		}
	})
}
