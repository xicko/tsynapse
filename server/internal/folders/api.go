package folders

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const tag = "folders"

type Folder struct {
	ID        string           `json:"id" format:"uuid"`
	Name      string           `json:"name"`
	CreatedAt time.Time        `json:"createdAt"`
	Computers []FolderComputer `json:"computers" nullable:"false" doc:"The computers that hold it, the first one first"`
}

type FolderComputer struct {
	NodeID  string `json:"nodeId"`
	Path    string `json:"path" doc:"Where it lies there. ~ is the home folder"`
	Kept    bool   `json:"kept" doc:"True when the computer said last that the folder is in sync there. False until it has what it needs for that"`
	Problem string `json:"problem,omitempty" doc:"Why the folder is not in sync there" translate:"yes"`
}

type FolderList struct {
	Items []Folder `json:"items" nullable:"false"`
}

type FolderState struct {
	FolderID  string     `json:"folderId" format:"uuid"`
	NodeID    string     `json:"nodeId"`
	State     Verdict    `json:"state" enum:"in_sync,ahead,behind,working,stuck,unwatched,apart,alone,paused,untold" doc:"in_sync: Syncthing says there and on every computer in others that nothing is missing, and each has seen the whole list of the other. ahead: nothing is missing there, but another computer is not done. behind: files are missing there. working: it compares or changes files. stuck: Syncthing cannot write or read files there, or stopped the folder. unwatched: Syncthing cannot watch the folder there, so it notices a change only once a day. apart: it does not reach the computers in others, which are on. alone: no other computer of the folder is on. paused: the folder rests there. untold: it or a computer beside it runs a version that does not tell"`
	Files     int64      `json:"files,omitempty" doc:"behind: how many files are missing. stuck: how many could not be written or read"`
	Leftovers int64      `json:"leftovers,omitempty" doc:"stuck: how many of files are folders that were deleted on another computer and still hold files here that are never synced"`
	Unread    int64      `json:"unread,omitempty" doc:"stuck: how many of files are there and cannot be read, so no other computer gets them"`
	Bytes     int64      `json:"bytes,omitempty" doc:"behind: how much data is missing"`
	Others    []string   `json:"others,omitempty" nullable:"false" doc:"in_sync: the computers with the same files. apart: the computers that are not reached"`
	Reason    string     `json:"reason,omitempty" enum:"silent,refused,no_way,no_address,breaks_off" doc:"apart: silent when nothing answers, refused when the computer answers and Syncthing does not listen, no_way when no network leads there, no_address when none of the two can be called, breaks_off when a call begins and fails"`
	Since     *time.Time `json:"since,omitempty" doc:"apart: when it reached one of them last. Missing when that never was"`
}

type FolderStateList struct {
	Items []FolderState `json:"items" nullable:"false" doc:"One for each folder on each computer that is on and holds it without a problem"`
}

type FolderCheck struct {
	NodeID  string `json:"nodeId"`
	Path    string `json:"path"`
	Files   int    `json:"files" doc:"How many files are there already"`
	Bytes   int64  `json:"bytes"`
	More    bool   `json:"more,omitempty" doc:"True when there are more files than the computer counted"`
	Away    bool   `json:"away,omitempty" doc:"True when the computer cannot be asked now. It checks the place by itself when it is back"`
	Refusal string `json:"refusal,omitempty" doc:"Why the folder cannot lie there" translate:"yes"`
}

type FolderCheckList struct {
	Items []FolderCheck `json:"items" nullable:"false" doc:"In the order of the question"`
}

type FolderPlace struct {
	NodeID string `json:"nodeId" minLength:"1" maxLength:"64"`
	Path   string `json:"path,omitempty" maxLength:"500" doc:"Without it the folder lies in Synced in the home folder, with its name"`
	Again  bool   `json:"again,omitempty" doc:"Let a computer that holds the folder begin anew, for example when the folder is gone there. It gets the files of the others and deletes none"`
}

type folderChecksInput struct {
	Body struct {
		Name      string        `json:"name" minLength:"1" maxLength:"100"`
		Computers []FolderPlace `json:"computers" nullable:"false" minItems:"1" maxItems:"20"`
	}
}

type createFolderInput struct {
	Body struct {
		Name      string        `json:"name" minLength:"1" maxLength:"100"`
		Computers []FolderPlace `json:"computers" nullable:"false" minItems:"2" maxItems:"20"`
		Join      bool          `json:"join,omitempty" doc:"Say yes to it that the files of several computers come together. Needed when more than one of them has files there already"`
	}
}

type folderInput struct {
	FolderID string `path:"folderId" format:"uuid"`
}

type updateFolderInput struct {
	FolderID string `path:"folderId" format:"uuid"`
	Body     struct {
		Name      string        `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Computers []FolderPlace `json:"computers,omitempty" nullable:"false" minItems:"1" maxItems:"20" doc:"All computers that shall hold it. One that is left out keeps its files and gets no more changes. One with another path begins anew there"`
		Join      bool          `json:"join,omitempty" doc:"Say yes to it that files that lie on a new computer already come into the folder"`
	}
}

func onlyForAPerson(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if caller, _ := identity.FromContext(ctx.Context()); caller.Login == "" {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "synced folders belong to a person, and this device has no login")
			return
		}
		next(ctx)
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := huma.NewGroup(parent)
	api.UseMiddleware(onlyForAPerson(parent))
	huma.Register(api, core.Operation("list-folders", http.MethodGet, "/folders", tag, "List the folders that are synced between computers", http.StatusOK), s.list)
	huma.Register(api, core.Operation("list-folder-states", http.MethodGet, "/folder-states", tag, "Ask the computers whether the folders are in sync", http.StatusOK), s.listStates)
	huma.Register(api, core.Operation("check-folder", http.MethodPost, "/folder-checks", tag, "Ask the computers whether a folder can lie there, without changing anything", http.StatusOK), s.checkPlaces)
	huma.Register(api, core.Operation("create-folder", http.MethodPost, "/folders", tag, "Sync a folder between the chosen computers", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("update-folder", http.MethodPatch, "/folders/{folderId}", tag, "Rename a folder, or choose the computers that hold it", http.StatusOK), s.update)
	huma.Register(api, core.Operation("remove-folder", http.MethodDelete, "/folders/{folderId}", tag, "Stop syncing a folder. The files stay on every computer", http.StatusNoContent), s.remove)
}
