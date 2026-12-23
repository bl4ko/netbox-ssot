package iosxe

import (
	"fmt"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/scrapli/scrapligo/driver/netconf"
	"github.com/scrapli/scrapligo/driver/options"
	"github.com/scrapli/scrapligo/util"
)

//nolint:revive
type IOSXESource struct {
	common.Config

	HardwareInfo hardwareReply
	SystemInfo   systemReply
	VersionInfo  versionReply
	Interfaces   map[string]iface
	ArpEntries   []arpEntry

	NBDevice     *objects.Device
	NBInterfaces map[string]*objects.Interface
}

func (is *IOSXESource) buildDriverOptions() []util.Option {
	driverOpts := []util.Option{
		options.WithAuthUsername(is.SourceConfig.Username),
		options.WithAuthPassword(is.SourceConfig.Password),
		options.WithPort(is.SourceConfig.Port),
	}
	if is.SourceConfig.SSHConfigFile != "" {
		driverOpts = append(driverOpts, options.WithSSHConfigFile(is.SourceConfig.SSHConfigFile))
	} else {
		driverOpts = append(driverOpts, options.WithSSHConfigFileSystem())
	}
	switch {
	case !is.SourceConfig.ValidateCert:
		driverOpts = append(driverOpts, options.WithAuthNoStrictKey())
	case is.SourceConfig.KnownHostsFile != "":
		driverOpts = append(driverOpts, options.WithSSHKnownHostsFile(is.SourceConfig.KnownHostsFile))
	default:
		driverOpts = append(driverOpts, options.WithSSHKnownHostsFileSystem())
	}
	return driverOpts
}

func (is *IOSXESource) Init() error {
	d, err := netconf.NewDriver(is.SourceConfig.Hostname, is.buildDriverOptions()...)
	if err != nil {
		return fmt.Errorf("failed to create driver: %s", err)
	}
	err = d.Open()
	if err != nil {
		return fmt.Errorf("failed to open driver: %s", err)
	}
	defer d.Close()

	initFunctions := []func(*netconf.Driver) error{
		is.initDeviceInfo,
		is.initDeviceHardwareInfo,
		is.initDeviceVersion,
		is.initInterfaces,
		is.initArpData,
	}

	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(d); err != nil {
			return fmt.Errorf("iosxe initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		is.Logger.Infof(
			is.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}
	return nil
}

func (is *IOSXESource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{
		is.syncDevice,
		is.syncInterfaces,
		is.syncArpTable,
	}

	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if is.SourceConfig.ContinueOnError {
				is.Logger.Errorf(
					is.Ctx,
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
			is.Logger.Infof(
				is.Ctx,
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
