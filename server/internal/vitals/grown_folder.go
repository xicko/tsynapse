package vitals

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

func (s *Service) grownFolder(ctx context.Context, input *vitalsInput) (*core.Output[GrownFolder], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	var told nodelink.GrownFolder
	err := s.nodes.Call(ctx, input.DeviceID, nodelink.MethodGrownFolder, struct{}{}, &told)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.NodeError(err)
	}
	folder := shorten.Printable(told.Folder, nodelink.LongestFolder)
	if folder == "" || told.Bytes <= 0 {
		return &core.Output[GrownFolder]{}, nil
	}
	return &core.Output[GrownFolder]{Body: GrownFolder{Folder: folder, Bytes: told.Bytes, Since: clock.Known(told.Since)}}, nil
}
