package winfsp

import (
	"unsafe"
)

var fileSystemGetOperationContext dllProc

func init() {
	registerProc("FspFileSystemGetOperationContext", &fileSystemGetOperationContext)
}

// CreateRequest is the request a Create, CreateEx or Open call is
// answering, with the parts the call isn't passed, such as the share
// mode. It's copied from WinFSP's FSP_FSCTL_TRANSACT_REQ.
type CreateRequest struct {
	// CreateOptions has the create disposition in its high 8 bits, such
	// as FILE_CREATE, and the FILE_* create options in its low 24 bits.
	CreateOptions uint32

	// FileAttributes are the attributes for a new file.
	FileAttributes uint32

	// AllocationSize is the initial allocation size for a new file.
	AllocationSize uint64

	// DesiredAccess is the access the caller asked for, and
	// GrantedAccess what it was granted, as FILE_* access rights.
	DesiredAccess uint32
	GrantedAccess uint32

	// ShareAccess is the caller's share mode, as FILE_SHARE_READ,
	// FILE_SHARE_WRITE and FILE_SHARE_DELETE flags.
	ShareAccess uint32
}

// transactCreateReq is the start of FSP_FSCTL_TRANSACT_REQ for a create,
// from fsctl.h, up to ShareAccess.
type transactCreateReq struct {
	Version            uint16
	Size               uint16
	Kind               uint32
	Hint               uint64
	CreateOptions      uint32
	FileAttributes     uint32
	SecurityDescriptor [2]uint16 // FSP_FSCTL_TRANSACT_BUF
	// The padding C puts before AllocationSize, written out so that
	// 386, which aligns uint64 to 4 bytes, lays it out the same.
	_              uint32
	AllocationSize uint64
	AccessToken    uint64
	DesiredAccess  uint32
	GrantedAccess  uint32
	ShareAccess    uint32
}

// operationContext is FSP_FILE_SYSTEM_OPERATION_CONTEXT.
type operationContext struct {
	Request  *transactCreateReq
	Response uintptr
}

// fspFsctlTransactCreateKind is FspFsctlTransactCreateKind, the kind of
// request that Create, CreateEx and Open answer.
const fspFsctlTransactCreateKind = 1

// CreateRequest returns the create request being answered, read through
// FspFileSystemGetOperationContext. WinFSP keeps the operation context
// per dispatcher thread, so it reports the request only when called
// during a Create, CreateEx or Open call, from the goroutine WinFSP
// called; otherwise it returns false.
func (fileSystem *FileSystemRef) CreateRequest() (CreateRequest, bool) {
	r, err := fileSystemGetOperationContext.Call()
	if err != nil || r == 0 {
		return CreateRequest{}, false
	}
	// r points to the dispatcher thread's operation context, in memory
	// WinFSP owns.
	oc := (*operationContext)(unsafe.Pointer(r))
	req := oc.Request
	if req == nil || req.Kind != fspFsctlTransactCreateKind {
		return CreateRequest{}, false
	}
	return CreateRequest{
		CreateOptions:  req.CreateOptions,
		FileAttributes: req.FileAttributes,
		AllocationSize: req.AllocationSize,
		DesiredAccess:  req.DesiredAccess,
		GrantedAccess:  req.GrantedAccess,
		ShareAccess:    req.ShareAccess,
	}, true
}
