package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/service"
)

// The developer-signed app uses SMAppService. The local distribution needs
// a separate, explicit admin confirmation to install its own launchd job.
// No command, source path, service name or destination comes from the UI.
func manageLocal(install bool) error {
	if os.Geteuid() != 0 {
		return errors.New("administrator approval required")
	}
	uid := foregroundUID()
	if uid == 0 {
		return errors.New("no console user")
	}
	plist := []byte(service.LocalPlist(uid))
	for _, dst := range []string{service.InstalledTool, service.InstalledPlist} {
		dir := filepath.Dir(dst)
		if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
			return err
		}
		for _, name := range []string{dir, dst} {
			st, err := os.Lstat(name)
			if os.IsNotExist(err) && name == dst {
				continue
			}
			if err != nil || st.Sys().(*syscall.Stat_t).Uid != 0 || st.Mode().Perm()&0022 != 0 || (name == dir && !st.IsDir()) || (name == dst && !st.Mode().IsRegular()) {
				return errors.New("unsafe helper location")
			}
		}
	}
	previous, err := os.ReadFile(service.InstalledPlist)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && !bytes.Equal(previous, plist) {
		return errors.New("different service owner or registration")
	}
	var staged string
	if install {
		exe, err := os.Executable()
		if err != nil || exe != "/Applications/ByeByeRKN.app/Contents/MacOS/byebyerkn-net" || service.Requirement(coreHashes) == "" {
			return errors.New("unexpected helper path or build")
		}
		binary, err := os.ReadFile(exe)
		if err != nil {
			return err
		}
		// Verify the exact root-owned copy before stopping the current job.
		staged, err = stageOwned(service.InstalledTool, binary, 0755)
		if err != nil {
			return err
		}
		defer os.Remove(staged)
		if err := system("/usr/bin/codesign", "--verify", "--strict", "--all-architectures", staged); err != nil {
			return err
		}
		if err := system("/usr/bin/codesign", "--verify", "--deep", "--strict", "/Applications/ByeByeRKN.app"); err != nil {
			return err
		}
		if current, err := os.ReadFile(exe); err != nil || !bytes.Equal(current, binary) {
			return errors.New("helper changed during installation")
		}
	}
	if len(previous) > 0 {
		target := "system/" + service.Label
		if system("/bin/launchctl", "print", target) == nil {
			if err := system("/bin/launchctl", "bootout", target); err != nil {
				return err
			}
		}
	} else if _, err := os.Stat(service.InstalledTool); !os.IsNotExist(err) {
		return errors.New("unexpected installed tool")
	}
	if !install {
		return removeLocal()
	}
	job, err := stageOwned(service.InstalledPlist, plist, 0644)
	if err != nil {
		return err
	}
	defer os.Remove(job)
	if err := os.Rename(staged, service.InstalledTool); err != nil {
		return err
	}
	if err := os.Rename(job, service.InstalledPlist); err != nil {
		removeLocal()
		return err
	}
	if err := system("/bin/launchctl", "bootstrap", "system", service.InstalledPlist); err != nil {
		if system("/bin/launchctl", "print", "system/"+service.Label) != nil {
			removeLocal()
		}
		return err
	}
	return nil
}
func stageOwned(path string, data []byte, mode os.FileMode) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".byebyerkn-")
	if err != nil {
		return "", err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Chown(0, 0)
	}
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
func removeLocal() error {
	for _, path := range []string{service.InstalledTool, service.InstalledPlist} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
func system(path string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C"}
	return cmd.Run()
}
