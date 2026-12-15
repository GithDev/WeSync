package discovery

import (
	"syscall"
)

func reuseAddrControl(_ string, _ string, c syscall.RawConn) error {
	return c.Control(func(fd uintptr) {
		syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	})
}

func joinGroupByAddr(c syscall.RawConn, mreq *syscall.IPMreq) error {
	var err error
	if cerr := c.Control(func(fd uintptr) {
		err = syscall.SetsockoptIPMreq(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, mreq)
	}); cerr != nil {
		return cerr
	}
	return err
}
