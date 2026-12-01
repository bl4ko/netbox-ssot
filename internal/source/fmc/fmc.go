package fmc

import (
	"fmt"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/source/fmc/client"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

//nolint:revive
type FMCSource struct {
	common.Config

	Domains                  map[string]client.Domain
	Devices                  map[string]*client.DeviceInfo
	DevicePhysicalIfaces     map[string][]*client.PhysicalInterfaceInfo
	DeviceVlanIfaces         map[string][]*client.VLANInterfaceInfo
	DeviceEtherChannelIfaces map[string][]*client.EtherChannelInterfaceInfo
	DeviceSubIfaces          map[string][]*client.SubInterfaceInfo

	NBDevices        map[string]*objects.Device
	Name2NBInterface map[string]*objects.Interface
}

func (fmcs *FMCSource) Init() error {
	httpClient, err := utils.NewHTTPClient(fmcs.SourceConfig.ValidateCert, fmcs.CAFile)
	if err != nil {
		return fmt.Errorf("create new http client: %s", err)
	}

	c, err := client.NewFMCClient(
		fmcs.Ctx,
		fmcs.SourceConfig.Username,
		fmcs.SourceConfig.Password,
		string(fmcs.SourceConfig.HTTPScheme),
		fmcs.SourceConfig.Hostname,
		fmcs.SourceConfig.Port,
		httpClient,
		fmcs.Logger,
	)
	if err != nil {
		return fmt.Errorf("create FMC client: %s", err)
	}

	fmcs.Name2NBInterface = make(map[string]*objects.Interface)

	initFunctions := []func(*client.FMCClient) error{
		fmcs.initObjects,
	}
	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(c); err != nil {
			return fmt.Errorf("fmc initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		fmcs.Logger.Infof(
			fmcs.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}
	return nil
}

func (fmcs *FMCSource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{
		fmcs.syncDevices,
	}

	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if fmcs.SourceConfig.ContinueOnError {
				fmcs.Logger.Errorf(
					fmcs.Ctx,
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
			fmcs.Logger.Infof(
				fmcs.Ctx,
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
