package adb

import (
	"context"
	"os"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) environmentFor(ctx context.Context, serial string) (environment []string, release func(), err error) {
	environment = slices.Concat(os.Environ(), e.environment)
	if e.isSimulated {
		return environment, func() {}, nil
	}
	if cable, isOnCable := nodelink.CableIn(serial); isOnCable {
		server, release, err := e.cables.Hold(cable.Server)
		if err != nil {
			return nil, nil, err
		}
		return slices.Concat(environment, server.Environment()), release, nil
	}
	server, release, err := e.phones.Hold(ctx)
	if err != nil {
		if nodelink.IsADBTooOld(err) {
			return nil, nil, err
		}
		return nil, nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", err)
	}
	return slices.Concat(environment, server.Environment()), release, nil
}
