package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source"
)

var (
	configPath = flag.String("config", "config.yaml", "Path to the configuration file")
	dryRun     = flag.Bool("dry-run", false, "Preview changes without writing to Netbox")
)

var (
	version = "unknown"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	fmt.Printf("Running version %s built on %s (commit %s)\n\n", version, date, commit)

	startTime := time.Now()

	fmt.Printf("Netbox-SSOT has started at %s\n", startTime.Format(time.RFC3339))
	flag.Parse()
	config, err := parser.ParseConfig(*configPath)
	if err != nil {
		fmt.Println("Parser:", err)
		os.Exit(1)
	}

	mainCtx := context.Background()
	mainCtx = context.WithValue(mainCtx, constants.CtxSourceKey, "main")

	ssotLogger, err := logger.New(config.Logger.Dest, config.Logger.Level)
	if err != nil {
		fmt.Println("Logger:", err)
		os.Exit(1)
	}
	ssotLogger.Debug(mainCtx, "Parsed Logger config: ", config.Logger)
	ssotLogger.Debug(mainCtx, "Parsed Netbox config: ", config.Netbox)
	ssotLogger.Debug(mainCtx, "Parsed Source config: ", config.Sources)

	inventoryLogger, err := logger.New(config.Logger.Dest, config.Logger.Level)
	if err != nil {
		ssotLogger.Errorf(mainCtx, "inventoryLogger: %s", err)
		os.Exit(1)
	}
	if *dryRun {
		ssotLogger.Info(mainCtx, "DRY-RUN MODE ENABLED: No changes will be written to Netbox")
	}

	inventoryCtx := context.WithValue(context.Background(), constants.CtxSourceKey, "inventory")
	netboxInventory := inventory.NewNetboxInventory(inventoryCtx, inventoryLogger, config.Netbox, *dryRun)
	netboxInventory.StaleTagRemovalSourceTags = make(map[string]bool)
	for _, sourceConfig := range config.Sources {
		if sourceConfig.RemoveStaleTags {
			netboxInventory.StaleTagRemovalSourceTags[sourceConfig.Tag] = true
		}
	}
	ssotLogger.Debug(mainCtx, "Netbox inventory: ", netboxInventory)

	ssotLogger.Info(mainCtx, "Starting initializing netbox inventory")
	err = netboxInventory.Init()
	if err != nil {
		ssotLogger.Error(mainCtx, err)
		os.Exit(1)
	}
	ssotLogger.Debug(mainCtx, "Netbox inventory initialized: ", netboxInventory)

	runs := make([]sourceRun, 0, len(config.Sources))
	for i := range config.Sources {
		sourceConfig := &config.Sources[i]
		ssotLogger.Info(mainCtx, "Processing source ", sourceConfig.Name, "...")
		sourceCtx := context.WithValue(mainCtx, constants.CtxSourceKey, sourceConfig.Name)
		src, err := source.NewSource(sourceCtx, sourceConfig, ssotLogger, netboxInventory)
		if err != nil {
			ssotLogger.Error(sourceCtx, err)
			os.Exit(1)
		}
		ssotLogger.Infof(sourceCtx, "Successfully created source %s", constants.CheckMark)
		ssotLogger.Debugf(sourceCtx, "Source content: %s", src)
		runs = append(runs, sourceRun{ctx: sourceCtx, name: sourceConfig.Name, source: src})
	}
	encounteredErrors := runSources(runs, ssotLogger, netboxInventory)
	successfullRun := len(encounteredErrors) == 0 && !netboxInventory.IsIncomplete()

	if successfullRun {
		ssotLogger.Info(mainCtx, "Cleaning up orphaned objects...")
		err = netboxInventory.DeleteOrphans(config.Netbox.RemoveOrphans)
		if err != nil {
			ssotLogger.Error(mainCtx, err)
			os.Exit(1)
		}
		ssotLogger.Infof(mainCtx, "%s Successfully removed orphans", constants.CheckMark)
	} else {
		ssotLogger.Info(mainCtx, "Skipping removing orphaned objects because run failed...")
	}

	duration := time.Since(startTime)
	minutes := int(duration.Minutes())
	seconds := int((duration - time.Duration(minutes)*time.Minute).Seconds())
	if *dryRun {
		ssotLogger.Info(mainCtx, "DRY-RUN COMPLETE: Review the log above for [DRY-RUN] entries to see what would change")
	}

	if successfullRun {
		ssotLogger.Infof(
			mainCtx,
			"%s Syncing took %d min %d sec in total",
			constants.Rocket,
			minutes,
			seconds,
		)
	} else {
		for source, err := range encounteredErrors {
			ssotLogger.Infof(mainCtx, "%s syncing of source %s failed with: %v", constants.WarningSign, source, err)
		}
		os.Exit(1)
	}
}
