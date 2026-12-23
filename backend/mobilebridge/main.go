//go:build cgo

// Local FFI only. This library has no HTTP transport.
package main

import "C"
import (
	"encoding/json"
	"quantumvault/backend/companion"
	"quantumvault/backend/ledger"
	"quantumvault/backend/wallet"
	"time"
	"unsafe"
)

type record struct {
	Backup []byte
	Secret []byte
}

// QVCreate returns a device record into caller-owned memory.
//
//export QVCreate
func QVCreate(out *C.char, capacity C.int) C.int {
	if out == nil || capacity != 1024 {
		return -1
	}
	_, b, k, e := wallet.Create()
	if e != nil {
		return -1
	}
	defer clear(k)
	data, e := json.Marshal(record{b, k})
	defer clear(data)
	if e != nil || len(data) > 1024 {
		return -1
	}
	return C.int(copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), 1024), data))
}

// QVInspect authenticates a device record and returns the public key ID.
//
//export QVInspect
func QVInspect(in *C.char, n C.int, out *C.char, capacity C.int) C.int {
	if in == nil || out == nil || n <= 0 || n > 1024 || capacity != 64 {
		return -1
	}
	var r record
	defer func() { clear(r.Secret) }()
	if json.Unmarshal(unsafe.Slice((*byte)(unsafe.Pointer(in)), int(n)), &r) != nil {
		return -1
	}
	pk, e := wallet.Restore(r.Backup, r.Secret)
	if e != nil {
		return -1
	}
	return C.int(copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), 64), ledger.KeyID(pk)))
}
func main() {}

// QVApproval builds a challenge or signs only after checking the device proof.
//
//export QVApproval
func QVApproval(in *C.char, n C.int, out *C.char, capacity C.int) C.int {
	if in == nil || out == nil || n <= 0 || n > 8192 || capacity != 8192 {
		return -1
	}
	var a struct {
		Record        record
		Request       companion.Request
		Device, Proof []byte
		Sign          bool
	}
	defer func() { clear(a.Record.Secret) }()
	if json.Unmarshal(unsafe.Slice((*byte)(unsafe.Pointer(in)), int(n)), &a) != nil || !a.Request.ValidOnDevice(time.Now().Unix()) {
		return -1
	}
	data := a.Request.Message()
	if a.Sign {
		if !a.Request.VerifyDevice(a.Device, a.Proof) {
			return -1
		}
		pk, e := wallet.Restore(a.Record.Backup, a.Record.Secret)
		if e != nil || ledger.KeyID(pk) != a.Request.KeyID {
			return -1
		}
		tx, e := wallet.Sign(a.Record.Backup, a.Record.Secret, a.Request.Transfer())
		if e != nil {
			return -1
		}
		data, e = json.Marshal(map[string][]byte{"Public": pk, "Signature": tx.Signature})
		if e != nil || len(data) > 8192 {
			return -1
		}
	}
	return C.int(copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), 8192), data))
}

// QVRewrap returns a freshly encrypted local record, never a plaintext seed.
//
//export QVRewrap
func QVRewrap(in *C.char, n C.int, out *C.char, capacity C.int) C.int {
	if in == nil || out == nil || n <= 0 || n > 1024 || capacity != 1024 {
		return -1
	}
	var r record
	defer func() { clear(r.Secret) }()
	if json.Unmarshal(unsafe.Slice((*byte)(unsafe.Pointer(in)), int(n)), &r) != nil {
		return -1
	}
	_, b, k, e := wallet.Rewrap(r.Backup, r.Secret)
	if e != nil {
		return -1
	}
	defer clear(k)
	data, e := json.Marshal(record{b, k})
	defer clear(data)
	if e != nil || len(data) > 1024 {
		return -1
	}
	return C.int(copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), 1024), data))
}
