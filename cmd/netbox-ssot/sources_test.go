package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
)

type fakeSource struct {
	initErr error
	syncErr error
	synced  bool
}

func (f *fakeSource) Init() error { return f.initErr }

func (f *fakeSource) Sync(*inventory.NetboxInventory) error {
	f.synced = true
	return f.syncErr
}

func TestRunSourcesCollectsConcurrentFailures(t *testing.T) {
	l, err := logger.New(filepath.Join(t.TempDir(), "ssot.log"), logger.DEBUG)
	if err != nil {
		t.Fatal(err)
	}

	const failing = 32
	want := map[string]error{}
	runs := make([]sourceRun, 0, failing+4)
	okSources := make([]*fakeSource, 0, 4)
	initFailed := make([]*fakeSource, 0, failing/2)
	for i := range failing {
		name := fmt.Sprintf("src-%d", i)
		src := &fakeSource{}
		if i%2 == 0 {
			src.initErr = fmt.Errorf("init %s", name)
			want[name] = src.initErr
			initFailed = append(initFailed, src)
		} else {
			src.syncErr = fmt.Errorf("sync %s", name)
			want[name] = src.syncErr
		}
		runs = append(runs, sourceRun{ctx: context.Background(), name: name, source: src})
	}
	for i := range 4 {
		src := &fakeSource{}
		okSources = append(okSources, src)
		runs = append(runs, sourceRun{ctx: context.Background(), name: fmt.Sprintf("ok-%d", i), source: src})
	}

	got := runSources(runs, l, nil)

	if len(got) != len(want) {
		t.Fatalf("got %d errors, want %d", len(got), len(want))
	}
	for name, wantErr := range want {
		if !errors.Is(got[name], wantErr) {
			t.Errorf("source %s: got %v, want %v", name, got[name], wantErr)
		}
	}
	for _, src := range initFailed {
		if src.synced {
			t.Errorf("source with failed init %v was synced", src.initErr)
		}
	}
	for i, src := range okSources {
		if !src.synced {
			t.Errorf("ok-%d was not synced", i)
		}
	}
}

func TestRunSourcesAllSucceed(t *testing.T) {
	l, err := logger.New(filepath.Join(t.TempDir(), "ssot.log"), logger.DEBUG)
	if err != nil {
		t.Fatal(err)
	}
	runs := []sourceRun{
		{ctx: context.Background(), name: "a", source: &fakeSource{}},
		{ctx: context.Background(), name: "b", source: &fakeSource{}},
	}
	if got := runSources(runs, l, nil); len(got) != 0 {
		t.Fatalf("got errors %v, want none", got)
	}
}
