package backups

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "backups"

type BackupState struct {
	Enabled      bool           `json:"enabled" doc:"Whether the hub saves its data every night"`
	Hour         int            `json:"hour" doc:"The hour of the day at which it does so, in timeZone"`
	TimeZone     string         `json:"timeZone" doc:"An IANA time zone, UTC until somebody chose an hour"`
	Kept         int            `json:"kept" doc:"How many backups stay"`
	Running      bool           `json:"running"`
	Last         *LastBackup    `json:"last,omitempty" doc:"The newest backup that was checked, absent if there is none"`
	Problem      *BackupProblem `json:"problem,omitempty" doc:"Why the last try did not work"`
	NextAt       *time.Time     `json:"nextAt,omitempty"`
	LostFiles    int64          `json:"lostFiles" doc:"Files on the hub whose content is missing or damaged, so the last backup does not have them"`
	DamagedFiles int64          `json:"damagedFiles" doc:"Saved files that turned out to be damaged in the last week"`
}

type LastBackup struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	SizeBytes int64     `json:"sizeBytes" doc:"The size of the saved database, without the files"`
}

type BackupProblem struct {
	At     time.Time `json:"at"`
	Reason string    `json:"reason"`
}

type UpdateBackupSettingsInput struct {
	Body struct {
		Enabled  *bool   `json:"enabled,omitempty"`
		Hour     *int16  `json:"hour,omitempty" minimum:"0" maximum:"23"`
		TimeZone *string `json:"timeZone,omitempty" minLength:"1" maxLength:"100" doc:"An IANA time zone, such as Europe/Berlin"`
		Kept     *int16  `json:"kept,omitempty" minimum:"2" maximum:"60"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-backup-state", http.MethodGet, "/backup-state", tag, "Read when the hub saved its data and how it does so", http.StatusOK), s.get)
	huma.Register(api, core.Operation("update-backup-settings", http.MethodPatch, "/backup-settings", tag, "Change when the hub saves its data", http.StatusOK), s.update)
	huma.Register(api, core.Operation("create-backup", http.MethodPost, "/backups", tag, "Save the data of the hub now", http.StatusAccepted), s.start)
}

func (s *Service) get(ctx context.Context, _ *core.Empty) (*core.Output[BackupState], error) {
	state, err := s.state(ctx)
	return &core.Output[BackupState]{Body: state}, err
}

func (s *Service) update(ctx context.Context, input *UpdateBackupSettingsInput) (*core.Output[BackupState], error) {
	if err := s.change(ctx, input); err != nil {
		return nil, err
	}
	return s.get(ctx, nil)
}

func (s *Service) start(ctx context.Context, _ *core.Empty) (*core.Output[BackupState], error) {
	s.ask()
	return s.get(ctx, nil)
}
