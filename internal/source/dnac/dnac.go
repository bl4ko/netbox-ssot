package dnac

import (
	"crypto/tls"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	dnac "github.com/cisco-en-programmability/dnacenter-go-sdk/v8/sdk"
)

//nolint:revive
type DnacSource struct {
	common.Config

	Sites                           map[string]dnac.ResponseSitesGetSiteResponse
	Devices                         map[string]dnac.ResponseDevicesGetDeviceListResponse
	Interfaces                      map[string]dnac.ResponseDevicesGetAllInterfacesResponse
	Vlans                           map[int]dnac.ResponseDevicesGetDeviceInterfaceVLANsResponse
	WirelessLANInterfaceName2VlanID map[string]int
	SSID2WirelessProfileDetails     map[string]dnac.ResponseItemWirelessGetWirelessProfileProfileDetailsSSIDDetails
	SSID2WlanGroupName              map[string]string
	SSID2SecurityDetails            map[string]dnac.ResponseItemWirelessGetEnterpriseSSIDSSIDDetails

	Site2Parent           map[string]string
	Site2Devices          map[string]map[string]bool
	Device2Site           map[string]string
	DeviceID2InterfaceIDs map[string][]string

	DeviceID2isMissingPrimaryIP sync.Map
	VID2nbVlan                  sync.Map
	SiteID2nbSite               sync.Map
	DeviceID2nbDevice           sync.Map
	InterfaceID2nbInterface     sync.Map
}

func (ds *DnacSource) Init() error {
	dnacURL := fmt.Sprintf(
		"%s://%s:%d",
		ds.SourceConfig.HTTPScheme,
		ds.SourceConfig.Hostname,
		ds.SourceConfig.Port,
	)
	verifyTLS := ds.SourceConfig.ValidateCert || ds.SourceConfig.CAFile != ""
	Client, err := dnac.NewClientWithOptionsNoAuth(
		dnacURL,
		ds.SourceConfig.Username,
		ds.SourceConfig.Password,
		"false",
		strconv.FormatBool(verifyTLS),
		nil,
	)
	if err != nil {
		return fmt.Errorf("creating dnac client: %s", err)
	}
	if verifyTLS {
		certPool, certErr := utils.LoadExtraCert(ds.SourceConfig.CAFile)
		if certErr != nil {
			return fmt.Errorf("load dnac extra cert: %s", certErr)
		}
		Client.RestyClient().SetTLSClientConfig(&tls.Config{
			RootCAs:    certPool,
			MinVersion: tls.VersionTLS12,
		})
	}
	if err = Client.AuthClient(); err != nil {
		return fmt.Errorf("authenticating dnac client: %s", err)
	}
	initFunctions := []func(*dnac.Client) error{
		ds.initSites,
		ds.initMemberships,
		ds.initDevices,
		ds.initInterfaces,
		ds.initWirelessLANs,
	}

	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(Client); err != nil {
			return fmt.Errorf("dnac initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		ds.Logger.Infof(
			ds.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}
	return nil
}

func (ds *DnacSource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{
		ds.syncSites,
		ds.syncVlans,
		ds.syncDevices,
		ds.syncDeviceInterfaces,
		ds.syncWirelessLANs,
		ds.syncMissingDevicePrimaryIPs,
	}

	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if ds.SourceConfig.ContinueOnError {
				ds.Logger.Errorf(
					ds.Ctx,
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
			ds.Logger.Infof(
				ds.Ctx,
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
