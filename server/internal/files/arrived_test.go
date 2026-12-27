package files

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

func arrivals(t *testing.T) (*Service, *coretest.Push) {
	t.Helper()
	pushed := &coretest.Push{}
	return New(core.Dependencies{Push: pushed, Devices: &coretest.Devices{}, Logger: slog.New(slog.DiscardHandler)}), pushed
}

func complete(service *Service, deviceID string, number int) store.File {
	file := store.File{ID: uuid.New(), DeviceID: deviceID, Name: fmt.Sprintf("%d.jpg", number)}
	service.tellAbout(context.Background(), identity.Caller{DeviceID: deviceID, DeviceName: deviceID + ".example.ts.net"}, file)
	return file
}

func TestManyFilesRingOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, pushed := arrivals(t)
		first := complete(service, "pixel", 1)
		if sent := pushed.Sent(); len(sent) != 1 || sent[0].Quiet || sent[0].Title.String() != "New file from pixel" || sent[0].Data["fileId"] != first.ID.String() {
			t.Fatalf("the first file is told with %+v", sent)
		}
		for number := 2; number <= 200; number++ {
			until.StillAfter(500 * time.Millisecond)
			complete(service, "pixel", number)
		}
		complete(service, "laptop", 1)
		until.StillAfter(settleFiles)

		sent := pushed.Sent()
		if len(sent) != 4 {
			t.Fatalf("200 files of one device and one of another gave %d messages", len(sent))
		}
		last := sent[3]
		if last.Title.String() != "200 new files from pixel" || last.Body.String() != "1.jpg, 2.jpg, 3.jpg and 197 more" || last.Data["fileId"] != "" || !last.Quiet {
			t.Errorf("the last message is %+v", last)
		}
		if sent[0].Key != last.Key || sent[1].Key != last.Key || sent[2].Key == last.Key || last.ExcludeDeviceID != "pixel" {
			t.Errorf("the messages do not replace each other: %+v", sent)
		}
	})
}

func TestAMessageNamesTheFilesThatItShows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, pushed := arrivals(t)
		first, second := complete(service, "pixel", 1), complete(service, "pixel", 2)
		until.StillAfter(settleFiles)
		if shows := pushed.Sent()[1].Shows; !slices.Equal(shows, []string{"file:" + first.ID.String(), "file:" + second.ID.String()}) {
			t.Fatalf("the message shows %v", shows)
		}
		for number := range mostItems {
			complete(service, "pixel", number)
		}
		service.arrived.End()
		sent := pushed.Sent()
		if last := sent[len(sent)-1]; last.Shows != nil {
			t.Fatalf("a message about too many files names %d of them", len(last.Shows))
		}
	})
}

func TestAFileAfterALongPauseRingsAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, pushed := arrivals(t)
		complete(service, "pixel", 1)
		until.StillAfter(filesPace.Keep + time.Second)
		complete(service, "pixel", 2)
		if sent := pushed.Sent(); len(sent) != 2 || sent[1].Body.String() != "2.jpg" || sent[1].Quiet {
			t.Fatalf("messages = %+v", sent)
		}
	})
}

func TestFilesAreToldWhenTheHubStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, pushed := arrivals(t)
		complete(service, "pixel", 1)
		complete(service, "pixel", 2)
		service.arrived.End()
		if sent := pushed.Sent(); len(sent) != 2 || sent[1].Title.String() != "2 new files from pixel" || sent[1].Body.String() != "1.jpg, 2.jpg" {
			t.Fatalf("messages = %+v", sent)
		}
	})
}
