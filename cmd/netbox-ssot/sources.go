package main

import (
	"context"
	"sync"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
)

type sourceRun struct {
	ctx    context.Context
	name   string
	source common.Source
}

func runSources(
	runs []sourceRun,
	ssotLogger *logger.Logger,
	nbi *inventory.NetboxInventory,
) map[string]error {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs = map[string]error{}
	)
	for _, run := range runs {
		wg.Go(func() {
			if err := runSource(run, ssotLogger, nbi); err != nil {
				ssotLogger.Error(run.ctx, err)
				mu.Lock()
				errs[run.name] = err
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return errs
}

func runSource(run sourceRun, ssotLogger *logger.Logger, nbi *inventory.NetboxInventory) error {
	ssotLogger.Info(run.ctx, "Initializing source")
	if err := run.source.Init(); err != nil {
		return err
	}
	ssotLogger.Infof(run.ctx, "Successfully initialized source %s", constants.CheckMark)

	ssotLogger.Info(run.ctx, "Syncing source...")
	if err := run.source.Sync(nbi); err != nil {
		return err
	}
	ssotLogger.Infof(run.ctx, "Source synced successfully %s", constants.CheckMark)
	return nil
}
