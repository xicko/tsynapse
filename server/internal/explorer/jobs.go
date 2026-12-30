package explorer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const longestJobID = 64

type ExplorerItem struct {
	PlaceID string `json:"placeId" minLength:"1" maxLength:"200"`
	Path    string `json:"path" minLength:"1" maxLength:"4096"`
}

type ExplorerWholeFolder struct {
	PlaceID string   `json:"placeId" minLength:"1" maxLength:"200"`
	Path    string   `json:"path" maxLength:"4096"`
	Hidden  bool     `json:"hidden,omitempty" doc:"Hidden entries, too"`
	Search  string   `json:"search,omitempty" maxLength:"200" doc:"Only what this search shows"`
	Except  []string `json:"except,omitempty" nullable:"false" maxItems:"1000" doc:"Names that stay out"`
	Mark    string   `json:"mark" minLength:"1" maxLength:"200" doc:"The mark that came with the list. When anything in the folder is different by now, the device answers stale and does nothing"`
}

type ExplorerNewJobInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client. The same request sent again with it answers with that job"`
	Body           struct {
		DeviceID  string               `json:"deviceId" minLength:"1" maxLength:"64" doc:"The device that has the files. It does the work"`
		Kind      string               `json:"kind" enum:"copy,move,trash,delete,measure,zip,unzip" doc:"delete is forever, and measure only counts"`
		Items     []ExplorerItem       `json:"items,omitempty" nullable:"false" minItems:"1" maxItems:"1000" doc:"Either these or allIn"`
		AllIn     *ExplorerWholeFolder `json:"allIn,omitempty" doc:"Everything in a folder, for more than the app has loaded"`
		To        *ExplorerSpot        `json:"to,omitempty" doc:"The folder for copy, move, zip and unzip. For copy and move it can be on another device"`
		Name      string               `json:"name,omitempty" maxLength:"255" doc:"The name of the zip, with its ending"`
		WhenThere string               `json:"whenThere,omitempty" enum:"ask,skip,replace,both" default:"ask" doc:"What happens when the name is taken. both: it gets a number. A zip always gets one"`
	}
}

type JobInput struct {
	HostInput

	JobID string `path:"jobId" minLength:"1" maxLength:"64"`
}

type ExplorerJobAnswerInput struct {
	JobInput

	Body struct {
		WhenThere string `json:"whenThere" enum:"skip,replace,both"`
		ForAll    bool   `json:"forAll,omitempty" doc:"For every other name that is taken in this job, too"`
	}
}

type ExplorerQuestion struct {
	Name  string        `json:"name"`
	Here  ExplorerEntry `json:"here" doc:"What would be put there"`
	There ExplorerEntry `json:"there" doc:"What is there already"`
}

type ExplorerProblem struct {
	Path   string `json:"path"`
	Code   string `json:"code" doc:"The same word as in the type of a problem, such as denied or bad-name"`
	Reason string `json:"reason" translate:"yes"`
}

type ExplorerJob struct {
	ID           string            `json:"id"`
	DeviceID     string            `json:"deviceId"`
	Kind         string            `json:"kind" enum:"copy,move,trash,delete,measure,zip,unzip"`
	ToDeviceID   string            `json:"toDeviceId,omitempty" doc:"The device that gets the files, when it is another one"`
	IsAway       bool              `json:"isAway,omitempty" doc:"A server or the other device does not answer now. The job goes on by itself when it does. It ends after some minutes for a server, and after a day for a device"`
	State        string            `json:"state" enum:"waiting,running,asks,done,failed,stopped" doc:"done: at least one file came through, see problems for the others. failed: none did, or the disk was full and the job stopped there"`
	Names        []string          `json:"names" nullable:"false" doc:"The first three things that it is about"`
	ItemCount    int               `json:"itemCount"`
	DoneFiles    int64             `json:"doneFiles"`
	DoneBytes    int64             `json:"doneBytes"`
	Files        *int64            `json:"files,omitempty" doc:"Missing until they are counted"`
	Bytes        *int64            `json:"bytes,omitempty" doc:"Missing until they are counted"`
	Current      string            `json:"current,omitempty" doc:"The name of the file that moves now"`
	Question     *ExplorerQuestion `json:"question,omitempty" doc:"Only while state is asks"`
	Problems     []ExplorerProblem `json:"problems" nullable:"false" doc:"The first 20"`
	ProblemCount int               `json:"problemCount"`
	CanUndo      bool              `json:"canUndo"`
	CanRetry     bool              `json:"canRetry,omitempty" doc:"Something is missing, and the same job can bring it"`
	Undoes       string            `json:"undoes,omitempty" doc:"The id of the job that this one takes back"`
	StartedAt    time.Time         `json:"startedAt"`
	EndedAt      *time.Time        `json:"endedAt,omitempty"`
}

type ExplorerJobList struct {
	Items []ExplorerJob `json:"items" nullable:"false" doc:"The newest first: those that run, and those of the last day"`
}

func (s *Service) registerJobs(api huma.API) {
	huma.Register(api, core.Operation("start-explorer-job", http.MethodPost, "/explorer/jobs", tag, "Copy, move, delete, count or pack files on a device", http.StatusAccepted), s.start)
	huma.Register(api, core.Operation("list-explorer-jobs", http.MethodGet, "/explorer/jobs", tag, "List what a device does with its files", http.StatusOK), s.jobs)
	huma.Register(api, core.Operation("answer-explorer-job", http.MethodPost, "/explorer/jobs/{jobId}/answers", tag, "Say what happens with a name that is taken", http.StatusOK), s.answer)
	huma.Register(api, core.Operation("undo-explorer-job", http.MethodPost, "/explorer/jobs/{jobId}/undo", tag, "Bring back what a job changed, as a new job", http.StatusAccepted), s.undo)
	huma.Register(api, core.Operation("retry-explorer-job", http.MethodPost, "/explorer/jobs/{jobId}/retry", tag, "Let a job that failed bring what is missing. It keeps its id", http.StatusAccepted), s.retry)
	huma.Register(api, core.Operation("stop-explorer-job", http.MethodDelete, "/explorer/jobs/{jobId}", tag, "Stop a job. What is whole stays, a half file goes away", http.StatusNoContent), s.stop)
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodExplorerJobChanged: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var changed nodelink.ExplorerJobChanged
			if json.Unmarshal(body, &changed) != nil || changed.ID == "" || len(changed.ID) > longestJobID {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the job is not valid")
			}
			isNews := changed.Ended != nil
			if isNews && !isMessage(*changed.Ended) {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the end of the job is not valid")
			}
			s.dependencies.Events.Publish(events.ExplorerJobUpdated, events.ExplorerJobData{DeviceID: nodeID, JobID: changed.ID, IsNews: isNews})
			if !isNews {
				return struct{}{}, nil
			}
			return struct{}{}, s.tellEnded(ctx, nodeID, changed.ID, *changed.Ended)
		},
		nodelink.MethodExplorerThere: s.visitFor(nodeID),
		nodelink.MethodExplorerMeet:  s.introduce(nodeID),
		nodelink.MethodExplorerRelay: s.relay(nodeID),
	}
}

func (s *Service) start(ctx context.Context, input *ExplorerNewJobInput) (*core.Output[ExplorerJob], error) {
	wanted := nodelink.ExplorerNewJob{Key: input.IdempotencyKey, Kind: input.Body.Kind, Name: input.Body.Name, WhenThere: input.Body.WhenThere}
	for _, item := range input.Body.Items {
		spot, err := spotOf(item.PlaceID, item.Path, "body.items")
		if err != nil {
			return nil, err
		}
		wanted.Items = append(wanted.Items, spot)
	}
	if (len(wanted.Items) > 0) == (input.Body.AllIn != nil) {
		return nil, huma.Error422UnprocessableEntity("name the files, or a whole folder", &huma.ErrorDetail{Location: "body.items", Message: "expected either items or allIn"})
	}
	if all := input.Body.AllIn; all != nil {
		spot, err := spotOf(all.PlaceID, all.Path, "body.allIn.path")
		if err != nil {
			return nil, err
		}
		if index := slices.IndexFunc(all.Except, func(name string) bool { return !nodelink.IsExplorerName(name) }); index >= 0 {
			return nil, badName(fmt.Sprintf("body.allIn.except[%d]", index), "expected a name without a slash")
		}
		wanted.AllIn = &nodelink.ExplorerWholeFolder{ExplorerSpot: spot, Hidden: all.Hidden, Search: all.Search, Except: all.Except, Mark: all.Mark}
	}
	needsFolder := input.Body.Kind == "copy" || input.Body.Kind == "move" || input.Body.Kind == "zip" || input.Body.Kind == "unzip"
	if needsFolder != (input.Body.To != nil) {
		return nil, huma.Error422UnprocessableEntity("this work needs a folder, or takes none", &huma.ErrorDetail{Location: "body.to", Message: "expected only for copy, move, zip and unzip"})
	}
	if to := input.Body.To; to != nil {
		spot, err := to.forNode("body.to.path")
		if err != nil {
			return nil, err
		}
		wanted.To = &spot
	}
	if to := input.Body.To; to != nil && to.DeviceID != input.Body.DeviceID {
		return s.startAcross(ctx, input.Body.DeviceID, to.DeviceID, wanted)
	}
	if input.Body.Kind == "zip" && !nodelink.IsExplorerName(input.Body.Name) {
		return nil, badName("body.name", "expected a name without a slash")
	}
	if input.Body.Kind != "measure" {
		if err := s.needPhoneToChange(ctx, input.Body.DeviceID, placesOf(wanted)...); err != nil {
			return nil, err
		}
	}
	return s.work(ctx, input.Body.DeviceID, nodelink.MethodExplorerStart+"."+input.Body.Kind, nodelink.MethodExplorerStart, wanted)
}

func (s *Service) work(ctx context.Context, deviceID, action, method string, parameters any) (*core.Output[ExplorerJob], error) {
	var job nodelink.ExplorerJob
	if err := s.change(ctx, deviceID, action, method, parameters, &job); err != nil {
		return nil, err
	}
	return &core.Output[ExplorerJob]{Body: jobFrom(deviceID, job)}, nil
}

func (s *Service) jobs(ctx context.Context, input *HostInput) (*core.Output[ExplorerJobList], error) {
	var answer nodelink.ExplorerJobs
	if err := s.ask(ctx, input.DeviceID, nodelink.MethodExplorerJobs, nil, &answer); err != nil {
		return nil, err
	}
	list := ExplorerJobList{Items: make([]ExplorerJob, 0, len(answer.Items))}
	for _, job := range answer.Items {
		list.Items = append(list.Items, jobFrom(input.DeviceID, job))
	}
	return &core.Output[ExplorerJobList]{Body: list}, nil
}

func (s *Service) answer(ctx context.Context, input *ExplorerJobAnswerInput) (*core.Output[ExplorerJob], error) {
	if input.Body.WhenThere != "skip" {
		if err := s.needPhoneToChange(ctx, input.DeviceID); err != nil {
			return nil, err
		}
		if err := s.needPhoneWhereItGoes(ctx, input.DeviceID, input.JobID); err != nil {
			return nil, err
		}
	}
	return s.work(ctx, input.DeviceID, nodelink.MethodExplorerAnswer, nodelink.MethodExplorerAnswer, nodelink.ExplorerAnswer{ID: input.JobID, WhenThere: input.Body.WhenThere, ForAll: input.Body.ForAll})
}

func (s *Service) undo(ctx context.Context, input *JobInput) (*core.Output[ExplorerJob], error) {
	if err := s.needPhoneToChange(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	return s.work(ctx, input.DeviceID, nodelink.MethodExplorerUndo, nodelink.MethodExplorerUndo, nodelink.ExplorerJobID{ID: input.JobID})
}

func (s *Service) retry(ctx context.Context, input *JobInput) (*core.Output[ExplorerJob], error) {
	if err := s.needPhoneToChange(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if err := s.needPhoneWhereItGoes(ctx, input.DeviceID, input.JobID); err != nil {
		return nil, err
	}
	return s.work(ctx, input.DeviceID, nodelink.MethodExplorerRetry, nodelink.MethodExplorerRetry, nodelink.ExplorerJobID{ID: input.JobID})
}

func (s *Service) stop(ctx context.Context, input *JobInput) (*core.Empty, error) {
	return nil, s.change(ctx, input.DeviceID, nodelink.MethodExplorerStop, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: input.JobID}, nil)
}

func jobFrom(deviceID string, told nodelink.ExplorerJob) ExplorerJob {
	job := ExplorerJob{
		ID: told.ID, DeviceID: deviceID, ToDeviceID: told.ToDeviceID, IsAway: told.IsAway, Kind: told.Kind, State: told.State, Names: told.Names, ItemCount: told.ItemCount,
		DoneFiles: told.DoneFiles, DoneBytes: told.DoneBytes, Files: told.Files, Bytes: told.Bytes, Current: told.Current,
		Problems: make([]ExplorerProblem, 0, len(told.Problems)), ProblemCount: told.ProblemCount, CanUndo: told.CanUndo, CanRetry: told.CanRetry, Undoes: told.Undoes,
		StartedAt: told.StartedAt, EndedAt: told.EndedAt,
	}
	if job.Names == nil {
		job.Names = []string{}
	}
	if asked := told.Question; asked != nil {
		job.Question = &ExplorerQuestion{Name: asked.Name, Here: ExplorerEntry(asked.Here), There: ExplorerEntry(asked.There)}
	}
	for _, problem := range told.Problems {
		job.Problems = append(job.Problems, ExplorerProblem{Path: problem.Path, Code: shortCode(problem.Code), Reason: problem.Reason})
	}
	return job
}
