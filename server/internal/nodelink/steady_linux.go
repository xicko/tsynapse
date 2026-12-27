package nodelink

import "golang.org/x/sys/unix"

const mostUnsent = 128 << 10

func limitUnsent(socket uintptr) {
	_ = unix.SetsockoptInt(int(socket), unix.IPPROTO_TCP, unix.TCP_NOTSENT_LOWAT, mostUnsent)
}
