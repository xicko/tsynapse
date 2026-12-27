package agent

import (
	"crypto/rand"
	"encoding/json"
	"errors"

	"github.com/xicko/tsynapse/server/internal/node/filerequests"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errFileUnnamed = nodelink.Errorf(nodelink.CodeInvalid, "the name of the file is not valid")
	errFileMoved   = nodelink.Errorf(nodelink.CodeNotFound, "the file is no longer in the folder of the agent")
)

func (e *Executor) giveFile(hub string, body json.RawMessage) (nodelink.FilePromised, error) {
	var wanted nodelink.AgentFileWanted
	if err := json.Unmarshal(body, &wanted); err != nil || wanted.Path == "" || len(wanted.Path) > addressLimit {
		return nodelink.FilePromised{}, errFileUnnamed
	}
	directory, err := e.openDirectory(wanted.Directory)
	if err != nil {
		return nodelink.FilePromised{}, err
	}
	packed, err := send.PackWithin(directory, wanted.Path, send.Parcel{})
	switch {
	case errors.Is(err, send.ErrOutside):
		return nodelink.FilePromised{}, errFileMoved
	case err != nil:
		return nodelink.FilePromised{}, filerequests.Explain(err)
	case packed.Bundle.IsGroup():
		return nodelink.FilePromised{}, filerequests.Explain(send.ErrFolder)
	}
	return e.requests.Give(hub, rand.Text(), packed.Bundle.Parcels[0], nodelink.FilePromised{Name: packed.Bundle.Name, SizeBytes: packed.SizeBytes})
}

func (e *Executor) gives() string {
	if e.requests.IsRunning() {
		return "a file of an agent goes to the hub"
	}
	return ""
}
