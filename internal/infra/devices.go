package infra

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/pkg/fsx"
)

type deviceRepository struct{}

// NewDeviceRepository persists custom devices in Flutter's config file.
func NewDeviceRepository() domain.DeviceRepository { return deviceRepository{} }

// customDevicesPath is the file Flutter reads its custom devices from.
//
// It mirrors flutter_tools' Config._configPath: XDG_CONFIG_HOME replaces the
// whole config directory, otherwise ~/.config/flutter is used.
func customDevicesPath() (string, error) {
	if dir := os.Getenv(consts.EnvXDGConfigHome); dir != "" {
		return filepath.Join(dir, consts.CustomDevicesFileName), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, consts.FlutterConfigDirName, consts.CustomDevicesFileName), nil
}

// readCustomDevices loads the config file, tolerating a missing one.
func readCustomDevices(path string) (map[string]any, error) {
	doc := map[string]any{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return doc, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return doc, nil
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, domain.WrapError(consts.ErrorCodeDeviceParse, err, path)
	}
	return doc, nil
}

func deviceList(doc map[string]any) []any {
	list, _ := doc[consts.JSONCustomDevices].([]any)
	return list
}

func (deviceRepository) Existing() ([]domain.DeviceEntry, error) {
	path, err := customDevicesPath()
	if err != nil {
		return nil, err
	}
	doc, err := readCustomDevices(path)
	if err != nil {
		return nil, err
	}
	list := deviceList(doc)
	entries := make([]domain.DeviceEntry, 0, len(list))
	for _, item := range list {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		entries = append(entries, domain.DeviceEntry{
			ID:  fmt.Sprint(entry[consts.JSONID]),
			Exe: hookExecutable(entry),
		})
	}
	return entries, nil
}

// hookExecutable reports the single executable the entry's hooks invoke.
func hookExecutable(entry map[string]any) string {
	seen := map[string]bool{}
	for key, raw := range entry {
		if key == consts.JSONID {
			continue
		}
		command, ok := raw.([]any)
		if !ok || len(command) == 0 {
			continue
		}
		if exe, ok := command[0].(string); ok && exe != "" {
			seen[exe] = true
		}
	}
	if len(seen) != 1 {
		return ""
	}
	for exe := range seen {
		return exe
	}
	return ""
}

func (deviceRepository) Install(spec domain.DeviceSpec) (string, error) {
	path, err := customDevicesPath()
	if err != nil {
		return "", err
	}
	doc, err := readCustomDevices(path)
	if err != nil {
		return "", err
	}

	entry := map[string]any{
		consts.JSONID:                spec.ID(),
		consts.JSONLabel:             spec.Label,
		consts.JSONSDKNameAndVersion: spec.SDKName,
		consts.JSONPlatform:          spec.Platform,
		consts.JSONEnabled:           true,
	}
	for hook, command := range spec.Hooks() {
		entry[hook] = command
	}
	if regex := spec.ForwardPortSuccessRegex(); regex != "" {
		entry[consts.JSONForwardSuccessRegex] = regex
	}

	list := deviceList(doc)
	replaced := false
	for i, item := range list {
		if m, ok := item.(map[string]any); ok && fmt.Sprint(m[consts.JSONID]) == spec.ID() {
			list[i] = entry
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, entry)
	}
	doc[consts.JSONCustomDevices] = list
	if err := fsx.WriteJSONAtomic(path, doc, consts.FilePermissions); err != nil {
		return "", err
	}
	return path, nil
}

func (deviceRepository) Remove(id string) (string, error) {
	path, err := customDevicesPath()
	if err != nil {
		return "", err
	}
	doc, err := readCustomDevices(path)
	if err != nil {
		return path, err
	}
	raw := deviceList(doc)
	list := make([]any, 0, len(raw))
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok && fmt.Sprint(m[consts.JSONID]) == id {
			continue
		}
		list = append(list, item)
	}
	doc[consts.JSONCustomDevices] = list
	if err := fsx.WriteJSONAtomic(path, doc, consts.FilePermissions); err != nil {
		return "", err
	}
	return path, nil
}
