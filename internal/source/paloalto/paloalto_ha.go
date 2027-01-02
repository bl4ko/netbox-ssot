package paloalto

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/PaloAltoNetworks/pango"
	"github.com/PaloAltoNetworks/pango/dev/ha"
	pangoerrors "github.com/PaloAltoNetworks/pango/errors"
	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

const (
	haModeActivePassive = "active-passive"
	haModeActiveActive  = "active-active"

	haStateActive          = "active"
	haStateActivePrimary   = "active-primary"
	haStateActiveSecondary = "active-secondary"
	haStatePassive         = "passive"
	haStateSuspended       = "suspended"
	haStateNonFunctional   = "non-functional"

	vcPositionPrimary   = 1
	vcPositionSecondary = 2
	maxVCPriority       = 255
)

type HAAllResponse struct {
	XMLName xml.Name    `xml:"response"`
	Status  string      `xml:"status,attr"`
	Result  HAAllResult `xml:"result"`
}

type HAAllResult struct {
	Enabled string  `xml:"enabled"`
	Group   HAGroup `xml:"group"`
}

type HAGroup struct {
	Mode        string      `xml:"mode"`
	LocalInfo   HALocalInfo `xml:"local-info"`
	PeerInfo    HAPeerInfo  `xml:"peer-info"`
	RunningSync string      `xml:"running-sync"`
}

type HAActiveActiveInfo struct {
	DeviceID string `xml:"device-id"`
}

type HALocalInfo struct {
	State           string             `xml:"state"`
	Priority        string             `xml:"priority"`
	Group           string             `xml:"group"`
	Mode            string             `xml:"mode"`
	MgmtIP          string             `xml:"mgmt-ip"`
	HA1IPAddr       string             `xml:"ha1-ipaddr"`
	HA1MACAddr      string             `xml:"ha1-macaddr"`
	HA1Port         string             `xml:"ha1-link-mon-int"`
	HA1BackupIPAddr string             `xml:"ha1-backup-ipaddr"`
	HA2IPAddr       string             `xml:"ha2-ipaddr"`
	HA2MACAddr      string             `xml:"ha2-macaddr"`
	HA2BackupIPAddr string             `xml:"ha2-backup-ipaddr"`
	DeviceID        string             `xml:"device-id"`
	ActiveActive    HAActiveActiveInfo `xml:"active-active"`
}

type HAPeerInfo struct {
	ConnStatus      string             `xml:"conn-status"`
	State           string             `xml:"state"`
	Priority        string             `xml:"priority"`
	Mode            string             `xml:"mode"`
	Hostname        string             `xml:"hostname"`
	MgmtIP          string             `xml:"mgmt-ip"`
	PlatformModel   string             `xml:"platform-model"`
	SerialNum       string             `xml:"serial-num"`
	BuildRel        string             `xml:"build-rel"`
	HA1IPAddr       string             `xml:"ha1-ipaddr"`
	HA1MACAddr      string             `xml:"ha1-macaddr"`
	HA1BackupIPAddr string             `xml:"ha1-backup-ipaddr"`
	HA2IPAddr       string             `xml:"ha2-ipaddr"`
	HA2MACAddr      string             `xml:"ha2-macaddr"`
	HA2BackupIPAddr string             `xml:"ha2-backup-ipaddr"`
	DeviceID        string             `xml:"device-id"`
	ActiveActive    HAActiveActiveInfo `xml:"active-active"`
}

type HALink struct {
	Label    string
	Port     string
	LocalIP  string
	PeerIP   string
	Netmask  string
	LocalMAC string
	PeerMAC  string
}

type HAMemberInfo struct {
	Hostname   string
	Serial     string
	Model      string
	SWVersion  string
	MgmtIP     string
	State      string
	Priority   *int
	DeviceID   *int
	VCPosition *int
}

type HAInfo struct {
	Enabled            bool
	ExplicitlyDisabled bool
	ConfigUnavailable  bool
	Mode               string
	GroupID            int
	Description        string
	ConnStatus         string
	RunningSync        string
	Local              HAMemberInfo
	Peer               HAMemberInfo
	Links              []HALink
}

func (pas *PaloAltoSource) initHAInfo(c *pango.Firewall) error {
	haXMLResponse, err := c.Op("<show><high-availability><all/></high-availability></show>", "", nil, nil)
	if err != nil {
		pas.Logger.Warningf(
			pas.Ctx,
			"failed to query paloalto HA state (preserving existing Virtual Chassis membership): %s",
			err,
		)
		pas.HAInfo = nil
		return nil
	}
	var resp HAAllResponse
	if err := xml.Unmarshal(haXMLResponse, &resp); err != nil {
		pas.Logger.Warningf(
			pas.Ctx,
			"failed to unmarshal paloalto HA state (preserving existing Virtual Chassis membership): %s",
			err,
		)
		pas.HAInfo = nil
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(resp.Result.Enabled)) {
	case "yes":
	case "no":
		pas.Logger.Debugf(pas.Ctx, "paloalto HA is disabled (standalone mode)")
		pas.HAInfo = &HAInfo{Enabled: false, ExplicitlyDisabled: true}
		return nil
	default:
		pas.Logger.Warningf(
			pas.Ctx,
			"paloalto HA status is absent or ambiguous (%q); preserving existing Virtual Chassis membership",
			resp.Result.Enabled,
		)
		pas.HAInfo = nil
		return nil
	}

	var haCfg ha.Config
	configUnavailable := false
	cfg, err := c.Device.HaConfig.Get()
	if err != nil {
		var panosErr pangoerrors.Panos
		if !errors.As(err, &panosErr) || !panosErr.ObjectNotFound() {
			configUnavailable = true
			pas.Logger.Warningf(pas.Ctx, "failed to fetch paloalto HA config (continuing with operational state): %s", err)
		}
	} else {
		haCfg = cfg
	}

	pas.HAInfo = buildHAInfo(resp.Result, haCfg, pas.SystemInfo)
	pas.HAInfo.ConfigUnavailable = configUnavailable
	pas.Logger.Debugf(
		pas.Ctx,
		"detected paloalto HA: mode=%s group=%d local_state=%s peer_state=%s "+
			"peer_serial=%s conn_status=%s config_unavailable=%t links=%d",
		pas.HAInfo.Mode,
		pas.HAInfo.GroupID,
		pas.HAInfo.Local.State,
		pas.HAInfo.Peer.State,
		pas.HAInfo.Peer.Serial,
		pas.HAInfo.ConnStatus,
		pas.HAInfo.ConfigUnavailable,
		len(pas.HAInfo.Links),
	)
	return nil
}

func buildHAInfo(result HAAllResult, cfg ha.Config, sysInfo map[string]string) *HAInfo {
	local := result.Group.LocalInfo
	peer := result.Group.PeerInfo

	mode := normalizeHAMode(firstNonEmpty(result.Group.Mode, local.Mode, cfg.Mode))
	groupID := cfg.GroupId
	if groupID == 0 {
		if parsed, ok := parseNonNegativeInt(local.Group); ok {
			groupID = parsed
		}
	}

	localPrio := parsePriority(firstNonEmpty(local.Priority, cfg.ElectionDevicePriority))
	peerPrio := parsePriority(peer.Priority)

	localDevID := parseOptionalInt(firstNonEmpty(local.DeviceID, local.ActiveActive.DeviceID, cfg.AaDeviceId))
	peerDevID := parseOptionalInt(firstNonEmpty(peer.DeviceID, peer.ActiveActive.DeviceID))
	if mode == haModeActiveActive {
		localDevID, peerDevID = inferActiveActiveDeviceIDs(localDevID, peerDevID)
	}

	info := &HAInfo{
		Enabled:     true,
		Mode:        mode,
		GroupID:     groupID,
		Description: strings.TrimSpace(cfg.Description),
		ConnStatus:  strings.ToLower(strings.TrimSpace(peer.ConnStatus)),
		RunningSync: strings.ToLower(strings.TrimSpace(result.Group.RunningSync)),
		Local: HAMemberInfo{
			Hostname:  strings.TrimSpace(sysInfo["devicename"]),
			Serial:    strings.TrimSpace(sysInfo["serial"]),
			Model:     strings.TrimSpace(sysInfo["model"]),
			SWVersion: strings.TrimSpace(sysInfo["sw-version"]),
			MgmtIP:    strings.TrimSpace(local.MgmtIP),
			State:     normalizeHAState(local.State),
			Priority:  localPrio,
			DeviceID:  localDevID,
		},
		Peer: HAMemberInfo{
			Hostname:  strings.TrimSpace(peer.Hostname),
			Serial:    strings.TrimSpace(peer.SerialNum),
			Model:     strings.TrimSpace(peer.PlatformModel),
			SWVersion: strings.TrimSpace(peer.BuildRel),
			MgmtIP:    strings.TrimSpace(peer.MgmtIP),
			State:     normalizeHAState(peer.State),
			Priority:  peerPrio,
			DeviceID:  peerDevID,
		},
		Links: buildHALinks(cfg, local, peer),
	}

	assignVCPositions(info)
	return info
}

func buildHALinks(cfg ha.Config, local HALocalInfo, peer HAPeerInfo) []HALink {
	links := make([]HALink, 0)
	addLink := func(label, port, localIP, peerIP, netmask, localMAC, peerMAC string) {
		port = strings.TrimSpace(port)
		if port == "" {
			return
		}
		links = append(links, HALink{
			Label:    label,
			Port:     port,
			LocalIP:  strings.TrimSpace(localIP),
			PeerIP:   strings.TrimSpace(peerIP),
			Netmask:  strings.TrimSpace(netmask),
			LocalMAC: strings.TrimSpace(localMAC),
			PeerMAC:  strings.TrimSpace(peerMAC),
		})
	}

	if cfg.Ha1 != nil && cfg.Ha1.Port != "" {
		addLink(
			"HA1",
			cfg.Ha1.Port,
			firstNonEmpty(cfg.Ha1.IpAddress, local.HA1IPAddr),
			firstNonEmpty(cfg.PeerHa1IpAddress, peer.HA1IPAddr),
			cfg.Ha1.Netmask,
			local.HA1MACAddr,
			peer.HA1MACAddr,
		)
	} else if local.HA1Port != "" {
		addLink("HA1", local.HA1Port, local.HA1IPAddr, peer.HA1IPAddr, "", local.HA1MACAddr, peer.HA1MACAddr)
	}

	if cfg.Ha1Backup != nil && cfg.Ha1Backup.Port != "" {
		addLink(
			"HA1-Backup",
			cfg.Ha1Backup.Port,
			firstNonEmpty(cfg.Ha1Backup.IpAddress, local.HA1BackupIPAddr),
			firstNonEmpty(cfg.BackupPeerHa1IpAddress, peer.HA1BackupIPAddr),
			cfg.Ha1Backup.Netmask,
			"",
			"",
		)
	}

	if cfg.Ha2 != nil && cfg.Ha2.Port != "" {
		addLink(
			"HA2",
			cfg.Ha2.Port,
			firstNonEmpty(cfg.Ha2.IpAddress, local.HA2IPAddr),
			peer.HA2IPAddr,
			cfg.Ha2.Netmask,
			local.HA2MACAddr,
			peer.HA2MACAddr,
		)
	}

	if cfg.Ha2Backup != nil && cfg.Ha2Backup.Port != "" {
		addLink(
			"HA2-Backup",
			cfg.Ha2Backup.Port,
			firstNonEmpty(cfg.Ha2Backup.IpAddress, local.HA2BackupIPAddr),
			peer.HA2BackupIPAddr,
			cfg.Ha2Backup.Netmask,
			"",
			"",
		)
	}

	if cfg.Ha3 != nil && cfg.Ha3.Port != "" {
		addLink("HA3", cfg.Ha3.Port, "", "", "", "", "")
	}

	if cfg.Ha4 != nil && cfg.Ha4.Port != "" {
		addLink("HA4", cfg.Ha4.Port, cfg.Ha4.IpAddress, "", cfg.Ha4.Netmask, "", "")
	}

	if cfg.Ha4Backup != nil && cfg.Ha4Backup.Port != "" {
		addLink("HA4-Backup", cfg.Ha4Backup.Port, cfg.Ha4Backup.IpAddress, "", cfg.Ha4Backup.Netmask, "", "")
	}

	return links
}

func inferActiveActiveDeviceIDs(localID, peerID *int) (*int, *int) {
	if localID != nil && peerID == nil {
		other := 1 - *localID
		if other >= 0 {
			peerID = &other
		}
	} else if peerID != nil && localID == nil {
		other := 1 - *peerID
		if other >= 0 {
			localID = &other
		}
	}
	return localID, peerID
}

func assignVCPositions(info *HAInfo) {
	if info.Mode == haModeActiveActive && info.Local.DeviceID != nil {
		localPos := *info.Local.DeviceID + 1
		info.Local.VCPosition = &localPos
		if info.Peer.DeviceID != nil {
			peerPos := *info.Peer.DeviceID + 1
			info.Peer.VCPosition = &peerPos
		} else {
			peerPos := vcPositionSecondary
			if localPos == vcPositionSecondary {
				peerPos = vcPositionPrimary
			}
			info.Peer.VCPosition = &peerPos
		}
		return
	}

	primary := vcPositionPrimary
	secondary := vcPositionSecondary

	if info.Local.Serial != "" && info.Peer.Serial != "" && !strings.EqualFold(info.Local.Serial, info.Peer.Serial) {
		if strings.ToLower(info.Local.Serial) < strings.ToLower(info.Peer.Serial) {
			info.Local.VCPosition = &primary
			info.Peer.VCPosition = &secondary
		} else {
			info.Local.VCPosition = &secondary
			info.Peer.VCPosition = &primary
		}
		return
	}

	if isActivePrimaryState(info.Peer.State) && !isActivePrimaryState(info.Local.State) {
		info.Local.VCPosition = &secondary
		info.Peer.VCPosition = &primary
		return
	}
	info.Local.VCPosition = &primary
	info.Peer.VCPosition = &secondary
}

func (pas *PaloAltoSource) reconcileExistingVCPositions(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
	vcID int,
) {
	if !pas.isHAEnabled() || vcID == 0 {
		return
	}
	localExisting, peerExisting := pas.findExistingHAMembers(nbi, localDeviceName, localSiteID)
	localPos := existingDeviceVCPosition(localExisting, vcID)
	peerPos := existingDeviceVCPosition(peerExisting, vcID)

	switch {
	case localPos > 0 && peerPos > 0 && localPos != peerPos:
		pas.HAInfo.Local.VCPosition = &localPos
		pas.HAInfo.Peer.VCPosition = &peerPos
	case localPos > 0:
		pas.HAInfo.Local.VCPosition = &localPos
		if pas.HAInfo.Peer.VCPosition == nil || *pas.HAInfo.Peer.VCPosition == localPos {
			other := complementaryVCPosition(localPos)
			pas.HAInfo.Peer.VCPosition = &other
		}
	case peerPos > 0:
		pas.HAInfo.Peer.VCPosition = &peerPos
		if pas.HAInfo.Local.VCPosition == nil || *pas.HAInfo.Local.VCPosition == peerPos {
			other := complementaryVCPosition(peerPos)
			pas.HAInfo.Local.VCPosition = &other
		}
	}
}

func (pas *PaloAltoSource) findExistingHAMembers(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
) (*objects.Device, *objects.Device) {
	var localExisting *objects.Device
	if dev, ok := nbi.GetDevice(localDeviceName, localSiteID); ok {
		localExisting = dev
	} else if !pas.SourceConfig.IgnoreSerialNumbers && pas.HAInfo.Local.Serial != "" {
		if dev, ok, ambiguous := nbi.GetUniqueDeviceBySerial(pas.HAInfo.Local.Serial); ok && !ambiguous {
			localExisting = dev
		}
	}
	var peerExisting *objects.Device
	if !pas.SourceConfig.IgnoreSerialNumbers && pas.HAInfo.Peer.Serial != "" {
		if dev, ok, ambiguous := nbi.GetUniqueDeviceBySerial(pas.HAInfo.Peer.Serial); ok && !ambiguous {
			if localExisting == nil || dev.ID != localExisting.ID {
				peerExisting = dev
			}
		}
	}
	return localExisting, peerExisting
}

func existingDeviceVCPosition(dev *objects.Device, vcID int) int {
	if dev == nil || dev.VirtualChassis == nil || dev.VirtualChassis.ID != vcID {
		return 0
	}
	if dev.VCPosition == nil || *dev.VCPosition <= 0 {
		return 0
	}
	return *dev.VCPosition
}

func (pas *PaloAltoSource) existingManualVirtualChassis(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
) *objects.VirtualChassis {
	localDev, peerDev := pas.findExistingHAMembers(nbi, localDeviceName, localSiteID)
	for _, dev := range []*objects.Device{localDev, peerDev} {
		if dev == nil || dev.VirtualChassis == nil {
			continue
		}
		if !nbi.IsVirtualChassisSSOTManaged(dev.VirtualChassis.ID) {
			if vc, ok := nbi.GetVirtualChassisByID(dev.VirtualChassis.ID); ok {
				return vc
			}
			return dev.VirtualChassis
		}
	}
	return nil
}

func complementaryVCPosition(pos int) int {
	if pos == vcPositionPrimary {
		return vcPositionSecondary
	}
	return vcPositionPrimary
}

func (pas *PaloAltoSource) isHAEnabled() bool {
	return pas.HAInfo != nil && pas.HAInfo.Enabled
}

func (pas *PaloAltoSource) isHAExplicitlyDisabled() bool {
	return pas.HAInfo != nil && !pas.HAInfo.Enabled && pas.HAInfo.ExplicitlyDisabled
}

func (pas *PaloAltoSource) shouldSyncDataplaneIPs() bool {
	if !pas.isHAEnabled() {
		return true
	}
	switch pas.HAInfo.Local.State {
	case haStatePassive, haStateActiveSecondary, haStateSuspended, haStateNonFunctional:
		return false
	default:
		return true
	}
}

func (pas *PaloAltoSource) virtualChassisName(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
) string {
	localSerial := strings.TrimSpace(pas.HAInfo.Local.Serial)
	peerSerial := strings.TrimSpace(pas.HAInfo.Peer.Serial)
	if localSerial != "" && peerSerial != "" {
		first, second := localSerial, peerSerial
		if strings.ToLower(first) > strings.ToLower(second) {
			first, second = second, first
		}
		return fmt.Sprintf("ha-group-%d-%s-%s", pas.HAInfo.GroupID, first, second)
	}
	if existing := pas.existingLocalVirtualChassis(nbi, localDeviceName, localSiteID); existing != nil {
		return existing.Name
	}
	if localSerial != "" {
		return fmt.Sprintf("ha-group-%d-%s", pas.HAInfo.GroupID, localSerial)
	}
	return fmt.Sprintf("%s-ha-group-%d", localDeviceName, pas.HAInfo.GroupID)
}

func (pas *PaloAltoSource) existingLocalVirtualChassis(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
) *objects.VirtualChassis {
	if pas.NBVirtualChassis != nil && pas.NBVirtualChassis.Name != "" {
		return pas.NBVirtualChassis
	}
	var dev *objects.Device
	if existing, ok := nbi.GetDevice(localDeviceName, localSiteID); ok {
		dev = existing
	} else if existing, ok := nbi.GetDeviceBySerial(pas.HAInfo.Local.Serial); ok {
		dev = existing
	}
	if dev == nil || dev.VirtualChassis == nil {
		return nil
	}
	if vc, ok := nbi.GetVirtualChassisByID(dev.VirtualChassis.ID); ok && vc.Name != "" {
		return vc
	}
	if dev.VirtualChassis.Name != "" {
		return dev.VirtualChassis
	}
	return nil
}

func (pas *PaloAltoSource) ensureVirtualChassis(
	nbi *inventory.NetboxInventory,
	localDeviceName string,
	localSiteID int,
	master *objects.Device,
) (*objects.VirtualChassis, error) {
	vcStruct := &objects.VirtualChassis{
		NetboxObject: objects.NetboxObject{
			Tags:        pas.GetSourceTags(),
			Description: pas.HAInfo.Description,
			CustomFields: map[string]interface{}{
				constants.CustomFieldHAModeName: pas.HAInfo.Mode,
			},
		},
		Name:   pas.virtualChassisName(nbi, localDeviceName, localSiteID),
		Domain: fmt.Sprintf("ha-group-%d", pas.HAInfo.GroupID),
		Master: master,
	}
	return nbi.AddVirtualChassis(pas.Ctx, vcStruct)
}

func (pas *PaloAltoSource) syncHA(nbi *inventory.NetboxInventory) error {
	if !pas.isHAEnabled() {
		if !pas.isHAExplicitlyDisabled() && pas.NBFirewall != nil && pas.NBFirewall.VirtualChassis != nil {
			pas.Logger.Debugf(
				pas.Ctx,
				"HA state unavailable for %s; retaining VirtualChassis ID %d and its members in orphan manager",
				pas.NBFirewall.Name,
				pas.NBFirewall.VirtualChassis.ID,
			)
			nbi.RetainVirtualChassisTree(pas.NBFirewall.VirtualChassis.ID, 0)
		}
		return nil
	}
	if pas.NBFirewall == nil || pas.NBVirtualChassis == nil {
		return fmt.Errorf("cannot sync HA without local device and virtual chassis")
	}

	if err := pas.syncHAPeerDevice(nbi); err != nil {
		return err
	}
	if err := pas.syncVirtualChassisMaster(nbi); err != nil {
		return err
	}
	if pas.HAInfo.ConfigUnavailable {
		pas.Logger.Debugf(
			pas.Ctx,
			"HA config unavailable for %s; retaining VirtualChassis ID %d and HA links in orphan manager",
			pas.NBFirewall.Name,
			pas.NBVirtualChassis.ID,
		)
		nbi.RetainVirtualChassisTree(pas.NBVirtualChassis.ID, 0)
	}
	return pas.syncHALinks(nbi)
}

func (pas *PaloAltoSource) isPeerUnreachable() bool {
	return pas.HAInfo.ConnStatus != "" && pas.HAInfo.ConnStatus != "up"
}

func (pas *PaloAltoSource) hasPeerIdentity() bool {
	peer := pas.HAInfo.Peer
	return peer.Serial != "" || peer.Hostname != "" || peer.Model != "" || peer.MgmtIP != ""
}

func (pas *PaloAltoSource) syncHAPeerDevice(nbi *inventory.NetboxInventory) error {
	if !pas.hasPeerIdentity() {
		pas.Logger.Debugf(
			pas.Ctx,
			"HA peer identity unavailable for %s; retaining existing peer objects in VirtualChassis ID %d",
			pas.NBFirewall.Name,
			pas.NBVirtualChassis.ID,
		)
		nbi.RetainVirtualChassisTree(pas.NBVirtualChassis.ID, pas.NBFirewall.ID)
		return nil
	}
	peer := pas.HAInfo.Peer

	if handled, err := pas.trySyncExistingPeerBySerial(nbi, peer); handled || err != nil {
		return err
	}
	return pas.createHAPeerDevice(nbi, peer)
}

func (pas *PaloAltoSource) trySyncExistingPeerBySerial(
	nbi *inventory.NetboxInventory,
	peer HAMemberInfo,
) (bool, error) {
	if pas.SourceConfig.IgnoreSerialNumbers || peer.Serial == "" {
		return false, nil
	}
	existing, ok, ambiguous := nbi.GetUniqueDeviceBySerial(peer.Serial)
	if ambiguous {
		pas.Logger.Warningf(
			pas.Ctx,
			"multiple NetBox devices share HA peer serial %s; skipping peer device update",
			peer.Serial,
		)
		nbi.RetainVirtualChassisTree(pas.NBVirtualChassis.ID, pas.NBFirewall.ID)
		return true, nil
	}
	if !ok || existing.ID == pas.NBFirewall.ID {
		return false, nil
	}
	updated, err := pas.updateExistingPeerDevice(nbi, existing)
	if err != nil {
		return true, err
	}
	pas.NBPeerFirewall = updated
	pas.retainPeerIfUnreachable(nbi, updated.Name)
	return true, pas.syncHAPeerManagementInterface(nbi, updated, peer.MgmtIP)
}

func (pas *PaloAltoSource) createHAPeerDevice(
	nbi *inventory.NetboxInventory,
	peer HAMemberInfo,
) error {
	peerName := peer.Hostname
	if peerName == "" {
		peerName = fmt.Sprintf("%s-peer", pas.NBFirewall.Name)
	}

	peerDeviceType, peerPlatform, err := pas.resolvePeerHardware(nbi, peer)
	if err != nil {
		return err
	}
	peerSite, peerTenant, peerRole, err := pas.resolvePeerRelations(nbi, peerName)
	if err != nil {
		return err
	}

	var peerSerial string
	if !pas.SourceConfig.IgnoreSerialNumbers {
		peerSerial = peer.Serial
	}

	peerCF := map[string]interface{}{}
	if peer.State != "" {
		peerCF[constants.CustomFieldHAStateName] = peer.State
	}
	if peer.Hostname == "" && peerSerial != "" {
		peerCF[constants.CustomFieldSourceIDName] = "ha-peer:" + peerSerial
	}

	peerDeviceStruct := &objects.Device{
		NetboxObject: objects.NetboxObject{
			Tags:         pas.GetSourceTags(),
			CustomFields: peerCF,
		},
		Name:         peerName,
		Site:         peerSite,
		DeviceRole:   peerRole,
		Status:       &objects.DeviceStatusActive,
		DeviceType:   peerDeviceType,
		Tenant:       peerTenant,
		Platform:     peerPlatform,
		SerialNumber: peerSerial,
	}
	if !pas.usingManualVC {
		peerDeviceStruct.VirtualChassis = pas.NBVirtualChassis
		peerDeviceStruct.VCPosition = peer.VCPosition
		peerDeviceStruct.VCPriority = peer.Priority
	}

	peerDevice, err := nbi.AddDevice(pas.Ctx, peerDeviceStruct, inventory.DeviceSyncOptions{
		MatchBySerial:        !pas.SourceConfig.IgnoreSerialNumbers && peerSerial != "",
		PreserveExistingName: peer.Hostname == "",
	})
	if err != nil {
		return fmt.Errorf("add HA peer device %s: %w", peerName, err)
	}
	pas.NBPeerFirewall = peerDevice
	pas.retainPeerIfUnreachable(nbi, peerDevice.Name)
	return pas.syncHAPeerManagementInterface(nbi, peerDevice, peer.MgmtIP)
}

func (pas *PaloAltoSource) resolvePeerHardware(
	nbi *inventory.NetboxInventory,
	peer HAMemberInfo,
) (*objects.DeviceType, *objects.Platform, error) {
	manufacturer, err := nbi.AddManufacturer(pas.Ctx, &objects.Manufacturer{
		Name: "Palo Alto",
		Slug: utils.Slugify("Palo Alto"),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("add peer manufacturer: %w", err)
	}

	peerDeviceType := pas.NBFirewall.DeviceType
	if peer.Model != "" {
		peerDeviceType, err = nbi.AddDeviceType(pas.Ctx, &objects.DeviceType{
			Manufacturer: manufacturer,
			Model:        peer.Model,
			Slug:         utils.Slugify(manufacturer.Name + peer.Model),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("add peer device type: %w", err)
		}
	}

	peerPlatform := pas.NBFirewall.Platform
	if peer.SWVersion != "" {
		platformName := fmt.Sprintf("PAN-OS %s", peer.SWVersion)
		peerPlatform, err = nbi.AddPlatform(pas.Ctx, &objects.Platform{
			Name:         platformName,
			Slug:         utils.Slugify(platformName),
			Manufacturer: manufacturer,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("add peer platform: %w", err)
		}
	}
	return peerDeviceType, peerPlatform, nil
}

func (pas *PaloAltoSource) resolvePeerRelations(
	nbi *inventory.NetboxInventory,
	peerName string,
) (*objects.Site, *objects.Tenant, *objects.DeviceRole, error) {
	peerSite, err := common.MatchHostToSite(pas.Ctx, nbi, peerName, pas.SourceConfig.HostSiteRelations)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("match peer %s to site: %w", peerName, err)
	}
	if peerSite == nil || (len(pas.SourceConfig.HostSiteRelations) == 0 && pas.NBFirewall.Site != nil) {
		peerSite = pas.NBFirewall.Site
	}

	peerTenant, err := common.MatchHostToTenant(pas.Ctx, nbi, peerName, pas.SourceConfig.HostTenantRelations)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("match peer %s to tenant: %w", peerName, err)
	}
	if peerTenant == nil {
		peerTenant = pas.NBFirewall.Tenant
	}

	peerRole := pas.NBFirewall.DeviceRole
	if len(pas.SourceConfig.HostRoleRelations) > 0 {
		matchedRole, roleErr := common.MatchHostToRole(pas.Ctx, nbi, peerName, pas.SourceConfig.HostRoleRelations)
		if roleErr != nil {
			return nil, nil, nil, fmt.Errorf("match peer %s to role: %w", peerName, roleErr)
		}
		if matchedRole != nil {
			peerRole = matchedRole
		}
	}
	return peerSite, peerTenant, peerRole, nil
}

func (pas *PaloAltoSource) retainPeerIfUnreachable(nbi *inventory.NetboxInventory, peerName string) {
	if !pas.isPeerUnreachable() {
		return
	}
	pas.Logger.Debugf(
		pas.Ctx,
		"HA peer %s has conn_status=%q; retaining existing peer objects in VirtualChassis ID %d",
		peerName,
		pas.HAInfo.ConnStatus,
		pas.NBVirtualChassis.ID,
	)
	nbi.RetainVirtualChassisTree(pas.NBVirtualChassis.ID, pas.NBFirewall.ID)
}

func (pas *PaloAltoSource) syncHAPeerManagementInterface(
	nbi *inventory.NetboxInventory,
	peerDevice *objects.Device,
	mgmtIP string,
) error {
	if mgmtIP == "" || utils.FilterInterfaceName("management", pas.SourceConfig.InterfaceFilter) {
		return nil
	}
	mgmtType := &objects.GE1FixedInterfaceType
	if existing, ok := nbi.GetInterface("management", peerDevice.ID); ok && existing.Type != nil {
		mgmtType = existing.Type
	}
	mgmtIface, err := nbi.AddInterface(pas.Ctx, &objects.Interface{
		NetboxObject: objects.NetboxObject{
			Tags:        pas.GetSourceTags(),
			Description: "HA peer management interface",
		},
		Name:   "management",
		Type:   mgmtType,
		Device: peerDevice,
	})
	if err != nil {
		return fmt.Errorf("add peer management interface: %w", err)
	}
	if cidr := formatIPWithNetmask(mgmtIP, ""); cidr != "" {
		pas.syncIPs(nbi, mgmtIface, []string{cidr}, nil)
	}
	return nil
}

func (pas *PaloAltoSource) updateExistingPeerDevice(
	nbi *inventory.NetboxInventory,
	existing *objects.Device,
) (*objects.Device, error) {
	peer := pas.HAInfo.Peer
	peerCF := map[string]interface{}{}
	if peer.State != "" {
		peerCF[constants.CustomFieldHAStateName] = peer.State
	}
	deviceStruct := &objects.Device{
		NetboxObject: objects.NetboxObject{
			Tags:         pas.GetSourceTags(),
			CustomFields: peerCF,
		},
		Name:         existing.Name,
		Site:         existing.Site,
		DeviceRole:   existing.DeviceRole,
		Status:       existing.Status,
		DeviceType:   existing.DeviceType,
		Tenant:       existing.Tenant,
		Platform:     existing.Platform,
		SerialNumber: existing.SerialNumber,
	}
	if !pas.usingManualVC {
		deviceStruct.VirtualChassis = pas.NBVirtualChassis
		deviceStruct.VCPosition = peer.VCPosition
		deviceStruct.VCPriority = peer.Priority
	}
	updated, err := nbi.AddDevice(pas.Ctx, deviceStruct)
	if err != nil {
		return nil, fmt.Errorf("update existing HA peer device %s: %w", existing.Name, err)
	}
	return updated, nil
}

func (pas *PaloAltoSource) syncVirtualChassisMaster(nbi *inventory.NetboxInventory) error {
	if pas.usingManualVC {
		return nil
	}
	master := pas.resolveVCMaster()
	if master == nil {
		return nil
	}
	var siteID int
	if pas.NBFirewall.Site != nil {
		siteID = pas.NBFirewall.Site.ID
	}
	updatedVC, err := pas.ensureVirtualChassis(nbi, pas.NBFirewall.Name, siteID, master)
	if err != nil {
		return fmt.Errorf("update virtual chassis master: %w", err)
	}
	pas.NBVirtualChassis = updatedVC
	return nil
}

func (pas *PaloAltoSource) resolveVCMaster() *objects.Device {
	if isActivePrimaryState(pas.HAInfo.Local.State) {
		return pas.NBFirewall
	}
	if pas.NBPeerFirewall != nil && isActivePrimaryState(pas.HAInfo.Peer.State) {
		return pas.NBPeerFirewall
	}
	if pas.HAInfo.Mode == haModeActiveActive {
		if pas.HAInfo.Local.DeviceID != nil && *pas.HAInfo.Local.DeviceID == 0 {
			return pas.NBFirewall
		}
		if pas.NBPeerFirewall != nil && pas.HAInfo.Peer.DeviceID != nil && *pas.HAInfo.Peer.DeviceID == 0 {
			return pas.NBPeerFirewall
		}
	}
	return nil
}

func (pas *PaloAltoSource) syncHALinks(nbi *inventory.NetboxInventory) error {
	for _, link := range pas.HAInfo.Links {
		if link.Port == "" || utils.FilterInterfaceName(link.Port, pas.SourceConfig.InterfaceFilter) {
			continue
		}
		localIface, err := pas.ensureHAInterface(nbi, pas.NBFirewall, link.Port, link.Label, link.LocalIP, link.Netmask)
		if err != nil {
			return err
		}
		if pas.NBPeerFirewall == nil {
			continue
		}
		peerIface, err := pas.ensureHAInterface(nbi, pas.NBPeerFirewall, link.Port, link.Label, link.PeerIP, link.Netmask)
		if err != nil {
			return err
		}
		if !pas.SourceConfig.SyncHACables {
			continue
		}
		_, err = nbi.AddCable(pas.Ctx, &objects.Cable{
			NetboxObject: objects.NetboxObject{
				Tags:        pas.GetSourceTags(),
				Description: fmt.Sprintf("Palo Alto HA %s link", link.Label),
			},
			Status: &objects.CableStatusConnected,
			Label:  link.Label,
			ATerminations: []objects.CableTermination{
				{ObjectType: constants.ContentTypeDcimInterface, ObjectID: localIface.ID},
			},
			BTerminations: []objects.CableTermination{
				{ObjectType: constants.ContentTypeDcimInterface, ObjectID: peerIface.ID},
			},
		})
		if err != nil {
			return fmt.Errorf("add HA cable %s (%s): %w", link.Label, link.Port, err)
		}
	}
	return nil
}

func (pas *PaloAltoSource) isLocalSyncedInterface(port string) bool {
	if _, ok := pas.Ifaces[port]; ok {
		return true
	}
	for _, agg := range pas.AggregateIfaces {
		if agg.Name == port {
			return true
		}
	}
	return false
}

func (pas *PaloAltoSource) ensureHAInterface(
	nbi *inventory.NetboxInventory,
	dev *objects.Device,
	port string,
	label string,
	ipAddr string,
	netmask string,
) (*objects.Interface, error) {
	var iface *objects.Interface
	if dev.ID == pas.NBFirewall.ID && pas.isLocalSyncedInterface(port) {
		if existing, ok := nbi.GetInterface(port, dev.ID); ok {
			iface = existing
		}
	}
	if iface == nil {
		ifaceType := &objects.OtherInterfaceType
		if existing, ok := nbi.GetInterface(port, dev.ID); ok && existing.Type != nil {
			ifaceType = existing.Type
		}
		var err error
		iface, err = nbi.AddInterface(pas.Ctx, &objects.Interface{
			NetboxObject: objects.NetboxObject{
				Tags:        pas.GetSourceTags(),
				Description: fmt.Sprintf("HA %s link", label),
			},
			Name:   port,
			Type:   ifaceType,
			Device: dev,
		})
		if err != nil {
			return nil, fmt.Errorf("add HA interface %s on %s: %w", port, dev.Name, err)
		}
	}
	if cidr := formatIPWithNetmask(ipAddr, netmask); cidr != "" {
		pas.syncIPs(nbi, iface, []string{cidr}, nil)
	}
	return iface, nil
}

func normalizeHAMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case haModeActiveActive:
		return haModeActiveActive
	case haModeActivePassive:
		return haModeActivePassive
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func normalizeHAState(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func isActivePrimaryState(state string) bool {
	return state == haStateActive || state == haStateActivePrimary
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func parseNonNegativeInt(raw string) (int, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	val, err := strconv.Atoi(trimmed)
	if err != nil || val < 0 {
		return 0, false
	}
	return val, true
}

func parseOptionalInt(raw string) *int {
	val, ok := parseNonNegativeInt(raw)
	if !ok {
		return nil
	}
	return &val
}

func parsePriority(raw string) *int {
	val, ok := parseNonNegativeInt(raw)
	if !ok || val > maxVCPriority {
		return nil
	}
	return &val
}

func formatIPWithNetmask(ipStr, netmask string) string {
	ipStr = strings.TrimSpace(ipStr)
	if ipStr == "" {
		return ""
	}
	if strings.Contains(ipStr, "/") {
		return ipStr
	}
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}
	if netmask != "" {
		if maskIP := net.ParseIP(strings.TrimSpace(netmask)); maskIP != nil {
			if ip.To4() != nil && maskIP.To4() != nil {
				ones, _ := net.IPMask(maskIP.To4()).Size()
				return fmt.Sprintf("%s/%d", ip.String(), ones)
			}
			ones, _ := net.IPMask(maskIP).Size()
			return fmt.Sprintf("%s/%d", ip.String(), ones)
		}
	}
	if ip.To4() != nil {
		return fmt.Sprintf("%s/%d", ip.String(), constants.MaxIPv4MaskBits)
	}
	return fmt.Sprintf("%s/%d", ip.String(), constants.MaxIPv6MaskBits)
}
