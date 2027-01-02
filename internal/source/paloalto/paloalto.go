package paloalto

import (
	"fmt"
	"net/http"
	"time"

	"github.com/PaloAltoNetworks/pango"
	"github.com/PaloAltoNetworks/pango/netw/interface/aggregate"
	"github.com/PaloAltoNetworks/pango/netw/interface/eth"
	"github.com/PaloAltoNetworks/pango/netw/interface/subinterface/layer3"
	"github.com/PaloAltoNetworks/pango/netw/routing/router"
	"github.com/PaloAltoNetworks/pango/netw/zone"
	"github.com/PaloAltoNetworks/pango/vsys"
	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

//nolint:revive
type PaloAltoSource struct {
	common.Config
	SystemInfo          map[string]string
	VirtualSystems      map[string]vsys.Entry
	SecurityZones       map[string]zone.Entry
	Iface2SecurityZone  map[string]string
	Iface2VirtualRouter map[string]string
	Ifaces              map[string]eth.Entry
	AggregateIfaces     []aggregate.Entry
	Iface2SubIfaces     map[string][]layer3.Entry
	VirtualRouters      map[string]router.Entry
	ArpData             []ArpEntry
	HAInfo              *HAInfo

	NBFirewall       *objects.Device
	NBPeerFirewall   *objects.Device
	NBVirtualChassis *objects.VirtualChassis
	usingManualVC    bool
}

func (pas *PaloAltoSource) Init() error {
	var transport *http.Transport
	var err error
	if pas.CAFile != "" {
		transport, err = utils.LoadExtraCertInTransportConfig(pas.CAFile)
		if err != nil {
			return fmt.Errorf("load extra cert in transport config: %s", err)
		}
	}
	c := &pango.Firewall{Client: pango.Client{
		Hostname:          pas.SourceConfig.Hostname,
		Username:          pas.SourceConfig.Username,
		Password:          pas.SourceConfig.Password,
		Logging:           pango.LogAction | pango.LogOp,
		VerifyCertificate: pas.SourceConfig.ValidateCert || pas.CAFile != "",
		Port:              uint(pas.SourceConfig.Port),
		Timeout:           constants.DefaultAPITimeout,
		Protocol:          string(pas.SourceConfig.HTTPScheme),
		Transport:         transport,
	}}

	if err := c.Initialize(); err != nil {
		return fmt.Errorf("paloalto failed to initialize client: %s", err)
	}

	initFunctions := []func(*pango.Firewall) error{
		pas.initArpData,
		pas.initSystemInfo,
		pas.initHAInfo,
		pas.initVirtualSystems,
		pas.initInterfaces,
		pas.initVirtualRouters,
	}
	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(c); err != nil {
			return fmt.Errorf("paloalto initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		pas.Logger.Infof(
			pas.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}
	return nil
}

func (pas *PaloAltoSource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{
		pas.syncDevice,
		pas.syncSecurityZones,
		pas.syncInterfaces,
		pas.syncHA,
		pas.syncArpTable,
	}

	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if pas.SourceConfig.ContinueOnError {
				pas.Logger.Errorf(
					pas.Ctx,
					"Error syncing %s: %s (continuing due to continueOnError flag)",
					funcName,
					err,
				)
				encounteredErrors = append(encounteredErrors, fmt.Errorf("%s: %w", funcName, err))
			} else {
				return err
			}
		} else {
			duration := time.Since(startTime)
			pas.Logger.Infof(
				pas.Ctx,
				"Successfully synced %s in %f seconds",
				funcName,
				duration.Seconds(),
			)
		}
	}
	if len(encounteredErrors) > 0 {
		return fmt.Errorf("encountered %d errors during sync: %v", len(encounteredErrors), encounteredErrors)
	}
	return nil
}
