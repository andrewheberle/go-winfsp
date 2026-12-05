//go:build windows

package winfsp_test

import (
	"sync"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/winfsp/go-winfsp"
	"github.com/winfsp/go-winfsp/gofs"
)

// createRequestFS is gofs that records the create request each Create
// and Open answers.
type createRequestFS struct {
	gofsBehaviours

	mu  sync.Mutex
	got map[string]createRequestResult // by call and file name
}

type createRequestResult struct {
	req winfsp.CreateRequest
	ok  bool
}

func (fs *createRequestFS) record(call string, ref *winfsp.FileSystemRef, name string) {
	req, ok := ref.CreateRequest()
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.got[call+" "+name] = createRequestResult{req, ok}
}

func (fs *createRequestFS) result(key string) (createRequestResult, bool) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	r, ok := fs.got[key]
	return r, ok
}

func (fs *createRequestFS) Open(
	ref *winfsp.FileSystemRef, name string,
	createOptions, grantedAccess uint32,
	info *winfsp.FSP_FSCTL_FILE_INFO,
) (uintptr, error) {
	fs.record("open", ref, name)
	return fs.gofsBehaviours.Open(ref, name, createOptions, grantedAccess, info)
}

func (fs *createRequestFS) Create(
	ref *winfsp.FileSystemRef, name string,
	createOptions, grantedAccess, fileAttributes uint32,
	securityDescriptor *windows.SECURITY_DESCRIPTOR,
	allocationSize uint64, info *winfsp.FSP_FSCTL_FILE_INFO,
) (uintptr, error) {
	fs.record("create", ref, name)
	return fs.gofsBehaviours.Create(ref, name, createOptions, grantedAccess, fileAttributes,
		securityDescriptor, allocationSize, info)
}

// TestCreateRequest checks that Create and Open can read the share mode,
// access and disposition of the request they answer, and that
// CreateRequest reports nothing outside them.
func TestCreateRequest(t *testing.T) {
	testFS := newTestFS()
	testFS.addTestFile(`\hello.txt`, []byte(helloWorld))
	fs := &createRequestFS{
		gofsBehaviours: gofs.New(testFS).(gofsBehaviours),
		got:            map[string]createRequestResult{},
	}
	fspFS, err := winfsp.Mount(fs, "R:")
	if err != nil {
		t.Fatalf("Mount: %v", err)
	}
	defer fspFS.Unmount()

	tests := []struct {
		name        string
		path        string
		share       uint32
		disposition uint32
		key         string
		// wantDisposition is the NT create disposition in the high 8
		// bits of CreateOptions.
		wantDisposition uint32
	}{
		{"open sharing read", `R:\hello.txt`, windows.FILE_SHARE_READ, windows.OPEN_EXISTING, `open \hello.txt`, windows.FILE_OPEN},
		{"open sharing everything", `R:\hello.txt`,
			windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE,
			windows.OPEN_EXISTING, `open \hello.txt`, windows.FILE_OPEN},
		{"create sharing delete", `R:\new.txt`, windows.FILE_SHARE_DELETE, windows.CREATE_NEW, `create \new.txt`, windows.FILE_CREATE},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := windows.UTF16PtrFromString(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			h, err := windows.CreateFile(name, windows.GENERIC_READ, tt.share, nil, tt.disposition, 0, 0)
			if err != nil {
				t.Fatalf("opening %s: %v", tt.path, err)
			}
			windows.CloseHandle(h)
			r, ok := fs.result(tt.key)
			if !ok {
				t.Fatalf("no %s call", tt.key)
			}
			if !r.ok {
				t.Fatal("CreateRequest reported no request")
			}
			if r.req.ShareAccess != tt.share {
				t.Errorf("ShareAccess = %#x, want %#x", r.req.ShareAccess, tt.share)
			}
			if r.req.DesiredAccess&windows.FILE_READ_DATA == 0 {
				t.Errorf("DesiredAccess = %#x, want FILE_READ_DATA in it", r.req.DesiredAccess)
			}
			if got := r.req.CreateOptions >> 24; got != tt.wantDisposition {
				t.Errorf("disposition = %d, want %d", got, tt.wantDisposition)
			}
		})
	}

	if _, ok := fspFS.CreateRequest(); ok {
		t.Error("CreateRequest reported a request outside Create and Open")
	}
}
