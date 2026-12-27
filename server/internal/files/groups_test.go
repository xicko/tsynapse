package files

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func membership(key, name string, count int, folder string) map[string]any {
	group := map[string]any{"key": key, "name": name, "count": count}
	if folder != "" {
		group["folder"] = folder
	}
	return group
}

func (h *harness) storeIn(group map[string]any, name string, content []byte) File {
	h.t.Helper()
	upload := h.create(map[string]any{"name": name, "sizeBytes": len(content), "group": group})
	if len(content) > 0 {
		h.wantAppended(h.append(upload.ID, 0, content), int64(len(content)), "complete")
	}
	return h.file(upload.ID)
}

func (h *harness) group(id string) FileGroup {
	h.t.Helper()
	got := h.get("/file-groups/" + id)
	h.want(got, http.StatusOK)
	return coretest.Decode[FileGroup](h.t, got.body)
}

func (h *harness) entries(query string) core.Page[FileEntry] {
	h.t.Helper()
	got := h.get("/file-entries" + query)
	h.want(got, http.StatusOK)
	return coretest.Decode[core.Page[FileEntry]](h.t, got.body)
}

func namesOf(entries []FileEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Group != nil {
			names = append(names, entry.Group.Name+"/")
		} else {
			names = append(names, entry.File.Name)
		}
	}
	return names
}

func (h *harness) wantEntries(query string, want ...string) {
	h.t.Helper()
	if got := namesOf(h.entries(query).Items); !slices.Equal(got, want) {
		h.t.Fatalf("%q lists %q, want %q", query, got, want)
	}
}

func TestWhatIsSentTogetherIsOneEntry(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store("before.txt", []byte("1"))
	trip := func(folder string) map[string]any { return membership("trip-0001", "Trip", 3, folder) }
	first := h.storeIn(trip(""), "map.txt", []byte("map"))
	h.store("after.txt", []byte("22"))
	second := h.storeIn(trip("day 1/morning"), "harbour.txt", []byte("harbour"))

	h.wantEntries("", "after.txt", "Trip/", "before.txt")
	h.wantEntries("?search=trip", "Trip/")
	h.wantEntries("?search=HARB", "Trip/")
	h.wantEntries("?search=nothing")
	h.wantEntries("?order=size", "Trip/", "after.txt", "before.txt")
	h.wantEntries("?order=oldest", "before.txt", "Trip/", "after.txt")
	h.wantEntries("?order=oldest&search=harb", "Trip/")

	if first.GroupID == nil || second.GroupID == nil || *first.GroupID != *second.GroupID || second.Folder != "day 1/morning" || first.Folder != "" {
		t.Fatalf("the files are %+v and %+v", first, second)
	}
	group := h.group(*first.GroupID)
	if group.Count != 3 || group.Arrived != 2 || group.SizeBytes != 10 || group.Name != "Trip" || group.DeviceID != coretest.Caller.DeviceID || group.ExpiresAt != nil {
		t.Fatalf("the group is %+v", group)
	}
	inside := coretest.Decode[core.Page[File]](t, h.get("/files?groupId="+group.ID).body)
	if len(inside.Items) != 2 || inside.Items[0].Name != "harbour.txt" || inside.Items[1].Name != "map.txt" {
		t.Fatalf("the group has %+v", inside.Items)
	}
	if all := coretest.Decode[core.Page[File]](t, h.get("/files").body); len(all.Items) != 4 {
		t.Fatalf("the list for older apps has %d files, want 4", len(all.Items))
	}
}

func TestEntriesComeInPages(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for index := range 4 {
		h.storeIn(membership(fmt.Sprintf("group-%04d", index), fmt.Sprintf("group %d", index), 1, ""), "same", pattern(100, 1))
		h.store(fmt.Sprintf("file %d", index), pattern(100, 1))
	}
	h.store("large", pattern(500, 1))
	for order, first := range map[string]string{"newest": "large", "oldest": "group 0/", "size": "large"} {
		var seen []string
		for cursor := ""; ; {
			page := h.entries("?limit=2&order=" + order + "&cursor=" + cursor)
			seen = append(seen, namesOf(page.Items)...)
			if cursor = page.NextCursor; cursor == "" {
				break
			}
		}
		if len(seen) != 9 || len(slices.Compact(slices.Sorted(slices.Values(seen)))) != 9 || seen[0] != first {
			t.Fatalf("ordered by %s the pages have %q", order, seen)
		}
	}
	h.want(h.get("/file-entries?order=size&cursor="+core.EncodeCursor([16]byte{1})), http.StatusBadRequest)
	h.want(h.get("/file-entries?cursor=nonsense"), http.StatusBadRequest)
}

func TestAGroupHoldsTogether(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	group := membership("trip-0001", "Trip", 2, "")
	first := h.storeIn(group, "a", []byte("a"))
	for name, change := range map[string]map[string]any{
		"another name":      {"group": membership("trip-0001", "Tour", 2, "")},
		"another count":     {"group": membership("trip-0001", "Trip", 3, "")},
		"another recipient": {"group": group, "recipientId": computer},
	} {
		fields := map[string]any{"name": "b", "sizeBytes": 1}
		maps.Copy(fields, change)
		if got := h.propose(fields); got.status != http.StatusConflict {
			t.Errorf("%s: status = %d: %s", name, got.status, got.body)
		}
	}
	for _, folder := range []string{"..", "a/../b", "../a", "/etc", "a//b", "a/", "./a", "a\x00b", strings.Repeat("a", 1025)} {
		if got := h.propose(map[string]any{"name": "b", "sizeBytes": 1, "group": membership("trip-0001", "Trip", 2, folder)}); got.status != http.StatusUnprocessableEntity {
			t.Errorf("the folder %q: status = %d: %s", folder, got.status, got.body)
		}
	}
	if found := h.group(*first.GroupID); found.Arrived != 1 || found.Count != 2 {
		t.Fatalf("the group is %+v", found)
	}

	h.callAs("other")
	theirs := h.storeIn(group, "a", []byte("a"))
	if *theirs.GroupID == *first.GroupID || h.group(*theirs.GroupID).DeviceID != "other" {
		t.Fatalf("the key of another sender opened its group: %+v", theirs)
	}
}

func TestAGroupHasNoMoreFilesThanItSays(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 2, "")
	content := pattern(600, 1)
	late := h.create(map[string]any{"name": "late", "sizeBytes": 600, "group": trip})
	h.wantAppended(h.append(late.ID, 0, content[:200]), 200, "incomplete")
	repeated := map[string]any{"name": "a", "sizeBytes": 0, "group": trip}
	first := h.createWithKey(repeated)
	second := h.storeIn(trip, "b", []byte("b"))

	h.want(h.propose(map[string]any{"name": "c", "sizeBytes": 1, "group": trip}), http.StatusConflict)
	h.want(h.propose(map[string]any{"name": "c", "sizeBytes": 0, "group": trip}), http.StatusConflict)
	h.want(h.append(late.ID, 200, content[200:]), http.StatusConflict)
	h.wantOnDisk(late.ID, false)
	h.want(h.append(late.ID, 200, content[200:]), http.StatusNotFound)
	if again := h.createWithKey(repeated); again.ID != first.ID {
		t.Fatalf("the repeated request answered %+v", again)
	}
	if group := h.group(*second.GroupID); group.Arrived != 2 || group.Count != 2 {
		t.Fatalf("the group is %+v", group)
	}

	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	h.storeIn(trip, "a", []byte("a"))
	if group := h.group(*second.GroupID); group.Arrived != 2 || group.Count != 2 {
		t.Fatalf("after one was sent again, the group is %+v", group)
	}
}

func TestFilesThatArriveAtOnceDoNotOverfillTheirGroup(t *testing.T) {
	t.Parallel()
	const count, together = 3, 12
	h := newHarness(t)
	uploads := make([]Upload, together)
	for index := range uploads {
		uploads[index] = h.create(map[string]any{"name": fmt.Sprint(index), "sizeBytes": 1, "group": membership("trip-0001", "Trip", count, "")})
	}
	statuses := make([]int, together)
	var senders sync.WaitGroup
	for index, upload := range uploads {
		senders.Go(func() { statuses[index] = h.append(upload.ID, 0, []byte("x")).status })
	}
	senders.Wait()
	refused := 0
	for _, status := range statuses {
		if status == http.StatusConflict {
			refused++
		}
	}
	if refused != together-count {
		t.Fatalf("the answers are %v", statuses)
	}
	entries := h.entries("").Items
	if len(entries) != 1 || entries[0].Group.Arrived != count || entries[0].Group.Count != count {
		t.Fatalf("the entries are %+v", entries)
	}
}

func TestManyUploadsAtOnceShareTheirGroup(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const each = 25
	var group sync.WaitGroup
	files := make([][]File, 2)
	for index := range files {
		files[index] = make([]File, each)
		for number := range each {
			group.Go(func() {
				files[index][number] = h.storeIn(membership(fmt.Sprintf("trip-%04d", index), "Trip", each, ""), fmt.Sprint(number), nil)
			})
		}
	}
	group.Wait()
	ids := map[string]bool{}
	for _, sent := range files {
		for _, file := range sent {
			ids[*file.GroupID] = true
		}
		if found := h.group(*sent[0].GroupID); found.Arrived != each || found.Count != each {
			t.Errorf("the group is %+v", found)
		}
	}
	if len(ids) != 2 {
		t.Fatalf("two groups with the same name became %d", len(ids))
	}
}

func TestAGroupGoesOnAfterAnInterruption(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(600, 1)
	fields := map[string]any{"name": "a", "sizeBytes": 600, "sha256": hashOf(content), "group": membership("trip-0001", "Trip", 1, "x")}
	begun := h.createWithKey(fields)
	h.wantAppended(h.append(begun.ID, 0, content[:200]), 200, "incomplete")
	h.wantEntries("")
	h.restart()
	if again := h.createWithKey(fields); again.ID != begun.ID || again.ReceivedBytes != 200 {
		t.Fatalf("the repeated request answered %+v", again)
	}
	h.wantAppended(h.append(begun.ID, 200, content[200:]), 600, "complete")
	if again := h.createWithKey(fields); again.ID != begun.ID {
		t.Fatalf("the repeated request answered %+v", again)
	}
	if group := h.group(*h.file(begun.ID).GroupID); group.Arrived != 1 || group.Count != 1 {
		t.Fatalf("the group is %+v", group)
	}
}

func TestDeletingAGroupEndsIt(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	stored := h.storeIn(trip, "a", []byte("a"))
	content := pattern(600, 1)
	unfinished := h.create(map[string]any{"name": "b", "sizeBytes": 600, "group": trip})
	running := h.startAppend(unfinished.ID, 0)
	running.write(content[:300])
	h.eventuallyWritten(unfinished.ID, 300)

	h.want(h.remove("/file-groups/"+*stored.GroupID), http.StatusNoContent)
	h.want(running.wait(), http.StatusNotFound)
	h.wantOnDisk(stored.ID, false)
	h.wantOnDisk(unfinished.ID, false)
	if h.events.count(events.FileDeleted, stored.ID) != 1 || h.events.count(events.FileDeleted, unfinished.ID) != 0 || h.events.count(events.FileGroupDeleted, *stored.GroupID) != 1 {
		t.Fatalf("events = %+v", h.events.seen)
	}
	h.wantEntries("")
	h.want(h.get("/file-groups/"+*stored.GroupID), http.StatusNotFound)
	h.want(h.remove("/file-groups/"+*stored.GroupID), http.StatusNotFound)
	h.want(h.propose(map[string]any{"name": "c", "sizeBytes": 1, "group": trip}), http.StatusGone)

	h.clock.advance(deletedIsKnownFor + time.Second)
	h.sweep()
	h.storeIn(trip, "c", []byte("c"))
	h.wantEntries("", "Trip/")
}

func TestAGroupGoesWithItsLastFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	first, second := h.storeIn(trip, "a", []byte("a")), h.storeIn(trip, "b", []byte("bb"))
	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	if group := h.group(*first.GroupID); group.Count != 2 || group.Arrived != 1 || group.SizeBytes != 2 {
		t.Fatalf("the group is %+v", group)
	}
	h.want(h.remove("/files/"+second.ID), http.StatusNoContent)
	h.want(h.get("/file-groups/"+*first.GroupID), http.StatusNotFound)
	h.wantEntries("")
}

func TestASelectionIsDeletedAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	kept, loose := h.store("kept", []byte("k")), h.store("loose", []byte("l"))
	const count = 500
	inside := make([]File, count)
	for index := range inside {
		inside[index] = h.storeIn(membership("trip-0001", "Trip", count, "x"), fmt.Sprint(index), nil)
	}
	page := h.entries("")
	if names := namesOf(page.Items); !slices.Equal(names, []string{"Trip/", "loose", "kept"}) || page.Items[0].Group.Arrived != count {
		t.Fatalf("the entries are %q", names)
	}
	h.want(h.removeTogether(map[string]any{"fileIds": []string{loose.ID, "nothing"}}), http.StatusUnprocessableEntity)
	h.file(loose.ID)
	h.want(h.removeTogether(map[string]any{"fileIds": []string{loose.ID, newID(t)}, "groupIds": []string{*inside[0].GroupID, newID(t)}}), http.StatusNoContent)
	h.wantEntries("", "kept")
	h.file(kept.ID)
	for _, file := range append(inside, loose) {
		if h.events.count(events.FileDeleted, file.ID) != 1 {
			t.Fatalf("the end of %s was not announced", file.Name)
		}
		h.wantOnDisk(file.ID, false)
	}
	tooMany := make([]string, count+1)
	for index := range tooMany {
		tooMany[index] = newID(t)
	}
	h.want(h.removeTogether(map[string]any{"fileIds": tooMany}), http.StatusUnprocessableEntity)
}

func TestAGroupShowsUpToFourPictures(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 7, "")
	h.storeIn(trip, "notes.txt", []byte("text"))
	var pictures []string
	for index := range 5 {
		pictures = append(pictures, h.storeIn(trip, fmt.Sprintf("%d.png", index), asPNG(t, leftRedRightBlue(8, 8))).ID)
	}
	if group := h.group(*h.file(pictures[0]).GroupID); !slices.Equal(group.Previews, pictures[:4]) {
		t.Fatalf("the previews are %q, want the first four of %q", group.Previews, pictures)
	}
}

func TestAGroupRingsOnceWhenItIsComplete(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	h.storeIn(trip, "a", []byte("a"))
	h.storeIn(trip, "b", []byte("b"))
	h.clock.advance(missingAfter - time.Second)
	h.sweep()
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("a group on its way is told with %+v", sent)
	}
	last := h.storeIn(trip, "c", []byte("c"))
	h.clock.advance(missingAfter)
	h.sweep()
	sent := h.fixture.Push.Sent()
	if len(sent) != 1 || !strings.HasPrefix(sent[0].Title.String(), "3 new files from ") || sent[0].Body.String() != "Trip" || sent[0].Data["groupId"] != *last.GroupID || sent[0].Quiet {
		t.Fatalf("messages = %+v", sent)
	}
}

func (h *harness) sendWithKeyIn(group map[string]any, name string, content []byte) File {
	h.t.Helper()
	got := h.proposeWith("request-"+name, map[string]any{"name": name, "sizeBytes": len(content), "group": group})
	h.want(got, http.StatusCreated)
	upload := coretest.Decode[Upload](h.t, got.body)
	if len(content) > 0 {
		h.wantAppended(h.append(upload.ID, 0, content), int64(len(content)), "complete")
	}
	return h.file(upload.ID)
}

func (h *harness) wantToldAtTheEnd(trip map[string]any, first File, content []byte) {
	h.t.Helper()
	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	h.sendWithKeyIn(trip, first.Name, content)
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		h.t.Fatalf("a group that waits for a file is told with %+v", sent)
	}
	if group := h.group(*first.GroupID); group.Arrived != 2 || group.Count != 3 {
		h.t.Fatalf("the group is %+v", group)
	}
	h.sendWithKeyIn(trip, "last", content)
	if sent := h.fixture.Push.Sent(); len(sent) != 1 || !strings.HasPrefix(sent[0].Title.String(), "3 new files from ") {
		h.t.Fatalf("messages = %+v", sent)
	}
}

func TestAFileOfAGroupThatIsSentAgainCountsOnce(t *testing.T) {
	t.Parallel()
	for name, content := range map[string][]byte{"with content": []byte("a"), "empty": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			trip := membership("trip-0001", "Trip", 3, "")
			first := h.sendWithKeyIn(trip, "a", content)
			h.sendWithKeyIn(trip, "b", content)
			h.wantToldAtTheEnd(trip, first, content)
		})
	}
}

func TestADeletedFileOfAGroupIsNotMissing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	first := h.storeIn(trip, "a", []byte("a"))
	h.storeIn(trip, "b", []byte("b"))
	h.want(h.remove("/files/"+first.ID), http.StatusNoContent)
	h.storeIn(trip, "c", []byte("c"))
	if group := h.group(*first.GroupID); group.Arrived != 2 || group.Count != 2 {
		t.Fatalf("the group is %+v", group)
	}
	if sent := h.fixture.Push.Sent(); len(sent) != 1 {
		t.Fatalf("messages = %+v", sent)
	}
}

func TestAGroupThatMissesFilesIsToldAfterAWhile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	trip := membership("trip-0001", "Trip", 3, "")
	h.storeIn(trip, "a", []byte("a"))
	h.clock.advance(missingAfter / 2)
	h.storeIn(trip, "b", []byte("b"))
	h.clock.advance(missingAfter / 2)
	h.sweep()
	if sent := h.fixture.Push.Sent(); len(sent) != 0 {
		t.Fatalf("messages = %+v", sent)
	}
	h.clock.advance(missingAfter / 2)
	h.sweep()
	h.sweep()
	sent := h.fixture.Push.Sent()
	if len(sent) != 1 || !strings.HasPrefix(sent[0].Title.String(), "2 of 3 files from ") || sent[0].Body.String() != "Trip" {
		t.Fatalf("messages = %+v", sent)
	}
	h.storeIn(trip, "c", []byte("c"))
	sent = h.fixture.Push.Sent()
	if len(sent) != 2 || !strings.HasPrefix(sent[1].Title.String(), "3 new files from ") || sent[1].Key != sent[0].Key {
		t.Fatalf("messages = %+v", sent)
	}
}

func TestAWaitingFileSaysWhereItBelongs(t *testing.T) {
	t.Parallel()
	h := newHarnessWithNamedComputer(t)
	trip := membership("trip-0001", "Trip", 2, "day 1")
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 0, "recipientId": computer, "group": trip})
	waiting, err := h.waitingAfter(computer, "")
	if err != nil {
		t.Fatal(err)
	}
	told := nodelink.FileGroup{Key: "trip-0001", Name: "Trip", Count: 2}
	if len(waiting.Items) != 1 || waiting.Items[0].Group == nil || *waiting.Items[0].Group != told || waiting.Items[0].Folder != "day 1" {
		t.Fatalf("the computer is told %+v", waiting.Items)
	}
	h.callAs(computer)
	page := coretest.Decode[core.Page[WaitingFile]](t, h.get("/waiting-files").body)
	if len(page.Items) != 1 || page.Items[0].GroupName != "Trip" || page.Items[0].GroupCount != 2 || page.Items[0].Folder != "day 1" {
		t.Fatalf("the device is told %+v", page.Items)
	}
	if group := h.group(*h.file(upload.ID).GroupID); group.Delivered != 0 || *group.RecipientID != computer {
		t.Fatalf("the group is %+v", group)
	}
	h.delivered(computer, upload.ID, "")
	if group := h.group(*h.file(upload.ID).GroupID); group.Delivered != 1 {
		t.Fatalf("the group is %+v", group)
	}
}

func TestAComputerLearnsTheGroupOfADirectFile(t *testing.T) {
	t.Parallel()
	h := newHarnessWithComputer(t)
	var asked nodelink.FileExpect
	h.fixture.Nodes.Handlers[nodelink.MethodFilesExpect] = func(_ string, body any) (any, error) {
		asked, _ = body.(nodelink.FileExpect)
		return nodelink.FileExpected{}, nil
	}
	h.want(h.introduce(requestKey, forComputer(map[string]any{"group": membership("trip-0001", "Trip", 2, "day 1")})), http.StatusOK)
	if asked.Group == nil || *asked.Group != (nodelink.FileGroup{Key: "trip-0001", Name: "Trip", Count: 2}) || asked.Folder != "day 1" {
		t.Fatalf("the computer is asked %+v", asked)
	}
	h.want(h.introduce(requestKey, forComputer(map[string]any{"group": membership("trip-0001", "Trip", 2, "../x")})), http.StatusUnprocessableEntity)
}
