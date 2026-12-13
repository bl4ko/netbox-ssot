package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type WirelessLANGroup struct {
	NetboxObject
	Name   string            `json:"name,omitempty"`
	Slug   string            `json:"slug,omitempty"`
	Parent *WirelessLANGroup `json:"parent,omitempty"`
}

func (wlg WirelessLANGroup) String() string {
	return fmt.Sprintf("WirelessLANGroup{Name: %s, Slug: %s}", wlg.Name, wlg.Slug)
}

func (wlg *WirelessLANGroup) GetID() int {
	return wlg.ID
}
func (wlg *WirelessLANGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeWirelessLANGroup
}
func (wlg *WirelessLANGroup) GetAPIPath() constants.APIPath {
	return constants.WirelessLANGroupsAPIPath
}

func (wlg *WirelessLANGroup) GetNetboxObject() *NetboxObject {
	return &wlg.NetboxObject
}

type WirelessLANStatus struct {
	Choice
}

var (
	WirelessLanStatusActive     = WirelessLANStatus{Choice{Value: "active", Label: "Active"}}
	WirelessLanStatusReserved   = WirelessLANStatus{Choice{Value: "reserved", Label: "Reserved"}}
	WirelessLanStatusDisabled   = WirelessLANStatus{Choice{Value: "disabled", Label: "Disabled"}}
	WirelessLanStatusDeprecated = WirelessLANStatus{
		Choice{Value: "deprecated", Label: "Deprecated"},
	}
)

type WirelessLANAuthType struct {
	Choice
}

var (
	WirelessLanAuthTypeOpen        = WirelessLANAuthType{Choice{Value: "open", Label: "Open"}}
	WirelessLanAuthTypeWep         = WirelessLANAuthType{Choice{Value: "wep", Label: "WEP"}}
	WirelessLanAuthTypeWpaPersonal = WirelessLANAuthType{
		Choice{Value: "wpa-personal", Label: "WPA Personal (PSK)"},
	}
	WirelessLanAuthTypeWpaEnterprise = WirelessLANAuthType{
		Choice{Value: "wpa-enterprise", Label: "WPA Enterprise"},
	}
)

type WirelessLANAuthCipher struct {
	Choice
}

var (
	WirelessLANAuthCipherAuto = WirelessLANAuthCipher{Choice{Value: "auto", Label: "Auto"}}
	WirelessLANAuthCipherTkip = WirelessLANAuthCipher{Choice{Value: "tkip", Label: "TKIP"}}
	WirelessLANAuthCipherAes  = WirelessLANAuthCipher{Choice{Value: "aes", Label: "AES"}}
)

type WirelessLAN struct {
	NetboxObject
	SSID       string                 `json:"ssid,omitempty"`
	Vlan       *Vlan                  `json:"vlan,omitempty"`
	Group      *WirelessLANGroup      `json:"group,omitempty"`
	Status     *WirelessLANStatus     `json:"status,omitempty"`
	Tenant     *Tenant                `json:"tenant,omitempty"`
	AuthType   *WirelessLANAuthType   `json:"auth_type,omitempty"`
	AuthCipher *WirelessLANAuthCipher `json:"auth_cipher,omitempty"`
	AuthPsk    string                 `json:"auth_psk,omitempty"`
	Comments   string                 `json:"comments,omitempty"`
}

func (wl WirelessLAN) String() string {
	return fmt.Sprintf("WirelessLAN{SSID: %s}", wl.SSID)
}

func (wl *WirelessLAN) GetID() int {
	return wl.ID
}
func (wl *WirelessLAN) GetObjectType() constants.ContentType {
	return constants.ContentTypeWirelessLAN
}
func (wl *WirelessLAN) GetAPIPath() constants.APIPath {
	return constants.WirelessLANsAPIPath
}

func (wl *WirelessLAN) GetNetboxObject() *NetboxObject {
	return &wl.NetboxObject
}
