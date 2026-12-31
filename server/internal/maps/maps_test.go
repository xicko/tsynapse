package maps

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/geography"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type mapServer struct {
	mutex   sync.Mutex
	asked   []string
	agents  []string
	answers map[string]string
	isAway  bool
}

func (m *mapServer) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.asked = append(m.asked, request.URL.Path)
	m.agents = append(m.agents, request.UserAgent())
	answer, isKnown := m.answers[request.URL.Path]
	switch {
	case m.isAway:
		response.WriteHeader(http.StatusServiceUnavailable)
	case !isKnown:
		http.Redirect(response, request, "http://127.0.0.1:1/", http.StatusFound)
	default:
		_, _ = io.WriteString(response, answer)
	}
}

func (m *mapServer) count() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return len(m.asked)
}

type bench struct {
	service *Service
	server  *mapServer
	log     *bytes.Buffer
	folder  string
	now     time.Time
}

func newBench(t *testing.T, answers map[string]string) *bench {
	t.Helper()
	b := &bench{server: &mapServer{answers: answers}, log: &bytes.Buffer{}, folder: t.TempDir(), now: time.Now()}
	server := httptest.NewServer(b.server)
	t.Cleanup(server.Close)
	dependencies := core.Dependencies{Logger: slog.New(slog.NewTextHandler(b.log, nil)), Now: func() time.Time { return b.now }}
	dependencies.Config.FilesDir, dependencies.Config.MapPlacesURL, dependencies.Config.MapRoutesURL = b.folder, server.URL, server.URL
	b.service = New(dependencies)
	b.service.tilesFrom = server.URL
	b.service.places.turns.SetLimit(rate.Inf)
	b.service.routes.turns.SetLimit(rate.Inf)
	return b
}

func (b *bench) tile(t *testing.T, name string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Get(basePath+tilesPath+"*", b.service.serveTiles)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, basePath+tilesPath+name, nil)
	request.Host = "hub.example.ts.net:7420"
	answered := httptest.NewRecorder()
	router.ServeHTTP(answered, request)
	return answered
}

func TestOnlyPartsOfTheMapAreFetched(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]string{})
	for _, name := range []string{
		"", "styles/other", "styles/liberty/x", "planet/20260101_000000_pt/1/2/3.png", "planet/../styles/liberty", "planet/..%2f..%2fsecret",
		"fonts/..%2F/0-255.pbf", "fonts/Noto%20Sans/0-255.pbf%3Fx=1", "sprites/ofm_f384/ofm.html", "https://example.com/", "/example.com/planet", "natural_earth/ne2sr/1/2/3.png%0a",
	} {
		if answered := b.tile(t, name); answered.Code != http.StatusNotFound {
			t.Errorf("%q gives %d", name, answered.Code)
		}
	}
	if b.server.count() != 0 {
		t.Errorf("the map server was asked for %q", b.server.asked)
	}
	if answered := b.tile(t, "planet"); answered.Code != http.StatusBadGateway {
		t.Errorf("a redirect gives %d", answered.Code)
	}
}

func TestTheMapComesOnlyFromTheHub(t *testing.T) {
	t.Parallel()
	style := `{"sources":{"a":{"url":"https://tiles.openfreemap.org/planet"}},"glyphs":"https://tiles.openfreemap.org/fonts/{fontstack}/{range}.pbf"}`
	b := newBench(t, map[string]string{"/styles/liberty": style, "/fonts/Noto Sans Regular/0-255.pbf": "letters"})
	answered := b.tile(t, "styles/liberty")
	body := answered.Body.String()
	if answered.Code != http.StatusOK || strings.Contains(body, "openfreemap") || !strings.Contains(body, `"http://hub.example.ts.net:7420/api/v1/map/tiles/fonts/{fontstack}/{range}.pbf"`) {
		t.Fatalf("the style is %d %s", answered.Code, body)
	}
	for range 2 {
		if letters := b.tile(t, "fonts/Noto%20Sans%20Regular/0-255.pbf"); letters.Body.String() != "letters" {
			t.Fatalf("the letters are %d %q", letters.Code, letters.Body)
		}
	}
	if b.server.count() != 2 {
		t.Errorf("the map server was asked for %q", b.server.asked)
	}
	b.now = b.now.Add(styleFresh + time.Hour)
	b.server.isAway = true
	if old := b.tile(t, "styles/liberty"); old.Code != http.StatusOK || b.server.count() != 3 {
		t.Errorf("without the map server, an old style gives %d after %d questions", old.Code, b.server.count())
	}
	for _, agent := range b.server.agents {
		if agent != userAgent {
			t.Errorf("the hub calls itself %q", agent)
		}
	}
}

func TestTheKeptMapStaysSmall(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	part := bytes.Repeat([]byte("x"), 10<<20)
	for index := range 12 {
		b.now = b.now.Add(time.Minute)
		if err := b.service.kept.keep(fmt.Sprint(index), part); err != nil {
			t.Fatal(err)
		}
	}
	size := int64(0)
	entries, err := os.ReadDir(filepath.Join(b.folder, folderOfTiles))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		about, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		size += about.Size()
	}
	if _, isThere := b.service.kept.find("11", false); size > largestCache || !isThere {
		t.Errorf("the hub keeps %d bytes, and the newest: %t", size, isThere)
	}
	if _, isThere := b.service.kept.find("0", false); isThere {
		t.Error("the oldest is still there")
	}
}

func TestOldPartsOfTheMapGoWithoutALook(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	if err := b.service.kept.keep("old", []byte("part")); err != nil {
		t.Fatal(err)
	}
	b.now = b.now.Add(31 * 24 * time.Hour)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := b.service.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(filepath.Join(b.folder, folderOfTiles)); err != nil || len(entries) != 0 {
		t.Errorf("the hub still keeps %v, %v", entries, err)
	}
}

func TestAPlaceIsAskedForOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t, map[string]string{"/search": `[{"lat":"52.5","lon":"13.4","display_name":"Old Mill,\nMill Street"},{"lat":"x","lon":"1","display_name":"broken"},{"lat":"95","lon":"1","display_name":"nowhere"}]`})
	api := coretest.Serve(t, b.service, identity.Caller{})
	for _, words := range []string{"old+mill", "Old++Mill+"} {
		answered := api.Get("/map/places?words=" + words)
		coretest.WantStatus(t, answered.Code, http.StatusOK)
		found := coretest.Decode[MapPlaceList](t, answered.Body.Bytes())
		if len(found.Items) != 1 || strings.Contains(found.Items[0].Name, "\n") || found.Items[0].Latitude != 52.5 || len(found.Credit) == 0 {
			t.Errorf("%q finds %+v", words, found)
		}
	}
	if b.server.count() != 1 {
		t.Errorf("the server was asked %d times", b.server.count())
	}
}

func TestNoPlaceIsWrittenIntoTheLog(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	b.service.dependencies.Config.MapPlacesURL, b.service.dependencies.Config.MapRoutesURL = "http://127.0.0.1:1", "http://127.0.0.1:1"
	b.service.tilesFrom = "http://127.0.0.1:1"
	api := coretest.Serve(t, b.service, identity.Caller{})
	coretest.WantStatus(t, api.Get("/map/places?words=secretplace").Code, http.StatusBadGateway)
	coretest.WantStatus(t, api.Post("/map/route", map[string]any{"by": "foot", "points": []core.GeoPoint{{Latitude: 52.123456}, {Latitude: 52.2}}}).Code, http.StatusBadGateway)
	b.tile(t, "planet/20260101_000000_pt/14/8801/5373.pbf")
	if log := b.log.String(); log == "" || strings.Contains(log, "secretplace") || strings.Contains(log, "52.12") || strings.Contains(log, "8801") {
		t.Errorf("the log says %s", log)
	}
}

func TestALongRouteKeepsItsShape(t *testing.T) {
	t.Parallel()
	var written strings.Builder
	for index := range 9000 {
		if index > 0 {
			written.WriteString(",")
		}
		fmt.Fprintf(&written, "[%f,%f]", 13+float64(index)*0.0005, 52+0.01*math.Sin(float64(index)/90))
	}
	b := newBench(t, map[string]string{"/routed-bike/route/v1/driving/13.000000,52.000000;17.500000,52.000000": `{"code":"Ok","routes":[{"geometry":{"coordinates":[` + written.String() + `]}}],"waypoints":[{"distance":12.5},{"distance":700}]}`})
	api := coretest.Serve(t, b.service, identity.Caller{})
	answered := api.Post("/map/route", map[string]any{"by": "bike", "points": []core.GeoPoint{{Latitude: 52, Longitude: 13}, {Latitude: 52, Longitude: 17.5}}})
	coretest.WantStatus(t, answered.Code, http.StatusOK)
	route := coretest.Decode[MapRoute](t, answered.Body.Bytes())
	if last := route.Points[len(route.Points)-1]; len(route.Points) > longestRoute || len(route.Points) < 100 || last.Longitude != 17.4995 || math.Abs(route.Meters-geography.Length(route.Points)) > 0.01 || route.Meters < 305_000 {
		t.Errorf("the route has %d points and %f m, and ends at %+v", len(route.Points), route.Meters, last)
	}
	way, err := b.service.FollowRoads(t.Context(), []core.GeoPoint{{Latitude: 52, Longitude: 13}, {Latitude: 52, Longitude: 17.5}}, "bike")
	if err != nil || !slices.Equal(way.MetersAway, []float64{12.5, 700}) || b.server.count() != 1 {
		t.Errorf("the roads are %v m away, %v, after %d questions", way.MetersAway, err, b.server.count())
	}
}

func TestAServerCanBeTurnedOff(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	b.service.dependencies.Config.MapPlacesURL = "none"
	coretest.WantStatus(t, coretest.Serve(t, b.service, identity.Caller{}).Get("/map/places?words=mill").Code, http.StatusConflict)
	if b.server.count() != 0 {
		t.Error("the server was asked")
	}
}
