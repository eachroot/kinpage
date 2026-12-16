//go:build windows && amd64

package main

import (
	"errors"
	"maps"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func previousUninstallKey() string {
	return filepath.Join(filepath.Dir(uninstallKey), "dev.puremixlab.kinpage")
}

func installedRegistration() (string, error) {
	current, err := existsKey(uninstallKey)
	if err != nil {
		return "", err
	}
	previous, err := existsKey(previousUninstallKey())
	if err != nil {
		return "", err
	}
	if previous && current {
		return "", errors.New("conflicting KinPage installations; neither registration will be replaced")
	}
	if previous {
		return previousUninstallKey(), nil
	}
	if !current {
		return "", errors.New("registered safe installation not found")
	}
	return uninstallKey, nil
}

func validatePreviousRegistration(root string, entry map[string]string) error {
	command := `"` + filepath.Join(root, "Uninstall.exe") + `"`
	if len(entry) != 5 || entry["DisplayName"] != "Kinpage" ||
		!strings.EqualFold(entry["InstallLocation"], root) ||
		!strings.EqualFold(entry["UninstallString"], command) ||
		!strings.EqualFold(entry["QuietUninstallString"], command+" /S") {
		return errors.New("previous uninstall registration is not owned by this installation")
	}
	return nil
}

func openPreviousRegistration(expected map[string]string) (registry.Key, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, previousUninstallKey(), registry.READ|registry.WRITE|windows.DELETE)
	if err != nil {
		return 0, err
	}
	info, err := k.Stat()
	if err != nil {
		k.Close()
		return 0, err
	}
	current, err := registryStrings(k, false)
	if err != nil || info.SubKeyCount != 0 || !maps.Equal(current, expected) {
		k.Close()
		return 0, errors.New("previous uninstall registration changed during upgrade")
	}
	return k, nil
}

// Rename the verified key in place at commit time. An interrupted rename leaves
// one registration for the existing transaction to validate on the next run.
func migrateRegistration(expected map[string]string) error {
	k, err := openPreviousRegistration(expected)
	if err != nil {
		return err
	}
	defer k.Close()
	name, err := windows.UTF16PtrFromString(filepath.Base(uninstallKey))
	if err != nil {
		return err
	}
	rename := windows.NewLazySystemDLL("advapi32.dll").NewProc("RegRenameKey")
	if err := rename.Find(); err != nil {
		return err
	}
	code, _, _ := rename.Call(uintptr(k), 0, uintptr(unsafe.Pointer(name)))
	if code != 0 {
		return windows.Errno(code)
	}
	return nil
}
