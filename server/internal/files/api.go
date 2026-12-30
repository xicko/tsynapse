package files

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/lockedpage"
)

const (
	tag       = "files"
	chunkType = "application/offset+octet-stream"
	maxChunk  = 64 << 20
)

type File struct {
	ID        string     `json:"id" format:"uuid"`
	DeviceID  string     `json:"deviceId"`
	Name      string     `json:"name"`
	MediaType string     `json:"mediaType"`
	SizeBytes int64      `json:"sizeBytes"`
	SHA256    string     `json:"sha256" doc:"Lowercase hex"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`

	RecipientID     *string    `json:"recipientId,omitempty" doc:"The computer or phone that the file is for. Absent when it is for every device"`
	DeliveredAt     *time.Time `json:"deliveredAt,omitempty" doc:"When that device had it"`
	DeliveryProblem *string    `json:"deliveryProblem,omitempty" doc:"Why that device could not take it the last time. It tries again" translate:"yes"`

	GroupID *string `json:"groupId,omitempty" format:"uuid" doc:"The group that the file was sent in"`
	Folder  string  `json:"folder,omitempty" doc:"The folder of the file inside its group, its parts split by a slash"`

	ProjectName string `json:"projectName,omitempty" doc:"The project of the agent that made it. Absent when no agent did"`

	IsPage       bool   `json:"isPage,omitempty" doc:"Whether the hub shows it as a page: an HTML file with text, of at most 16 MB. Its scripts run, and it reaches nothing"`
	ViewType     string `json:"viewType,omitempty" doc:"The type with which the hub sends the file to look at it. Absent when it can only be downloaded"`
	HasThumbnail bool   `json:"hasThumbnail,omitempty" doc:"Whether there is a small picture of it"`
}

type WaitingFile struct {
	File
	GroupKey   string `json:"groupKey,omitempty" doc:"The same for all files of the sender in one group, whichever way they come"`
	GroupName  string `json:"groupName,omitempty"`
	GroupCount int32  `json:"groupCount,omitempty" doc:"How many files the group has"`

	Offer *OfferSource `json:"offer,omitempty" doc:"Where the sender keeps the file ready. The hub does not have it then"`
}

type OfferSource struct {
	URL      string `json:"url" format:"uri" doc:"Where the sender listens. It answers get-file-content for this one file at the same path as the hub"`
	FetchKey string `json:"fetchKey" doc:"Sent to the sender as the bearer token. Works only for this file and from the device that it is for"`
	ProofKey string `json:"proofKey" doc:"The sender proves itself with it in the Upload-Receiver header. Take no content before that"`
}

type FileOffer struct {
	ID       string  `json:"id" format:"uuid" doc:"The file has this id for its recipient, and also on the hub when it goes that way after all"`
	State    string  `json:"state" enum:"open,closed,taken" doc:"Taken when the recipient has the file"`
	Problem  *string `json:"problem,omitempty" doc:"Why the recipient could not take it. The offer is closed then" translate:"yes"`
	FetchKey string  `json:"fetchKey,omitempty" doc:"Give the content only to a request of the recipient with this bearer token. Present while the offer is open"`
	ProofKey string  `json:"proofKey,omitempty" doc:"Prove yourself with it in the Upload-Receiver header of each answer. Present while the offer is open"`

	RecipientAddress string `json:"recipientAddress,omitempty" doc:"The address of the recipient on the tailnet. A sender that cannot ask Tailscale who calls answers no other address. Present while the offer is open"`
}

type OfferedFile struct {
	ID     string       `json:"id" format:"uuid"`
	State  string       `json:"state" enum:"open,closed,taken" doc:"Closed when the sender withdrew it, was silent for five minutes, or gave the file to the hub"`
	Source *OfferSource `json:"source,omitempty"`
}

type FileGroup struct {
	ID          string     `json:"id" format:"uuid"`
	Name        string     `json:"name"`
	DeviceID    string     `json:"deviceId" doc:"The device that sent it"`
	RecipientID *string    `json:"recipientId,omitempty" doc:"The computer or phone that the files are for. Absent when they are for every device"`
	Count       int64      `json:"count" doc:"How many files it has, with those that are still on their way to the hub"`
	Arrived     int64      `json:"arrived" doc:"How many of them the hub has"`
	Delivered   int64      `json:"delivered" doc:"How many of them the recipient has"`
	SizeBytes   int64      `json:"sizeBytes" doc:"The size of the files that the hub has"`
	CreatedAt   time.Time  `json:"createdAt"`
	ArrivedAt   time.Time  `json:"arrivedAt" doc:"When the last of the files that the hub has arrived there"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty" doc:"When the first of its files is deleted"`
	Previews    []string   `json:"previews" nullable:"false" doc:"Up to four files of it that have a thumbnail"`
}

type GroupMembership struct {
	Key    string `json:"key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one group. All files with the same key, sent by the same device, are in one group"`
	Name   string `json:"name" minLength:"1" maxLength:"255" doc:"The same for every file of the group"`
	Count  int32  `json:"count" minimum:"1" maximum:"500" doc:"How many files the group has when it is complete. The same for every file of the group"`
	Folder string `json:"folder,omitempty" maxLength:"1024" doc:"Where the file is inside the group: names split by a slash. Absent at the top"`
}

type Upload struct {
	ID            string    `json:"id" format:"uuid" doc:"The file keeps this id once complete"`
	SizeBytes     int64     `json:"sizeBytes"`
	ReceivedBytes int64     `json:"receivedBytes"`
	MaxChunkBytes int64     `json:"maxChunkBytes"`
	ExpiresAt     time.Time `json:"expiresAt" doc:"When an unfinished upload is discarded if nothing more arrives. The hub may discard one that stopped more than a day ago earlier when it needs the space"`
}

type FileSpace struct {
	UsedBytes      int64 `json:"usedBytes" doc:"Used by stored files"`
	FreeBytes      int64 `json:"freeBytes" doc:"Free on the hub's disk"`
	AvailableBytes int64 `json:"availableBytes" doc:"Left for new uploads, without the hub's reserve and what unfinished uploads still need. Includes what the hub takes back for them from uploads that stopped more than a day ago"`
	TotalBytes     int64 `json:"totalBytes"`

	UnfinishedBytes    int64 `json:"unfinishedBytes,omitempty" doc:"Used by what arrived of unfinished uploads"`
	UndeliveredSeconds int64 `json:"undeliveredSeconds,omitempty" doc:"How long a file for one device waits for it at least before it is deleted. An older hub does not say it and counts keepSeconds from the last byte"`
}

type FileArrival struct {
	ID          string    `json:"id" format:"uuid"`
	SenderID    string    `json:"senderId"`
	RecipientID string    `json:"recipientId" doc:"The computer or phone that has the file"`
	Name        string    `json:"name" doc:"The name that the sender gave the file"`
	SizeBytes   int64     `json:"sizeBytes"`
	Way         string    `json:"way" enum:"direct,hub" doc:"Whether the file went straight to the computer or through the hub"`
	ArrivedAt   time.Time `json:"arrivedAt"`

	Group *ArrivedGroup `json:"group,omitempty" doc:"The group that the file was sent in"`
}

type ArrivedGroup struct {
	Key     string `json:"key" doc:"The same for all files of the sender in one group"`
	Name    string `json:"name"`
	Count   int32  `json:"count" doc:"How many files the group has"`
	Arrived int64  `json:"arrived" doc:"How many of them this device received"`
}

type ListInput struct {
	core.PageInput
	Search  string `query:"search" maxLength:"200"`
	GroupID string `query:"groupId" format:"uuid" doc:"Only the files of this group"`
}

type PathInput struct {
	FileID string `path:"fileId" format:"uuid"`
}

type ReportDeliveryInput struct {
	PathInput
	Body struct {
		Problem string `json:"problem,omitempty" maxLength:"300" doc:"Why the device could not take the file, if it could not. It is shown to the owner. Without it the device has the file"`
	}
}

type CreateUploadInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one upload. The same request sent again with it answers with that upload instead of starting a second one"`
	Body           struct {
		Name        string     `json:"name" minLength:"1" maxLength:"255"`
		MediaType   string     `json:"mediaType,omitempty" maxLength:"255" default:"application/octet-stream"`
		SizeBytes   int64      `json:"sizeBytes" minimum:"0" maximum:"68719476736"`
		SHA256      string     `json:"sha256,omitempty" pattern:"^[0-9a-f]{64}$" doc:"Checked when the upload completes"`
		ExpiresAt   *time.Time `json:"expiresAt,omitempty" doc:"When the file is deleted, finished or not"`
		RecipientID string     `json:"recipientId,omitempty" maxLength:"255" doc:"The device that takes the file from the hub as soon as it can: a computer with the capability files, or a phone whose facts say receivesFiles"`
		KeepSeconds int64      `json:"keepSeconds,omitempty" minimum:"1" maximum:"315360000" doc:"How long the finished file is kept, counted from its last byte. With a recipient the time starts when that device has the file, and until then the file is kept for at least undeliveredSeconds. Not together with expiresAt"`

		Group *GroupMembership `json:"group,omitempty" doc:"The files that are sent together with this one"`
	}
}

type UploadPathInput struct {
	UploadID string `path:"uploadId" format:"uuid"`
}

type IntroduceInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one upload. The same request sent again with it continues that upload. Use the same key for the upload to the hub if the direct one fails, so that the computer never stores the file twice"`
	Body           struct {
		RecipientID string `json:"recipientId" minLength:"1" maxLength:"255" doc:"The computer that shall receive the file"`
		Name        string `json:"name" minLength:"1" maxLength:"255"`
		SizeBytes   int64  `json:"sizeBytes" minimum:"1" maximum:"68719476736"`
		SHA256      string `json:"sha256" pattern:"^[0-9a-f]{64}$" doc:"Checked when the upload completes"`

		Group *GroupMembership `json:"group,omitempty" doc:"The files that are sent together with this one. The computer puts them into one folder"`
		Shelf *ShelfPlace      `json:"shelf,omitempty" doc:"For a picture or a video that a phone sends by itself. The computer puts it into a folder for its kind, the device and the month, and tells nobody. When the same file is there already, nothing has to be sent. Not together with a group"`
	}
}

type OfferInput struct {
	IdempotencyKey string `header:"Idempotency-Key" required:"true" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one file and one recipient. The same request sent again with it goes on with that offer. Use the same key for the upload to the hub if the file goes that way, so that the recipient goes on at its last byte"`
	Body           struct {
		RecipientID string `json:"recipientId" minLength:"1" maxLength:"255" doc:"The phone that shall get the file. Its facts say fetchesStraight"`
		Name        string `json:"name" minLength:"1" maxLength:"255"`
		MediaType   string `json:"mediaType,omitempty" maxLength:"255" default:"application/octet-stream"`
		SizeBytes   int64  `json:"sizeBytes" minimum:"1" maximum:"68719476736"`
		SHA256      string `json:"sha256" pattern:"^[0-9a-f]{64}$" doc:"The recipient checks it before it keeps the file"`
		Port        int32  `json:"port" minimum:"1" maximum:"65535" doc:"Where the caller listens on its Tailscale address. The hub knows the address by itself"`

		Group *GroupMembership `json:"group,omitempty" doc:"The files that are sent together with this one"`
	}
}

type OfferPathInput struct {
	OfferID string `path:"offerId" format:"uuid"`
}

type ListWaitingInput struct {
	core.PageInput
	Offered bool `query:"offered" doc:"Also list the files that a sender keeps ready for the calling device. They have an offer"`
}

type ShelfPlace struct {
	Kind    string    `json:"kind" enum:"screenshot,camera"`
	Folder  string    `json:"folder,omitempty" maxLength:"255" doc:"Only for camera: the folder in the one for received files, with / between names. The computer adds the year and the month. Without it, the folder is Photos and the name of the device"`
	TakenAt time.Time `json:"takenAt" doc:"The file on the computer keeps this time"`
}

type Introduction struct {
	ComputerURL string    `json:"computerUrl" format:"uri" doc:"Where the computer listens. It answers get-upload, append-upload and cancel-upload at the same paths as the hub"`
	UploadID    string    `json:"uploadId" format:"uuid"`
	SenderKey   string    `json:"senderKey" doc:"Sent to the computer as the bearer token. Works only for this file and from the device that asked for it"`
	ReceiverKey string    `json:"receiverKey" doc:"The computer proves itself with it in the Upload-Receiver header. Send no content before that"`
	ExpiresAt   time.Time `json:"expiresAt" doc:"When the computer forgets the introduction if it is not used"`
	Shelved     bool      `json:"shelved,omitempty" doc:"True when the computer puts the file on its shelf. Missing when a shelf was asked for and the computer does not know it: send nothing then, because it would announce the file like any other"`
}

type AppendInput struct {
	UploadPathInput
	Offset int64 `header:"Upload-Offset" required:"true" minimum:"0" doc:"Must equal the bytes received so far"`
	chunk  *incoming
}

func (i *AppendInput) Resolve(ctx huma.Context) []error {
	i.chunk = incomingFrom(ctx)
	i.chunk.hurryRest()
	return nil
}

type AppendOutput struct {
	Offset int64  `header:"Upload-Offset"`
	State  string `header:"Upload-Status" enum:"incomplete,complete"`
}

type ContentInput struct {
	PathInput
	Range   string `header:"Range" doc:"One byte range"`
	IfRange string `header:"If-Range" doc:"Send the range only if this is still the ETag, otherwise the whole file"`
}

type ViewInput struct {
	ContentInput
	IfNoneMatch string `header:"If-None-Match" doc:"Send nothing if this is still the ETag"`
}

type PageInput struct {
	PathInput
	lockedpage.Input
}

type ThumbnailInput struct {
	PathInput
	RawBody []byte `contentType:"image/jpeg"`
}

type ThumbnailOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Options      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-files", http.MethodGet, "/files", tag, "List files, newest first", http.StatusOK), s.listFiles)
	huma.Register(api, core.Operation("get-file", http.MethodGet, "/files/{fileId}", tag, "Read a file's details", http.StatusOK), s.getFile)
	huma.Register(api, core.Operation("delete-file", http.MethodDelete, "/files/{fileId}", tag, "Delete a file", http.StatusNoContent), s.deleteFile)
	huma.Register(api, contentOperation(), s.getFileContent)
	huma.Register(api, viewOperation(), s.getFileView)
	huma.Register(api, pageOperation("view-file-page", "/files/{fileId}/page/view", "Show an HTML file in a locked frame"), s.viewPage)
	huma.Register(api, pageOperation("get-file-page-document", "/files/{fileId}/page/document", "Get the HTML file for that frame"), s.getPageDocument)
	huma.Register(api, thumbnailOperation(), s.getThumbnail)
	huma.Register(api, newThumbnailOperation(), s.putThumbnail)
	huma.Register(api, core.Operation("list-file-entries", http.MethodGet, "/file-entries", tag, "List files, and groups of files that were sent together as one entry each", http.StatusOK), s.listFileEntries)
	huma.Register(api, core.Operation("get-file-group", http.MethodGet, "/file-groups/{groupId}", tag, "Read the details of a group of files", http.StatusOK), s.getFileGroup)
	huma.Register(api, core.ServedUntil("2027-06-30", core.Operation("delete-file-group", http.MethodDelete, "/file-groups/{groupId}", tag, "Delete a group with all its files. The hub refuses files that still come for it. Newer apps use POST /file-deletions", http.StatusNoContent)), s.deleteFileGroup)
	huma.Register(api, zipOperation(), s.getFileGroupContent)
	huma.Register(api, core.Operation("delete-files", http.MethodPost, "/file-deletions", tag, "Delete several files and groups at once, all of them or none", http.StatusNoContent), s.deleteTogether)
	huma.Register(api, core.Operation("get-file-space", http.MethodGet, "/file-space", tag, "Read how much space is left", http.StatusOK), s.getFileSpace)
	huma.Register(api, core.Operation("list-waiting-files", http.MethodGet, "/waiting-files", tag, "List the files that wait for the calling device, oldest first", http.StatusOK), s.listWaitingFiles)
	huma.Register(api, core.Operation("offer-file", http.MethodPost, "/file-offers", tag, "Keep a file ready for a phone that fetches it straight from the caller", http.StatusOK), s.offerFile)
	huma.Register(api, core.Operation("get-file-offer", http.MethodGet, "/file-offers/{offerId}", tag, "Read where a file for the calling device is kept ready now", http.StatusOK), s.getOffer)
	huma.Register(api, core.Operation("renew-file-offer", http.MethodPost, "/file-offers/{offerId}/renewals", tag, "Keep an offer of the caller open for five more minutes, and hear what became of it", http.StatusOK), s.renewOffer)
	huma.Register(api, core.Operation("withdraw-file-offer", http.MethodDelete, "/file-offers/{offerId}", tag, "Withdraw an offer of the caller", http.StatusNoContent), s.withdrawOffer)
	huma.Register(api, core.Operation("report-delivery", http.MethodPut, "/files/{fileId}/delivery", tag, "Report that the calling device has a file that is for it, or why it could not take it", http.StatusNoContent), s.putDelivery)
	huma.Register(api, core.Operation("list-file-arrivals", http.MethodGet, "/file-arrivals", tag, "List the files that devices received in the last 30 days, newest first", http.StatusOK), s.listArrivals)
	huma.Register(api, core.Operation("clear-file-arrivals", http.MethodDelete, "/file-arrivals", tag, "Forget which files devices received", http.StatusNoContent), s.clearArrivals)
	huma.Register(api, core.Operation("create-upload", http.MethodPost, "/uploads", tag, "Start a resumable upload", http.StatusCreated), s.createUpload)
	huma.Register(api, core.Operation("introduce-upload", http.MethodPost, "/upload-introductions", tag, "Ask a computer to take a file straight from the caller", http.StatusOK), s.introduceUpload)
	huma.Register(api, core.Operation("get-upload", http.MethodGet, "/uploads/{uploadId}", tag, "Read how far an upload got", http.StatusOK), s.getUpload)
	huma.Register(api, appendOperation(), s.appendUpload)
	huma.Register(api, core.Operation("cancel-upload", http.MethodDelete, "/uploads/{uploadId}", tag, "Discard an unfinished upload", http.StatusNoContent), s.cancelUpload)
}

func contentOperation() huma.Operation {
	operation := core.Operation("get-file-content", http.MethodGet, "/files/{fileId}/content", tag, "Download a file", http.StatusOK)
	operation.Responses = map[string]*huma.Response{
		"200": binaryResponse("The whole file"),
		"206": binaryResponse("The requested range"),
	}
	return operation
}

func zipOperation() huma.Operation {
	operation := core.Operation("get-file-group-content", http.MethodGet, "/file-groups/{groupId}/content", tag, "Download a group of files as a zip", http.StatusOK)
	operation.Description = "The hub writes the zip while it sends it, without compression. A download that was interrupted cannot go on, it starts again. If a file disappears meanwhile, the answer ends before the announced length."
	operation.Responses = map[string]*huma.Response{
		"200": {Description: "The files in their folders", Content: binaryContent(zipType)},
	}
	return operation
}

func viewOperation() huma.Operation {
	operation := core.Operation("get-file-view", http.MethodGet, "/files/{fileId}/view", tag, "Look at a picture, a video, a sound, a PDF or a text without downloading it", http.StatusOK)
	operation.Description = "The hub finds the type in the content. HTML and SVG come as plain text, and an HTML file has a view as a page of its own, and every other kind of file is refused with 415."
	operation.Responses = map[string]*huma.Response{
		"200": binaryResponse("The whole file, with its own type"),
		"206": binaryResponse("The requested range"),
		"304": {Description: "The file is still the same"},
	}
	return operation
}

func pageOperation(id, path, summary string) huma.Operation {
	return lockedpage.Describe(core.Operation(id, http.MethodGet, path, tag, summary, http.StatusOK))
}

func thumbnailOperation() huma.Operation {
	operation := core.Operation("get-file-thumbnail", http.MethodGet, "/files/{fileId}/thumbnail", tag, "Get the small picture of a file", http.StatusOK)
	operation.Responses = map[string]*huma.Response{
		"200": {Description: "A JPEG picture", Content: binaryContent(thumbnailType)},
	}
	return operation
}

func newThumbnailOperation() huma.Operation {
	operation := core.Operation("put-file-thumbnail", http.MethodPut, "/files/{fileId}/thumbnail", tag, "Add a small picture of a file that the calling device sends, before its last chunk", http.StatusNoContent)
	operation.Description = "A JPEG picture with at most 512 pixels on each side. The hub makes one itself for JPEG, PNG, GIF and WebP, so only other pictures and videos need it."
	operation.MaxBodyBytes = thumbnailLimit
	return operation
}

func binaryResponse(description string) *huma.Response {
	return &huma.Response{Description: description, Content: binaryContent("application/octet-stream")}
}

func appendOperation() huma.Operation {
	operation := core.Operation("append-upload", http.MethodPatch, "/uploads/{uploadId}", tag, "Append a chunk to an upload", http.StatusNoContent)
	operation.RequestBody = &huma.RequestBody{Required: true, Content: binaryContent(chunkType)}
	return operation
}

func binaryContent(mediaType string) map[string]*huma.MediaType {
	return map[string]*huma.MediaType{
		mediaType: {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
	}
}
