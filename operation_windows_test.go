package winfsp

import (
	"testing"
	"unsafe"
)

// TestTransactCreateReqLayout checks transactCreateReq against
// FSP_FSCTL_TRANSACT_REQ in fsctl.h: a 16-byte header, then Req.Create,
// whose UINT64 AllocationSize C aligns to 8 bytes on every architecture.
func TestTransactCreateReqLayout(t *testing.T) {
	var r transactCreateReq
	for _, tt := range []struct {
		field     string
		got, want uintptr
	}{
		{"Kind", unsafe.Offsetof(r.Kind), 4},
		{"Hint", unsafe.Offsetof(r.Hint), 8},
		{"CreateOptions", unsafe.Offsetof(r.CreateOptions), 16},
		{"FileAttributes", unsafe.Offsetof(r.FileAttributes), 20},
		{"SecurityDescriptor", unsafe.Offsetof(r.SecurityDescriptor), 24},
		{"AllocationSize", unsafe.Offsetof(r.AllocationSize), 32},
		{"AccessToken", unsafe.Offsetof(r.AccessToken), 40},
		{"DesiredAccess", unsafe.Offsetof(r.DesiredAccess), 48},
		{"GrantedAccess", unsafe.Offsetof(r.GrantedAccess), 52},
		{"ShareAccess", unsafe.Offsetof(r.ShareAccess), 56},
	} {
		if tt.got != tt.want {
			t.Errorf("offset of %s = %d, want %d", tt.field, tt.got, tt.want)
		}
	}
}
