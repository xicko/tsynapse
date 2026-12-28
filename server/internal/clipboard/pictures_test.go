package clipboard

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
)

const withPictures = "?pictures=true"

func newPictureRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.fixture.Settings.Values.ClipboardPictures = true
	r.fixture.Settings.Values.ClipboardPicturesByThemselves = true
	return r
}

func screenshot(t *testing.T, shade uint8) []byte {
	t.Helper()
	return screenshotOf(t, image.Rect(0, 0, 640, 480), shade)
}

func screenshotOf(t *testing.T, bounds image.Rectangle, shade uint8) []byte {
	t.Helper()
	drawn := image.NewGray(bounds)
	drawn.SetGray(0, 0, color.Gray{Y: shade})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, drawn); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func claimingToBe(width, height uint32) []byte {
	header := binary.BigEndian.AppendUint32([]byte("IHDR"), width)
	header = append(binary.BigEndian.AppendUint32(header, height), 8, 6, 0, 0, 0)
	file := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	return binary.BigEndian.AppendUint32(append(file, header...), crc32.ChecksumIEEE(header))
}

func (r *rig) posts(caller identity.Caller, content []byte, more ...any) *httptest.ResponseRecorder {
	r.t.Helper()
	sent := append([]any{"Content-Type: " + picture.BinaryType, bytes.NewReader(content)}, more...)
	return r.as(caller).Post("/clips/pictures", sent...)
}

func (r *rig) shoots(caller identity.Caller, content []byte, more ...any) Clip {
	r.t.Helper()
	response := r.posts(caller, content, more...)
	coretest.WantStatus(r.t, response.Code, http.StatusCreated)
	return coretest.Decode[Clip](r.t, response.Body.Bytes())
}

func (r *rig) wantPictures(want ...Clip) {
	r.t.Helper()
	wanted, got := []string{}, []string{}
	for _, one := range want {
		wanted = append(wanted, one.ID)
	}
	for _, one := range r.sees(desk, withPictures).Items {
		if one.Picture != nil {
			got = append(got, one.ID)
		}
	}
	if !slices.Equal(got, wanted) {
		r.t.Fatalf("the pictures are %q, want %q", got, wanted)
	}
}

func TestAPhoneIsToldOnceOfAPicture(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	r.fixture.Devices.Items = []core.Device{{ID: "pocket1", Name: "pocket1", OwnerLogin: laptop.Login, ReceivesCopies: true}}
	r.shoots(laptop, screenshot(t, 1))
	r.shoots(laptop, screenshot(t, 1))
	if got := r.fixture.Push.Nudged(core.NudgeClipboard); !slices.Equal(got, []string{"pocket1"}) {
		t.Fatalf("told %q", got)
	}
}

func TestAPictureReachesTheOtherDevices(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	r.copies(laptop, "before")
	content := screenshot(t, 1)
	sent := r.shoots(laptop, content)
	latest := coretest.Decode[Clip](t, r.as(desk).Get("/clips/latest"+withPictures).Body.Bytes())
	want := ClipPicture{MediaType: "image/png", SizeBytes: int64(len(content)), Width: 640, Height: 480}
	if latest.ID != sent.ID || latest.Picture == nil || *latest.Picture != want || latest.Text != "" || !latest.ExpiresAt.Equal(r.now.Add(pictureKeptFor)) {
		t.Fatalf("the other device sees %+v with %+v", latest, latest.Picture)
	}
	whole := r.as(desk).Get("/clips/" + sent.ID + "/picture")
	coretest.WantStatus(t, whole.Code, http.StatusOK)
	header := whole.Header()
	if !bytes.Equal(whole.Body.Bytes(), content) || header.Get("Content-Type") != "image/png" || header.Get("Cache-Control") != "no-store" || header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%d bytes came with %v", whole.Body.Len(), header)
	}
	for range 2 {
		small, err := jpeg.Decode(r.as(desk).Get("/clips/" + sent.ID + "/thumbnail").Body)
		if err != nil || small.Bounds().Size() != image.Pt(320, 240) {
			t.Fatalf("the thumbnail is %v, %v", small, err)
		}
	}
	if r.told() != 2 {
		t.Errorf("told %d times", r.told())
	}
	coretest.WantStatus(t, r.as(desk).Delete("/clips/"+sent.ID).Code, http.StatusNoContent)
	coretest.WantStatus(t, r.as(desk).Get("/clips/"+sent.ID+"/picture").Code, http.StatusNotFound)
}

func TestAnOlderAppSeesOnlyTexts(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	r.shoots(laptop, screenshot(t, 1))
	coretest.WantStatus(t, r.as(desk).Get("/clips/latest").Code, http.StatusNotFound)
	text := r.copies(laptop, "a text")
	r.shoots(laptop, screenshot(t, 2))
	r.wantTexts(desk, "", "a text")
	r.wantTexts(desk, withPictures, "", "a text", "")
	r.wantTexts(desk, withPictures+"&search=text", "a text")
	if latest := coretest.Decode[Clip](t, r.as(desk).Get("/clips/latest").Body.Bytes()); latest.ID != text.ID {
		t.Fatalf("an older app takes %+v", latest)
	}
}

func TestPicturesHaveTheirOwnSwitch(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	refused := func(kind string) {
		t.Helper()
		response := r.posts(laptop, screenshot(t, 3))
		coretest.WantStatus(t, response.Code, http.StatusConflict)
		if problem := problemOf(t, response.Body.Bytes()); problem.Type != core.ProblemType(kind) {
			t.Fatalf("refused with %+v", problem)
		}
	}
	r.copies(laptop, "a text")
	r.shoots(laptop, screenshot(t, 1))
	r.fixture.Settings.Values.ClipboardPictures = false
	refused(picturesOffProblem)
	r.fixture.Settings.Values.ClipboardPictures = true
	r.wantTexts(desk, withPictures, "a text")
	r.shoots(laptop, screenshot(t, 1))
	r.fixture.Settings.Values.ClipboardShared = false
	refused(offProblem)
	r.fixture.Settings.Values.ClipboardShared = true
	r.wantTexts(desk, withPictures)
}

type picturesOffWhileAsked struct {
	service *Service
}

func (s *picturesOffWhileAsked) Current(context.Context) (core.SettingsValues, error) {
	s.service.ForgetPictures()
	return core.SettingsValues{ClipboardShared: true, ClipboardPictures: true}, nil
}

func TestAPictureThatArrivesWhileTheyAreTurnedOffIsNotKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.service.settings = &picturesOffWhileAsked{service: r.service}
	coretest.WantStatus(t, r.posts(laptop, screenshot(t, 1)).Code, http.StatusConflict)
	r.copies(laptop, "a text")
	if kept := r.service.shelf.clips[laptop.Login]; len(kept) != 1 || kept[0].picture != nil {
		t.Fatalf("the hub holds %+v", kept)
	}
}

func TestOnlyTheLastPicturesAreKeptAndNotForLong(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	r.copies(laptop, "a text")
	shot := []Clip{}
	for shade := range uint8(mostPictures + 2) {
		r.now = r.now.Add(time.Second)
		shot = slices.Insert(shot, 0, r.shoots(laptop, screenshot(t, shade+1)))
	}
	r.wantPictures(shot[:mostPictures]...)
	padded := func(shade uint8) []byte {
		return append(screenshot(t, shade), make([]byte, 8<<20)...)
	}
	large := []Clip{r.shoots(laptop, padded(100)), r.shoots(laptop, padded(101)), r.shoots(laptop, padded(102))}
	r.wantPictures(large[2], large[1])
	r.wantTexts(desk, "", "a text")
	r.now = r.now.Add(pictureKeptFor)
	r.service.clean(t.Context())
	if kept := r.service.shelf.clips[laptop.Login]; len(kept) != 1 || kept[0].text != "a text" {
		t.Fatalf("the hub holds %d", len(kept))
	}
}

func TestWhatIsNoPictureIsRefused(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	var moving bytes.Buffer
	if err := gif.Encode(&moving, image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black}), nil); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{
		"a script":        []byte("<script>alert(1)</script>"),
		"a GIF":           moving.Bytes(),
		"a cut one":       screenshot(t, 1)[:20],
		"one that swells": claimingToBe(100_000, 100_000),
		"nothing":         nil,
	} {
		if got := r.posts(laptop, content).Code; got != http.StatusUnprocessableEntity {
			t.Errorf("%s was answered with %d", name, got)
		}
	}
	coretest.WantStatus(t, r.posts(laptop, make([]byte, nodelink.PictureLimit+1)).Code, http.StatusRequestEntityTooLarge)
	coretest.WantStatus(t, r.as(laptop).Post("/clips/pictures", "Content-Type: image/png", bytes.NewReader(screenshot(t, 1))).Code, http.StatusUnsupportedMediaType)
	r.wantPictures()
	coretest.WantStatus(t, r.as(desk).Get("/clips/"+r.shoots(laptop, claimingToBe(10, 10)).ID+"/thumbnail").Code, http.StatusNotFound)
}

func TestNobodyElseSeesAPicture(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	mine := r.shoots(laptop, screenshot(t, 1))
	for _, path := range []string{"/clips/" + mine.ID + "/picture", "/clips/" + mine.ID + "/thumbnail"} {
		coretest.WantStatus(t, r.as(stranger).Get(path).Code, http.StatusNotFound)
		coretest.WantStatus(t, r.as(server).Get(path).Code, http.StatusForbidden)
	}
	coretest.WantStatus(t, r.posts(server, screenshot(t, 1)).Code, http.StatusForbidden)
	text := r.copies(laptop, "a text")
	coretest.WantStatus(t, r.as(desk).Get("/clips/"+text.ID+"/picture").Code, http.StatusNotFound)
	coretest.WantStatus(t, r.as(desk).Post("/clips/"+mine.ID+"/pin").Code, http.StatusUnprocessableEntity)
}

func TestTheSamePictureIsSharedOnce(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	const key = "Idempotency-Key: example-1"
	first := r.shoots(laptop, screenshot(t, 1), key)
	if echoed := r.shoots(desk, screenshot(t, 1)); echoed.ID != first.ID {
		t.Fatalf("an echo became %+v", echoed)
	}
	second := r.shoots(laptop, screenshot(t, 2))
	r.now = r.now.Add(echo)
	if again := r.shoots(laptop, screenshot(t, 1), key); again.ID != first.ID {
		t.Fatalf("a repeated request made %+v", again)
	}
	r.wantPictures(second, first)
	later := r.shoots(laptop, screenshot(t, 1))
	r.wantPictures(later, second)
}

func TestWithoutItsOwnSwitchAPictureArrivesOnlyByHand(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	r.fixture.Settings.Values.ClipboardPicturesByThemselves = false
	text := r.copies(laptop, "a text")
	r.fixture.Devices.Items = []core.Device{{ID: "pocket1", Name: "pocket1", OwnerLogin: laptop.Login, ReceivesCopies: true}}
	sent := r.shoots(laptop, screenshot(t, 1))
	if latest := coretest.Decode[Clip](t, r.as(desk).Get("/clips/latest"+withPictures).Body.Bytes()); latest.ID != text.ID {
		t.Fatalf("a device puts %+v into its clipboard", latest)
	}
	if told := r.fixture.Push.Nudged(core.NudgeClipboard); len(told) != 0 {
		t.Errorf("told %q of a picture that does not arrive", told)
	}
	r.wantPictures(sent)
}

func TestAPictureThatADeviceTookDoesNotComeBackFromIt(t *testing.T) {
	t.Parallel()
	r := newPictureRig(t)
	taken := r.shoots(laptop, screenshot(t, 1))
	newest := r.shoots(laptop, screenshot(t, 2))
	take := func(query string) {
		t.Helper()
		coretest.WantStatus(t, r.as(desk).Get("/clips/"+taken.ID+"/picture"+query).Code, http.StatusOK)
	}
	take("?copying=true")
	told := r.told()
	if back := r.shoots(desk, screenshot(t, 11)); back.ID != taken.ID || r.told() != told {
		t.Fatalf("what the desk encoded again became %+v", back)
	}
	r.wantPictures(newest, taken)
	own := r.shoots(desk, screenshot(t, 12))
	r.wantPictures(own, newest, taken)

	take("?copying=true")
	another := r.shoots(desk, screenshot(t, 200))
	other := r.shoots(desk, screenshotOf(t, image.Rect(0, 0, 640, 481), 13))
	fromElsewhere := r.shoots(laptop, screenshot(t, 14))
	r.now = r.now.Add(echo)
	late := r.shoots(desk, screenshot(t, 15))
	r.wantPictures(late, fromElsewhere, other, another, own)
}
