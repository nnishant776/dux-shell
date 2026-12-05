package combinedoutput

import "syscall"

// The combined sink must not outlive dms, or the next start would add a second one.
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}
