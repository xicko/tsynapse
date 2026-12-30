package serverstest

import (
	"context"
	"errors"
	"net"
	"os"
)

type onlyHere struct {
	net.Listener

	replaced net.Listener
}

func (o onlyHere) Close() error { return errors.Join(o.Listener.Close(), o.replaced.Close()) }

type takenByAnother struct{ onlyHere }

func (t takenByAnother) Accept() (net.Conn, error) {
	stranger, err := t.onlyHere.Accept()
	if err != nil {
		return nil, err
	}
	return nil, errors.Join(os.ErrDeadlineExceeded, stranger.Close())
}

func (f *FTP) LoseDataAfter(kept int64) { f.untilLost.Store(kept + 1) }

func (f *FTP) WrapPassiveListener(everywhere net.Listener) (net.Listener, error) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", net.JoinHostPort(f.Host, "0"))
	if err != nil {
		return nil, err
	}
	here := onlyHere{Listener: listener, replaced: everywhere}
	if f.untilLost.Add(-1) == 0 {
		return takenByAnother{here}, nil
	}
	return here, nil
}
