package agent

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"

	"github.com/xicko/tsynapse/server/internal/node/filerequests"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errFileUnnamed = nodelink.Errorf(nodelink.CodeInvalid, "the name of the file is not valid")
	errFileMoved   = nodelink.Errorf(nodelink.CodeNotFound, "the file is no longer in the folder of the agent")
)

func (e *Executor) giveFile(ctx context.Context, hub string, body json.RawMessage) (nodelink.AgentFileGiven, error) {
	var wanted nodelink.AgentFileWanted
	if err := json.Unmarshal(body, &wanted); err != nil || wanted.Path == "" || len(wanted.Path) > addressLimit {
		return nodelink.AgentFileGiven{}, errFileUnnamed
	}
	directory, err := e.openDirectory(wanted.Directory)
	if err != nil {
		return nodelink.AgentFileGiven{}, err
	}
	packed, err := send.PackWithin(directory, wanted.Path, send.Parcel{})
	switch {
	case errors.Is(err, send.ErrOutside):
		return nodelink.AgentFileGiven{}, errFileMoved
	case err != nil:
		return nodelink.AgentFileGiven{}, filerequests.Explain(err)
	case packed.Bundle.IsGroup():
		return nodelink.AgentFileGiven{}, filerequests.Explain(send.ErrFolder)
	}
	file, given := packed.Bundle.Parcels[0], nodelink.AgentFileGiven{Name: packed.Bundle.Name, SizeBytes: packed.SizeBytes}
	if len(wanted.KnownSha256) > 0 && wanted.KnownBytes == packed.SizeBytes {
		sum, err := send.Sum(ctx, file)
		if err != nil {
			return nodelink.AgentFileGiven{}, filerequests.Explain(err)
		}
		if slices.Contains(wanted.KnownSha256, sum) {
			given.KnownSha256 = sum
			return given, nil
		}
	}
	_, err = e.requests.Give(hub, rand.Text(), file, nodelink.FilePromised{Name: given.Name, SizeBytes: given.SizeBytes})
	return given, err
}

func (e *Executor) gives() string {
	if e.requests.IsRunning() {
		return "a file of an agent goes to the hub"
	}
	return ""
}
