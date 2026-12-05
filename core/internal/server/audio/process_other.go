//go:build !linux

package audio

import "syscall"

func sysProcAttr() *syscall.SysProcAttr {
	return nil
}
