//go:build windows

package platform

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	apperrors "salesmonitor/backend/internal/domain/errors"

	"golang.org/x/sys/windows"
)

const (
	credTypeGeneric          uint32 = 1
	credPersistLocalMachine  uint32 = 2
	credTargetPrefix                = "SalesMonitoringSystemNext/"
)

var (
	advapi32       = windows.NewLazySystemDLL("advapi32.dll")
	procCredWriteW = advapi32.NewProc("CredWriteW")
	procCredReadW  = advapi32.NewProc("CredReadW")
	procCredDeleteW = advapi32.NewProc("CredDeleteW")
	procCredFree   = advapi32.NewProc("CredFree")
)

type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        windows.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

// WinCredStore persists secrets natively in Windows Credential Manager without touching disk plaintext or localStorage.
type WinCredStore struct{}

// NewWinCredStore constructs a Windows Credential Manager store.
func NewWinCredStore() *WinCredStore {
	return &WinCredStore{}
}

func targetName(scope string) string {
	return credTargetPrefix + scope
}

// SaveSecret writes or updates a secret under Windows Credential Manager.
func (s *WinCredStore) SaveSecret(scope, username, secret string) error {
	targetPtr, err := syscall.UTF16PtrFromString(targetName(scope))
	if err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "invalid credential target name", err)
	}
	userPtr, err := syscall.UTF16PtrFromString(username)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "invalid credential username", err)
	}
	blob := []byte(secret)
	var blobPtr *byte
	if len(blob) > 0 {
		blobPtr = &blob[0]
	}

	cred := credential{
		Type:               credTypeGeneric,
		TargetName:         targetPtr,
		CredentialBlobSize: uint32(len(blob)),
		CredentialBlob:     blobPtr,
		Persist:            credPersistLocalMachine,
		UserName:           userPtr,
	}

	r1, _, lastErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&cred)), 0)
	if r1 == 0 {
		return apperrors.Wrap(apperrors.CodeInternal, fmt.Sprintf("CredWriteW failed for scope %s", scope), lastErr)
	}
	return nil
}

// ReadSecret retrieves a secret from Windows Credential Manager. Returns ("", false, nil) if absent.
func (s *WinCredStore) ReadSecret(scope string) (string, bool, error) {
	targetPtr, err := syscall.UTF16PtrFromString(targetName(scope))
	if err != nil {
		return "", false, apperrors.Wrap(apperrors.CodeInternal, "invalid credential target name", err)
	}
	var credPtr *credential
	r1, _, lastErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)
	if r1 == 0 {
		if lastErr == windows.ERROR_NOT_FOUND {
			return "", false, nil
		}
		return "", false, apperrors.Wrap(apperrors.CodeInternal, fmt.Sprintf("CredReadW failed for scope %s", scope), lastErr)
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(credPtr)))

	if credPtr.CredentialBlobSize == 0 || credPtr.CredentialBlob == nil {
		return "", true, nil
	}
	slice := unsafe.Slice(credPtr.CredentialBlob, credPtr.CredentialBlobSize)
	out := string(append([]byte(nil), slice...))
	return out, true, nil
}

// DeleteSecret removes a stored secret from Windows Credential Manager if present.
func (s *WinCredStore) DeleteSecret(scope string) error {
	targetPtr, err := syscall.UTF16PtrFromString(targetName(scope))
	if err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "invalid credential target name", err)
	}
	r1, _, lastErr := procCredDeleteW.Call(
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(credTypeGeneric),
		0,
	)
	if r1 == 0 && lastErr != windows.ERROR_NOT_FOUND {
		return apperrors.Wrap(apperrors.CodeInternal, fmt.Sprintf("CredDeleteW failed for scope %s", scope), lastErr)
	}
	return nil
}

// EnsureAppDir creates an application directory with restrictive permissions (0700).
func EnsureAppDir(dir string) error {
	return os.MkdirAll(dir, 0o700)
}
