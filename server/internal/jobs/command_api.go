package jobs

import "time"

type JobCommand struct {
	NodeID    string `json:"nodeId" minLength:"1" maxLength:"64" doc:"The computer that runs it. It needs trust in terminal"`
	Folder    string `json:"folder,omitempty" maxLength:"1000" doc:"Where it runs. Without it, in the home folder"`
	Line      string `json:"line" minLength:"1" maxLength:"4000" doc:"What sh runs, or PowerShell on Windows. It ends after 6 hours at the latest"`
	Icon      string `json:"icon,omitempty" enum:"play,power,restart,stop,server,database,globe,backup,download,upload,update,clean,light,music,lock,build"`
	Wake      bool   `json:"wake,omitempty" doc:"Wake the computer first when it is off or asleep, once for each run. Only a computer of the one who allowed the command, and only while waking is on in the settings"`
	WaitHours int32  `json:"waitHours,omitempty" minimum:"1" maximum:"168" doc:"How long a run waits for its computer when that is away and could not be woken. It then runs once when the computer is back. Without it, the run fails at once"`
	AsksFirst bool   `json:"asksFirst,omitempty" doc:"Ask before a press runs it, for a command that ends or deletes something. A schedule does not ask, but a run that waited for its computer does"`
}

type AllowJobInput struct {
	PathInput
	Body struct {
		UpdatedAt time.Time `json:"updatedAt" doc:"The one of the job that was read. When the job was changed since, nothing is allowed"`
	}
}

type RunJobInput struct {
	PathInput
	Body *RunJobBody `required:"false"`
}

type RunJobBody struct {
	Confirmed bool  `json:"confirmed,omitempty" doc:"The yes of a person, which a command with asksFirst needs"`
	WaitHours int32 `json:"waitHours,omitempty" minimum:"1" maximum:"168" doc:"For a command, how long this one run waits for its computer. Without it, as long as the command says"`
}

func (i *RunJobInput) cause() cause {
	why := cause{trigger: triggerManual}
	if i.Body != nil {
		why.confirmed, why.waitHours = i.Body.Confirmed, i.Body.WaitHours
	}
	return why
}

type OutputInput struct {
	PathInput
	RunID string `path:"runId" format:"uuid"`
}

type JobOutput struct {
	Text    string `json:"text" doc:"While the command runs, what it printed so far"`
	LeftOut int64  `json:"leftOut,omitempty" doc:"How many bytes came before this text and are not kept"`
}
