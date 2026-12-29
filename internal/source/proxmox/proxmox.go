package proxmox

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/luthermonson/go-proxmox"
)

//nolint:revive
type ProxmoxSource struct {
	common.Config

	Cluster         *proxmox.Cluster
	Nodes           []*proxmox.Node
	NodeIfaces      map[string][]*proxmox.NodeNetwork
	Vms             map[string][]*proxmox.VirtualMachine
	VMIfaces        map[string][]*proxmox.AgentNetworkIface
	Containers      map[string][]*proxmox.Container
	ContainerIfaces map[string][]*proxmox.ContainerInterface

	NetboxCluster *objects.Cluster
	NetboxNodes   map[string]*objects.Device
}

func (ps *ProxmoxSource) newProxmoxClient(httpClient *http.Client) *proxmox.Client {
	opts := []proxmox.Option{
		proxmox.WithHTTPClient(httpClient),
	}
	if ps.SourceConfig.APITokenID != "" && ps.SourceConfig.APITokenSecret != "" {
		opts = append(opts, proxmox.WithAPIToken(
			ps.SourceConfig.APITokenID,
			ps.SourceConfig.APITokenSecret,
		))
	} else {
		credentials := proxmox.Credentials{
			Username: ps.SourceConfig.Username,
			Password: ps.SourceConfig.Password,
		}
		opts = append(opts, proxmox.WithCredentials(&credentials))
	}

	return proxmox.NewClient(
		fmt.Sprintf("%s://%s:%d/api2/json",
			ps.SourceConfig.HTTPScheme, ps.SourceConfig.Hostname, ps.SourceConfig.Port),
		opts...,
	)
}

func (ps *ProxmoxSource) Init() error {
	httpClient, err := utils.NewHTTPClient(ps.SourceConfig.ValidateCert, ps.SourceConfig.CAFile)
	if err != nil {
		return fmt.Errorf("error creating new HTTP client: %s", err)
	}

	client := ps.newProxmoxClient(httpClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	initFuncs := []func(context.Context, *proxmox.Client) error{
		ps.initCluster,
		ps.initNodes,
	}

	for _, initFunc := range initFuncs {
		startTime := time.Now()
		if err := initFunc(ctx, client); err != nil {
			return fmt.Errorf("proxmox initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		ps.Logger.Infof(
			ps.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}

	return nil
}

func (ps *ProxmoxSource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{
		ps.syncCluster,
		ps.syncNodes,
		ps.syncVMs,
		ps.syncContainers,
	}
	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if ps.SourceConfig.ContinueOnError {
				ps.Logger.Errorf(
					ps.Ctx,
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
			ps.Logger.Infof(
				ps.Ctx,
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
