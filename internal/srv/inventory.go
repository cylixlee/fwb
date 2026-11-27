package srv

import (
	"context"
	"path/filepath"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Inventory reads the Windows-side cache fwb keeps for this machine.
type Inventory struct {
	cfg     domain.ConfigStore
	mirrors domain.ProjectMirrorFactory
	sdks    domain.SDKStore
	flutter domain.WSLFlutterCLI
}

// NewInventory wires the inventory use case.
func NewInventory(
	cfg domain.ConfigStore,
	mirrors domain.ProjectMirrorFactory,
	sdks domain.SDKStore,
	flutter domain.WSLFlutterCLI,
) *Inventory {
	return &Inventory{cfg: cfg, mirrors: mirrors, sdks: sdks, flutter: flutter}
}

// Collect lists the SDKs, the project mirrors and the rules that prune them.
func (i *Inventory) Collect(ctx context.Context) (domain.Inventory, error) {
	root, err := i.mirrors.Root(ctx)
	if err != nil {
		return domain.Inventory{}, err
	}
	inventory := domain.Inventory{
		Root:        root,
		KeepMirrors: mirrorKeep(i.cfg),
		PubCache:    filepath.Join(root, consts.PubCacheDirectoryName),
	}
	// A broken listing must not hide the rest of the picture.
	if sdks, err := i.sdks.Installed(ctx); err == nil {
		inventory.SDKs = sdks
	}
	if projects, err := i.mirrors.Mirrors(ctx); err == nil {
		inventory.Projects = projects
	}
	inventory.SDKInUse = sdkInUse(ctx, i.flutter, inventory.SDKs)
	if p, err := i.mirrors.Project(ctx); err == nil {
		if m, err := i.mirrors.For(ctx, p, consts.TargetWindows); err == nil {
			inventory.CurrentPath = m.Path()
		}
	}
	return inventory, nil
}

// sdkInUse is the cached SDK that matches the WSL Flutter version.
func sdkInUse(ctx context.Context, flutter domain.WSLFlutterCLI, sdks []domain.SDKEntry) string {
	want, err := flutter.Version(ctx)
	if err != nil {
		return ""
	}
	channel := want.Channel
	if channel == "" {
		channel = consts.DefaultChannel
	}
	for _, sdk := range sdks {
		if sdk.Version.Framework == want.Framework && sdk.Version.Channel == channel {
			return sdk.Name
		}
	}
	return ""
}
