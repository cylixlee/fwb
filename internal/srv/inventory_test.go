package srv

import (
	"context"
	"testing"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

func TestInventoryListsSDKsProjectsAndPolicy(t *testing.T) {
	cfg := test.NewConfig(consts.ConfigKeyMirrorKeepDays, "7")
	sdks := &test.Store{SDKEntries: []domain.SDKEntry{
		{Name: "3.47.9-stable", Version: domain.FlutterVersion{Framework: "3.47.9", Channel: "stable"}},
		{Name: "3.35.0-beta", Version: domain.FlutterVersion{Framework: "3.35.0", Channel: "beta"}},
	}}
	mirrors := &test.Factory{
		RootDir:       "/mnt/c/fwb",
		ProjectDir:    "/project",
		Mirror:        &test.Mirror{Dir: "/mnt/c/fwb/projects/current-1"},
		MirrorEntries: []domain.MirrorEntry{{Name: "current-1", Path: "/mnt/c/fwb/projects/current-1"}},
	}
	flutter := &test.Flutter{Current: domain.FlutterVersion{Framework: "3.47.9", Channel: "stable"}}

	inventory, err := NewInventory(cfg, mirrors, sdks, flutter).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if inventory.Root != "/mnt/c/fwb" {
		t.Errorf("root = %q", inventory.Root)
	}
	if inventory.KeepMirrors != 7*consts.HoursPerDay*time.Hour {
		t.Errorf("keep = %v, want 7 days", inventory.KeepMirrors)
	}
	if len(inventory.SDKs) != 2 || inventory.SDKInUse != "3.47.9-stable" {
		t.Errorf("sdks = %v, in use = %q", inventory.SDKs, inventory.SDKInUse)
	}
	if len(inventory.Projects) != 1 || inventory.CurrentPath != "/mnt/c/fwb/projects/current-1" {
		t.Errorf("projects = %v, current = %q", inventory.Projects, inventory.CurrentPath)
	}
	if inventory.PubCache != "/mnt/c/fwb/pub-cache" {
		t.Errorf("pub cache = %q", inventory.PubCache)
	}
}

func TestInventorySurvivesBrokenListings(t *testing.T) {
	mirrors := &test.Factory{RootDir: "/mnt/c/fwb", ProjectErr: test.ErrInjected, MirrorsErr: test.ErrInjected}
	flutter := &test.Flutter{VersionErr: test.ErrInjected}
	sdks := &test.Store{InstalledErr: test.ErrInjected}

	inventory, err := NewInventory(test.NewConfig(), mirrors, sdks, flutter).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if inventory.SDKInUse != "" || inventory.CurrentPath != "" {
		t.Errorf("inventory = %+v, want no in-use or current entries", inventory)
	}
	if inventory.KeepMirrors != consts.DefaultMirrorKeepDays*consts.HoursPerDay*time.Hour {
		t.Errorf("keep = %v, want the default", inventory.KeepMirrors)
	}
}
