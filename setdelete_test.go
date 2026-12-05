//go:build windows

package winfsp_test

import (
	"os"
	"slices"
	"sync"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/winfsp/go-winfsp"
	"github.com/winfsp/go-winfsp/gofs"
)

// setDeleteFS is gofs with SetDelete, which records each call.
type setDeleteFS struct {
	gofsBehaviours

	mu    sync.Mutex
	calls []bool
}

func (fs *setDeleteFS) SetDelete(
	ref *winfsp.FileSystemRef, file uintptr, name string, deleteFile bool,
) error {
	fs.mu.Lock()
	fs.calls = append(fs.calls, deleteFile)
	fs.mu.Unlock()
	if deleteFile {
		return fs.CanDelete(ref, file, name)
	}
	return nil
}

func (fs *setDeleteFS) recorded() []bool {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return slices.Clone(fs.calls)
}

// TestSetDelete checks that SetDelete hears both setting and clearing a
// file's delete flag, and that the flag decides whether the file goes at
// its last close.
func TestSetDelete(t *testing.T) {
	// POSIX read-only handling, and files written through the mount, so
	// the files can be deleted, as in TestMount.
	bb, err := gofs.NewOptions(newTestFS(), gofs.WithAttribReadOnlyTransMode(gofs.AttribReadOnlyPOSIX))
	if err != nil {
		t.Fatalf("NewOptions: %v", err)
	}
	fs := &setDeleteFS{gofsBehaviours: bb.(gofsBehaviours)}
	fspFS, err := winfsp.Mount(fs, "S:")
	if err != nil {
		t.Fatalf("Mount: %v", err)
	}
	defer fspFS.Unmount()
	for _, path := range []string{`S:\kept.txt`, `S:\deleted.txt`} {
		if err := os.WriteFile(path, []byte(helloWorld), 0o666); err != nil {
			t.Fatal(err)
		}
	}

	setDisposition(t, `S:\kept.txt`, true, false)
	setDisposition(t, `S:\deleted.txt`, true)
	if got, want := fs.recorded(), []bool{true, false, true}; !slices.Equal(got, want) {
		t.Errorf("SetDelete calls = %v, want %v", got, want)
	}
	wantFileContents(t, `S:\kept.txt`, helloWorld)
	wantNotExist(t, `S:\deleted.txt`)
}

// setDisposition opens path with delete access, sets its delete flag to
// each of flags in turn, and closes it.
func setDisposition(t *testing.T, path string, flags ...bool) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	defer windows.CloseHandle(h)
	for _, flag := range flags {
		// FILE_DISPOSITION_INFO is a single BOOLEAN.
		info := struct{ DeleteFile bool }{flag}
		err := windows.SetFileInformationByHandle(h, windows.FileDispositionInfo,
			(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
		if err != nil {
			t.Fatalf("setting the delete flag of %s to %t: %v", path, flag, err)
		}
	}
}
