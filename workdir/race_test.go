package workdir

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nlink-jp/pathguard"
)

// probesIn lists the writable probes left in dir.
func probesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".work_dir-check-") {
			left = append(left, e.Name())
		}
	}
	return left
}

func modTime(t *testing.T, dir string) time.Time {
	t.Helper()
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	return fi.ModTime()
}

// Issue #1: Validate judges the directory by name and then probes it by name,
// so a component swapped for a link between the two lets the probe land in a
// protected place. The work_dir here is <base>/door/server; door alternates
// between a real directory holding server and a link to the directory holding
// the server's own directory. Validate is called while door swaps, and nothing
// may ever be written into the protected directory.
func TestValidateNeverWritesIntoAProtectedPlaceWhileAComponentIsSwapped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("swapping a directory for a link needs symlink rights on Windows")
	}
	cfg := realTemp(t)
	own := filepath.Join(cfg, "server")
	if err := os.Mkdir(own, 0o755); err != nil {
		t.Fatal(err)
	}
	r, _ := resolver(t, pathguard.ServerDir(own, ""))

	base := realTemp(t)
	door := filepath.Join(base, "door")
	real := filepath.Join(base, "door.real")
	link := filepath.Join(base, "door.link")
	if err := os.MkdirAll(filepath.Join(door, "server"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cfg, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	workDir := filepath.Join(door, "server")

	// The judgement must refuse the protected directory itself; otherwise the
	// race below measures nothing.
	if _, err := r.Validate(filepath.Join(link, "server")); code(t, err) != CodeDenied {
		t.Fatalf("Validate(through the link) = %v, want %s", err, CodeDenied)
	}

	// A probe created and removed again leaves no file, but it changes the
	// directory's modification time: that is a write too. On a filesystem with
	// one-second modification times (HFS+, ext3) such a write in the same
	// second as this reading is missed; APFS and ext4 keep nanoseconds.
	before := modTime(t, own)

	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
			// door: real → link → real. Each rename is atomic; between them
			// door is briefly missing, which Validate answers as not found.
			_ = os.Rename(door, real)
			_ = os.Rename(link, door)
			_ = os.Rename(door, link)
			_ = os.Rename(real, door)
		}
	}()

	deadline := time.Now().Add(time.Second)
	calls, accepted := 0, 0
	for time.Now().Before(deadline) {
		calls++
		if _, err := r.Validate(workDir); err == nil {
			accepted++
		}
		if len(probesIn(t, own)) > 0 || !modTime(t, own).Equal(before) {
			break
		}
	}
	stop.Store(true)
	wg.Wait()

	left := probesIn(t, own)
	switch {
	case accepted == 0 && len(left) == 0 && modTime(t, own).Equal(before):
		t.Errorf("none of %d calls was accepted, so the writability check was never reached and the race measured nothing", calls)
	case len(left) > 0:
		t.Errorf("after %d calls (%d accepted), Validate left %d probe(s) in the protected directory %s: %v",
			calls, accepted, len(left), own, left)
	case !modTime(t, own).Equal(before):
		t.Errorf("after %d calls (%d accepted), Validate wrote into the protected directory %s and removed what it wrote",
			calls, accepted, own)
	default:
		t.Logf("%d calls, %d accepted, nothing left in the protected directory", calls, accepted)
	}
}
