package sites

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/netutil"
)

const (
	mostConnections = 128
	headerTimeout   = 10 * time.Second
	keepAlive       = time.Minute
	dialTimeout     = 5 * time.Second
	askingTimeout   = 5 * time.Second
	idleUpstream    = 32
	mostPaths       = 50

	entrance     = "/.tsynapse/open/"
	cookiePrefix = "tsynapse-page-"

	notInvited = "Open this page from tsynapse."
	notRunning = "This page does not run any more. Ask the agent to start it again."
)

type visitorKey struct{}

type door struct {
	address  netip.AddrPort
	deviceID string
	port     uint16
	places   Places
	tailnet  tailnet
	token    string
	server   *http.Server
	proxy    *httputil.ReverseProxy
	cancel   context.CancelFunc
	timer    *time.Timer
	cookies  *cookies

	mutex    sync.Mutex
	pressed  time.Time
	used     time.Time
	paths    []string
	nextPath int
}

func openDoor(ctx context.Context, wish Wish, own tailnet, set *cookies, logger *slog.Logger) (*door, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", netip.AddrPortFrom(wish.Address, 0).String())
	if err != nil {
		return nil, fmt.Errorf("listen for a running page: %w", err)
	}
	address, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read the address of the listener: %w", err), listener.Close())
	}
	life, cancel := context.WithCancel(context.Background())
	opened := &door{
		address: address, deviceID: wish.DeviceID, port: wish.Port, places: wish.Places,
		tailnet: own, cookies: set, token: rand.Text(), cancel: cancel,
	}
	opened.press()
	quiet := slog.NewLogLogger(logger.Handler(), slog.LevelDebug)
	opened.proxy = &httputil.ReverseProxy{
		Rewrite:        opened.rewrite,
		ModifyResponse: opened.guard,
		ErrorHandler:   opened.explain,
		ErrorLog:       quiet,
		Transport:      &http.Transport{DialContext: opened.dial, DisableCompression: true, MaxIdleConnsPerHost: idleUpstream, IdleConnTimeout: keepAlive},
	}
	opened.server = &http.Server{
		Handler:           opened,
		ReadHeaderTimeout: headerTimeout,
		IdleTimeout:       keepAlive,
		ErrorLog:          quiet,
		BaseContext:       func(net.Listener) context.Context { return life },
		ConnContext:       opened.greet,
	}
	go func() {
		if err := opened.server.Serve(netutil.LimitListener(listener, mostConnections)); !errors.Is(err, http.ErrServerClosed) {
			logger.Warn("show a running page", "error", err)
		}
	}()
	return opened, nil
}

func (d *door) close() {
	d.cancel()
	if d.timer != nil {
		d.timer.Stop()
	}
	_ = d.server.Close()
}

func (d *door) invitation(path string) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	at := slices.Index(d.paths, path)
	switch {
	case at >= 0:
	case len(d.paths) < mostPaths:
		at = len(d.paths)
		d.paths = append(d.paths, path)
	default:
		at = d.nextPath
		d.paths[at], d.nextPath = path, (at+1)%mostPaths
	}
	return d.origin() + entrance + d.token + "/" + strconv.Itoa(at)
}

func (d *door) invitedTo(number string) (string, bool) {
	at, err := strconv.Atoi(number)
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if err != nil || at < 0 || at >= len(d.paths) {
		return "", false
	}
	return d.paths[at], true
}

func (d *door) greet(ctx context.Context, connection net.Conn) context.Context {
	isExpected := sync.OnceValue(func() bool {
		asking, cancel := context.WithTimeout(ctx, askingTimeout)
		defer cancel()
		caller, err := d.tailnet.Resolve(asking, connection.RemoteAddr().String())
		return err == nil && caller.DeviceID != "" && caller.DeviceID == d.deviceID
	})
	go func() {
		if !isExpected() {
			_ = connection.Close()
		}
	}()
	return context.WithValue(ctx, visitorKey{}, isExpected)
}

func (d *door) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	isExpected, isKnown := request.Context().Value(visitorKey{}).(func() bool)
	if !isKnown || !isExpected() {
		panic(http.ErrAbortHandler)
	}
	if !isFrom(request, d.origin()) {
		http.Error(response, notInvited, http.StatusForbidden)
		return
	}
	if invitation, isEntering := strings.CutPrefix(request.URL.Path, entrance); isEntering {
		d.admit(response, request, invitation)
		return
	}
	if !d.hasPass(request) {
		http.Error(response, notInvited, http.StatusForbidden)
		return
	}
	d.use()
	d.proxy.ServeHTTP(response, request)
}

func (d *door) admit(response http.ResponseWriter, request *http.Request, invitation string) {
	token, number, _ := strings.Cut(invitation, "/")
	path, isInvited := d.invitedTo(number)
	if !d.isToken(token) || !isInvited {
		http.Error(response, notInvited, http.StatusForbidden)
		return
	}
	http.SetCookie(response, &http.Cookie{Name: d.cookieName(), Value: d.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(response, request, path, http.StatusSeeOther)
}

func (d *door) isToken(given string) bool {
	return subtle.ConstantTimeCompare([]byte(given), []byte(d.token)) == 1
}

func (d *door) cookieName() string {
	return cookiePrefix + strconv.Itoa(int(d.address.Port()))
}

func (d *door) hasPass(request *http.Request) bool {
	pass, err := request.Cookie(d.cookieName())
	return err == nil && d.isToken(pass.Value)
}

func isFrom(request *http.Request, own string) bool {
	named := request.Header.Values("Origin")
	if len(named) == 0 {
		return request.Header.Get("Upgrade") == ""
	}
	return len(named) == 1 && named[0] == own
}

func (d *door) origin() string {
	return "http://" + d.address.String()
}

func (d *door) localOrigin() string {
	return "http://" + net.JoinHostPort(usualHostName, strconv.Itoa(int(d.port)))
}

func (d *door) rewrite(request *httputil.ProxyRequest) {
	local := net.JoinHostPort(usualHostName, strconv.Itoa(int(d.port)))
	request.Out.URL.Scheme, request.Out.URL.Host, request.Out.Host = "http", local, local
	for _, name := range []string{"Origin", "Referer"} {
		if rest, isOwn := strings.CutPrefix(request.In.Header.Get(name), d.origin()); isOwn {
			request.Out.Header.Set(name, d.localOrigin()+rest)
		}
	}
	d.cookies.keepOwn(request.Out.Header)
}

func (d *door) guard(response *http.Response) error {
	d.cookies.note(response.Header)
	response.Header.Set("Cross-Origin-Resource-Policy", "same-origin")
	response.Header.Add("Content-Security-Policy", "frame-ancestors 'self'")
	d.keepInside(response)
	return nil
}

func (d *door) keepInside(response *http.Response) {
	target, err := url.Parse(response.Header.Get("Location"))
	if err == nil && target.Port() == strconv.Itoa(int(d.port)) && isThisComputer(target.Hostname()) {
		target.Scheme, target.Host = "http", d.address.String()
		response.Header.Set("Location", target.String())
	}
}

func isThisComputer(host string) bool {
	address, err := netip.ParseAddr(host)
	return host == usualHostName || err == nil && (address.IsLoopback() || address.IsUnspecified())
}

func (d *door) explain(response http.ResponseWriter, _ *http.Request, _ error) {
	http.Error(response, notRunning, http.StatusBadGateway)
}

func (d *door) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	place, err := placeOf(ctx, d.places, d.port)
	if err != nil {
		return nil, err
	}
	return (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", place.String())
}

func (d *door) press() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.pressed = time.Now()
	d.used = d.pressed
}

func (d *door) use() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.used = time.Now()
}

func (d *door) unusedFor() time.Duration {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return time.Since(d.used)
}

func (d *door) staysFor(idle, longest time.Duration) time.Duration {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return min(idle-time.Since(d.used), longest-time.Since(d.pressed))
}
