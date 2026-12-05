//go:build !linux

package combinedoutput

import "syscall"

func sysProcAttr() *syscall.SysProcAttr {
	return nil
}
