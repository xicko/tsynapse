package explorer

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	tag         = "explorer"
	ticketRoute = "/explorer/tickets/{ticket}"
	binaryType  = "application/octet-stream"
)

type ExplorerPlace struct {
	ID         string   `json:"id" doc:"Stable over restarts, and only good for this device"`
	Kind       string   `json:"kind" enum:"home,desktop,documents,downloads,pictures,music,videos,storage,card,disk,system,trash,server" doc:"system: the root of the disk. storage: what a phone has inside"`
	Name       string   `json:"name,omitempty" doc:"Only when it has one of its own, such as the label of a card"`
	Folder     string   `json:"folder,omitempty" doc:"The whole path on the device, for a shell there. Missing where no shell can go"`
	Server     string   `json:"server,omitempty" enum:"smb,sftp,ftp,webdav"`
	State      string   `json:"state" enum:"ready,asleep,login,changed_key,unreachable,needs_right" doc:"login: the server refuses the password. changed_key: it shows another key than before. needs_right: the system of the device wants a yes first"`
	Reason     string   `json:"reason,omitempty" doc:"Why it is not ready" translate:"yes"`
	Can        []string `json:"can" nullable:"false" enum:"write,trash,thumbnails,watch,search,links,zip" doc:"What works there at all"`
	FreeBytes  *int64   `json:"freeBytes,omitempty"`
	TotalBytes *int64   `json:"totalBytes,omitempty"`

	Address *ExplorerServerAddress `json:"address,omitempty" doc:"Only for a server: what was typed for it, without the password"`
}

type ExplorerServerAddress struct {
	Host        string `json:"host"`
	Port        int    `json:"port,omitempty" doc:"Missing for the usual one"`
	Login       string `json:"login,omitempty"`
	Folder      string `json:"folder,omitempty" doc:"Where the place begins. Missing for the folder where the server lets one in"`
	IsEncrypted bool   `json:"isEncrypted" doc:"Only of use for FTP and WebDAV"`
}

type ExplorerPlaceList struct {
	Items []ExplorerPlace `json:"items" nullable:"false"`
}

type ExplorerEntry struct {
	Name         string     `json:"name" doc:"As on the disk. A byte that is not UTF-8 is written as ‛ and two hex digits"`
	Kind         string     `json:"kind" enum:"folder,file,link,other" doc:"other: a pipe, a socket or a device"`
	LeadsTo      string     `json:"leadsTo,omitempty" enum:"folder,file,nothing" doc:"Only for a link. Missing when its target did not answer in time"`
	SizeBytes    *int64     `json:"sizeBytes,omitempty" doc:"Missing for a folder, and when nobody knows"`
	ChangedAt    *time.Time `json:"changedAt,omitempty" doc:"Missing when the disk did not answer in time"`
	IsHidden     bool       `json:"isHidden,omitempty"`
	IsReadOnly   bool       `json:"isReadOnly,omitempty"`
	HasThumbnail bool       `json:"hasThumbnail,omitempty"`
	IsArchive    bool       `json:"isArchive,omitempty" doc:"A zip or a tar that opens like a folder: its path is the path of a folder, too"`
}

type ExplorerFolder struct {
	Items      []ExplorerEntry `json:"items" nullable:"false" doc:"Folders first"`
	Total      int             `json:"total" doc:"How many entries the folder has with this choice of hidden"`
	NextCursor string          `json:"nextCursor,omitempty" doc:"Good for 2 minutes"`
	Mark       string          `json:"mark" doc:"Stands for exactly these entries, as they are now. A job for the whole folder names it"`
	CanWrite   bool            `json:"canWrite"`
	Archive    string          `json:"archive,omitempty" doc:"The path of the archive when the folder is inside of one. It can only be read"`

	NotShown *ExplorerNotShown `json:"notShown,omitempty" doc:"Only for the first folder of an archive that has entries which appear nowhere"`
}

type ExplorerNotShown struct {
	Count int    `json:"count" doc:"In the whole archive"`
	Why   string `json:"why" enum:"leads_out,twice,too_long,several" doc:"leads_out: the name leads to a place outside of the archive. several: not all for the same reason"`
}

type ExplorerDetails struct {
	ExplorerEntry

	Folder     string     `json:"folder,omitempty" doc:"The whole path on the device of the folder that holds it"`
	Target     string     `json:"target,omitempty" doc:"Where a link leads, as it is written in the link"`
	NeedsPhone bool       `json:"needsPhone,omitempty" doc:"It can hold a key or a login. A phone has to allow this device to open it, see ask-to-open-explorer-files"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
}

type HostInput struct {
	DeviceID string `query:"deviceId" required:"true" minLength:"1" maxLength:"64" doc:"The computer or the phone that has the place"`
}

type SpotInput struct {
	HostInput

	PlaceID string `query:"placeId" required:"true" minLength:"1" maxLength:"200"`
	Path    string `query:"path" maxLength:"4096" doc:"Inside of the place, with / between the parts on every system and none at the beginning. Empty for its root"`
}

type EntriesInput struct {
	SpotInput

	Sort       string `query:"sort" enum:"name,size,changed,kind" default:"name"`
	Descending bool   `query:"descending"`
	Hidden     bool   `query:"hidden" doc:"Hidden entries, too"`
	Search     string `query:"search" maxLength:"200" doc:"Only names of this folder that have every word in them, in any order"`
	Limit      int    `query:"limit" minimum:"1" maximum:"1000" default:"200"`
	Cursor     string `query:"cursor" maxLength:"200" doc:"The nextCursor of the previous page"`
}

type ExplorerSpot struct {
	DeviceID string `json:"deviceId" minLength:"1" maxLength:"64"`
	PlaceID  string `json:"placeId" minLength:"1" maxLength:"200"`
	Path     string `json:"path" maxLength:"4096"`
}

type ExplorerNamedInput struct {
	Body struct {
		At   ExplorerSpot `json:"at"`
		Name string       `json:"name" minLength:"1" maxLength:"255"`
	}
}

type ExplorerExpectedInput struct {
	Body struct {
		To   ExplorerSpot `json:"to" doc:"The folder, also one on a server of the device"`
		Keys []string     `json:"keys" nullable:"false" minItems:"1" maxItems:"500" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"The Idempotency-Key of each upload, or the key of a group for all its files. The group arrives as one folder"`
	}
}

type ExplorerPermissionInput struct {
	Body struct {
		DeviceID string `json:"deviceId" minLength:"1" maxLength:"64"`
	}
}

func (s *Service) Register(api huma.API, raw chi.Router) {
	raw.Post(ticketRoute, s.takeContent)
	raw.Get(ticketRoute, s.handContent)
	huma.Register(api, core.Operation("list-explorer-places", http.MethodGet, "/explorer/places", tag, "List the places of a device whose files can be looked at", http.StatusOK), s.places)
	huma.Register(api, core.Operation("list-explorer-entries", http.MethodGet, "/explorer/entries", tag, "List what is in a folder of a device", http.StatusOK), s.entries)
	huma.Register(api, core.Operation("get-explorer-entry", http.MethodGet, "/explorer/entry", tag, "Read the details of one file or folder", http.StatusOK), s.entry)
	huma.Register(api, core.Operation("make-explorer-folder", http.MethodPost, "/explorer/folders", tag, "Make a new folder", http.StatusCreated), s.makeFolder)
	huma.Register(api, core.Operation("rename-explorer-entry", http.MethodPost, "/explorer/renames", tag, "Give a file or a folder another name in the same folder. It never replaces another one", http.StatusOK), s.rename)
	huma.Register(api, core.Operation("ask-to-open-explorer-files", http.MethodPost, "/explorer/permissions", tag, "Let this device change files on a device for one hour, and open those that can hold a key or a login. A phone has to allow it", http.StatusNoContent), s.askToChange)
	huma.Register(api, core.Operation("expect-explorer-files", http.MethodPost, "/explorer/expected-files", tag, "Say into which folder a device puts files that the caller sends to it next. Ask before the first upload begins. A name that is taken gets a number", http.StatusNoContent), s.expect)
	huma.Register(api, contentOperation(), s.content)
	huma.Register(api, thumbnailOperation(), s.thumbnail)
	s.registerJobs(api)
	s.registerServers(api)
}

func contentOperation() huma.Operation {
	operation := core.Operation("get-explorer-content", http.MethodGet, "/explorer/content", tag, "Download a file of a device, or look at it", http.StatusOK)
	operation.Responses = map[string]*huma.Response{
		"200": binaryResponse("The whole file", binaryType),
		"206": binaryResponse("The requested range", binaryType),
		"304": {Description: "The file is still the same"},
	}
	return operation
}

func thumbnailOperation() huma.Operation {
	operation := core.Operation("get-explorer-thumbnail", http.MethodGet, "/explorer/thumbnail", tag, "Get a small picture of a file on a device", http.StatusOK)
	operation.Responses = map[string]*huma.Response{"200": binaryResponse("At most 320 pixels on each side", thumbnailType)}
	return operation
}

func binaryResponse(description, mediaType string) *huma.Response {
	return &huma.Response{Description: description, Content: map[string]*huma.MediaType{mediaType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}}}
}
