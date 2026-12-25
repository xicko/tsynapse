package terminal

import "time"

type console interface {
	read(buffer []byte) (int, error)
	write(input []byte)
	resize(to size)
	wait() int
	end() bool
	running() string
	leader() int
	holds(process int) bool
	hasOthers() bool
	close()
}

type enduring interface {
	rememberLeft(left time.Time)
}
