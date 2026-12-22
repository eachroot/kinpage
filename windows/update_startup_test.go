package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPendingUpgradeBlocksApplicationBeforeLibraryOpen(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "KinPage.exe")
	if e := checkUpdateReady(exe); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(root, ".planet-update"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := checkUpdateReady(exe); e == nil {
		t.Fatal("pending upgrade allowed startup")
	}
}

func TestApplicationAndInstallerShareExclusiveLifetimeLock(t *testing.T) {
	// Exercise the real Windows mutex without locking out a running desktop,
	// an installer, or a second checkout running its own tests.
	name := updateLockName + "-test-" + strconv.Itoa(os.Getpid())
	release, e := acquireNamedUpdateLock(name)
	if e != nil {
		t.Fatal(e)
	}
	if second, e := acquireNamedUpdateLock(name); e == nil {
		second()
		release()
		t.Fatal("simultaneous instance was allowed")
	}
	release()
	again, e := acquireNamedUpdateLock(name)
	if e != nil {
		t.Fatal(e)
	}
	again()
}

func TestUpdateLockMatchesReleasedInstallerProtocol(t *testing.T) {
	if updateLockName != `Global\Kinpage-Installer-Transaction-v2` {
		t.Fatalf("changed the lock shared with already released installers: %q", updateLockName)
	}
	script, err := os.ReadFile(filepath.Join("scripts", "release-audit", "safe-installer.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{".onInit", "un.onInit"} {
		_, rest, found := strings.Cut(string(script), "Function "+entry)
		body, _, end := strings.Cut(rest, "FunctionEnd")
		if !found || !end || !strings.Contains(body, `CreateMutexW(p0,i1,w "`+updateLockName+`")`) {
			t.Errorf("installer %s must acquire %q", entry, updateLockName)
		}
	}
}
