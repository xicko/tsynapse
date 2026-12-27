package send

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAPhoneFetchesAFileStraight(t *testing.T) {
	t.Parallel()
	content := someContent(300_000)
	b := newOfferBench(t)
	parcel := Parcel{Path: write(t, content)}
	done := b.send(parcel)
	offered := b.next()
	got := b.fetch(offered, 0, 100_000)
	got = append(got, b.fetch(offered, 100_000, 200_000)...)
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
	if !bytes.Equal(got, content) {
		t.Fatal("something else arrived")
	}
	b.hub.wantNothing()
	b.wantClosedPort(offered)
	b.want(b.send(parcel), Earlier)
}

func TestOnlyThePhoneGetsTheFile(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, someContent(4500))})
	offered := b.next()
	refused := func(name string, status int, change func(*http.Request)) {
		t.Helper()
		response := b.ask(offered, change)
		content, err := io.ReadAll(response.Body)
		if err = errors.Join(err, response.Body.Close()); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != status || response.Header.Get("Upload-Receiver") != "" || strings.Contains(string(content), offered.ProofKey) {
			t.Errorf("%s: %s, %v, %s", name, response.Status, response.Header, content)
		}
	}
	refused("no key", http.StatusNotFound, func(request *http.Request) { request.Header.Del("Authorization") })
	refused("another key", http.StatusNotFound, func(request *http.Request) { request.Header.Set("Authorization", "Bearer "+offered.ProofKey) })
	refused("another name", http.StatusMisdirectedRequest, func(request *http.Request) { request.Host = "desk.example.ts.net" })
	refused("another file", http.StatusNotFound, func(request *http.Request) { request.URL.Path = "/api/v1/files/" + uuid.NewString() + "/content" })
	b.tailnet.mutex.Lock()
	b.tailnet.caller = "n5"
	b.tailnet.mutex.Unlock()
	refused("another device", http.StatusNotFound, func(*http.Request) {})
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
}

func TestTheHubTakesWhatThePhoneDoesNotFetch(t *testing.T) {
	t.Parallel()
	const offers = "POST /api/v1/file-offers"
	for name, one := range map[string]struct {
		before func(b *offerBench)
		phone  func(b *offerBench)
	}{
		"nobody comes":                        {before: func(b *offerBench) { b.sender.waits.comes = 0 }},
		"the hub does not let it go straight": {before: func(b *offerBench) { b.hub.refuse[offers] = http.StatusConflict }},
		"an older hub":                        {before: func(b *offerBench) { b.hub.refuse[offers] = http.StatusNotFound }},
		"the phone cannot take it": {phone: func(b *offerBench) {
			reason := "no-space"
			b.become(b.next().ID, offerClosed, &reason)
		}},
		"the hub forgot it": {phone: func(b *offerBench) {
			offered := b.next()
			b.mutex.Lock()
			defer b.mutex.Unlock()
			delete(b.offers, offered.ID)
		}},
		"it breaks in the middle": {
			before: func(b *offerBench) {
				b.sender.waits.comes, b.sender.waits.silent, b.sender.waits.settles = 0, 0, 0
				b.uploads = func(*http.Request) { <-b.broken }
			},
			phone: func(b *offerBench) {
				b.fetch(b.next(), 0, 10)
				close(b.broken)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			content := someContent(300_000)
			b := newOfferBench(t)
			b.hub.chunk = 100_000
			if one.before != nil {
				one.before(b)
			}
			done := b.send(Parcel{Path: write(t, content)})
			if one.phone != nil {
				one.phone(b)
			}
			b.want(done, Through)
			if found := b.hub.only(); !bytes.Equal(found.content.Bytes(), content) || found.about["recipientId"] != pocket {
				t.Fatalf("the hub got %v", found.about)
			}
			for id := range b.offers {
				if state := b.stateOf(id); state != offerClosed {
					t.Fatalf("the offer is %s", state)
				}
			}
		})
	}
}

func TestAnOlderPhoneIsNotOfferedAnything(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	way, err := b.sender.Send(t.Context(), Parcel{Path: write(t, someContent(100)), Recipient: Recipient{ID: "n5"}})
	if way != Through || err != nil || len(b.offers) != 0 {
		t.Fatalf("Send() = %q, %v, with %d offers", way, err, len(b.offers))
	}
}

func TestAPhoneThatComesLateStopsTheUploads(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	b.sender.waits.comes = 0
	uploading := make(chan string, 1)
	b.uploads = func(request *http.Request) {
		uploading <- filepath.Base(request.URL.Path)
		_, _ = io.Copy(io.Discard, request.Body)
		<-request.Context().Done()
	}
	done := b.sendFolder(2)
	offered := map[string]standOffer{}
	for range 2 {
		one := b.next()
		offered[one.ID] = one
	}
	uploaded := offered[<-uploading]
	if state := b.stateOf(uploaded.ID); state != "open" {
		t.Fatalf("the offer is %s while the hub gets the file", state)
	}
	delete(offered, uploaded.ID)
	for _, other := range offered {
		b.take(other)
	}
	b.take(uploaded)
	b.want(done, Direct)
	b.hub.wantNothing()
}

func TestAChangedFileIsNotHandedOut(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	path := write(t, someContent(4500))
	done := b.send(Parcel{Path: path})
	offered := b.next()
	if err := os.WriteFile(path, someContent(4600), 0o600); err != nil {
		t.Fatal(err)
	}
	response := b.ask(offered, func(*http.Request) {})
	if err := response.Body.Close(); err != nil || response.StatusCode != http.StatusConflict {
		t.Fatalf("the answer is %s, %v", response.Status, err)
	}
	if got := <-done; !errors.Is(got.err, ErrChanged) || b.stateOf(offered.ID) != offerClosed {
		t.Fatalf("Send() = %q, %v", got.way, got.err)
	}
}

func TestAPhoneThatOnlyFetchesTheBeginningHoldsNothingBack(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	b.sender.waits.comes, b.sender.waits.silent, b.sender.waits.settles = time.Second, 200*time.Millisecond, 200*time.Millisecond
	done := b.send(Parcel{Path: write(t, someContent(300_000))})
	offered := b.next()
	for {
		select {
		case got := <-done:
			if got.way != Through || got.err != nil {
				t.Fatalf("Send() = %q, %v", got.way, got.err)
			}
			return
		default:
			b.statusOf(offered)
		}
	}
}

func TestAPhoneThatBeginsAgainIsNotSilent(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, someContent(300_000))})
	offered := b.next()
	for turn := range 1 + mostRepeats + 1 {
		if counts, want := b.movesWith(offered), turn <= mostRepeats; counts != want {
			t.Errorf("fetching it for the %d. time counts as movement: %v, want %v", turn+1, counts, want)
		}
	}
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
}

func TestAnOfferEndsWithoutTheHub(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, someContent(4500))})
	offered := b.next()
	renewals := "POST /api/v1/file-offers/" + offered.ID + "/renewals"
	b.hub.mutex.Lock()
	b.hub.refuse[renewals] = http.StatusServiceUnavailable
	b.hub.mutex.Unlock()
	until.True(t, "the phone gets nothing any more", func() bool {
		b.sender.ready.mutex.Lock()
		b.sender.ready.files[offered.ID].confirmedAt = clocktest.BeforeNap(offerLasts)
		b.sender.ready.mutex.Unlock()
		return b.statusOf(offered) == http.StatusNotFound
	})
	b.hub.mutex.Lock()
	delete(b.hub.refuse, renewals)
	b.hub.mutex.Unlock()
	until.True(t, "the phone gets the file again", func() bool { return b.statusOf(offered) == http.StatusOK })
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
}

func TestAnOfferThatLapsedIsMadeAgain(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, content)})
	first := b.next()
	b.become(first.ID, offerClosed, nil)
	second := b.next()
	got := b.fetch(second, 0, 4500)
	b.become(second.ID, offerTaken, nil)
	b.want(done, Direct)
	if first.ID != second.ID || !bytes.Equal(got, content) {
		t.Fatal("something else arrived")
	}
}

func TestAFolderGoesStraightTogether(t *testing.T) {
	t.Parallel()
	const count = 40
	b := newOfferBench(t)
	var last Progress
	b.sender.options.Report = func(progress Progress) { last = progress }
	done := b.sendFolder(count)
	for range count {
		b.take(b.next())
	}
	b.want(done, Direct)
	b.hub.wantNothing()
	if last.Done != last.Size || last.Size != count*1000 {
		t.Fatalf("the last progress is %+v", last)
	}
	if b.most > mostOffered {
		t.Fatalf("%d files were offered at once", b.most)
	}
}
