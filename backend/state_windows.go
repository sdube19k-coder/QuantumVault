package main

import (
	"golang.org/x/sys/windows"
	"os"
	"strings"
)

func ownerPolicy() (*windows.SECURITY_DESCRIPTOR, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + u.User.Sid.String() + ")")
}

func protectState(f *os.File) error {
	policy, err := ownerPolicy()
	if err != nil {
		return err
	}
	acl, _, err := policy.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(f.Name(), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

func privateState(path string) bool {
	want, err := ownerPolicy()
	if err != nil {
		return false
	}
	got, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	return err == nil && strings.Replace(got.String(), "D:PAI(", "D:P(", 1) == want.String()
}
