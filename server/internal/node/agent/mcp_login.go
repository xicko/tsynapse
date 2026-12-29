package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mcpLoginPatience   = 10 * time.Minute
	mcpDeliverPatience = 30 * time.Second
)

var (
	errBadMCPLogin   = nodelink.Errorf(nodelink.CodeInvalid, "this is no MCP server to log in to")
	errMCPLoginOver  = nodelink.Errorf(nodelink.CodeNotFound, "this login is over, begin it again")
	errOtherMCPLogin = nodelink.Errorf(nodelink.CodeInvalid, "this address does not belong to the login that waits")
	errMCPLoginGiven = nodelink.Errorf(nodelink.CodeInvalid, "this login has its address already")
	errMCPLoginNo    = nodelink.Errorf(nodelink.CodeUnavailable, "the MCP server did not accept the login")
	errNoMCPLoginWay = nodelink.Errorf(nodelink.CodeUnavailable, "this MCP server has no login that can be finished from another device")

	mcpLoginAnswers = []string{"code", "state", "iss"}
)

type mcpLogin struct {
	id     string
	agent  string
	name   string
	opened chan struct{}
	back   chan string
	ended  chan struct{}
	stop   context.CancelFunc

	address  string
	redirect *url.URL
	state    string
	failure  error
}

type mcpLogins struct {
	mutex   sync.Mutex
	current *mcpLogin
}

func (l *mcpLogins) replace(next *mcpLogin) {
	l.mutex.Lock()
	previous := l.current
	l.current = next
	l.mutex.Unlock()
	if previous != nil {
		previous.stop()
	}
}

func (l *mcpLogins) named(id string) *mcpLogin {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.current == nil || l.current.id != id {
		return nil
	}
	return l.current
}

func (e *Executor) beginMCPLogin(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentMCPLoginWanted
	if err := json.Unmarshal(body, &request); err != nil || request.Name == "" || len(request.Name) > nodelink.LongestMCPName || request.Name == crew.Name {
		return nil, errBadMCPLogin
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	life, stop := context.WithTimeout(context.WithoutCancel(ctx), mcpLoginPatience)
	login := &mcpLogin{
		id: uuid.NewString(), agent: provider.name(), name: request.Name, stop: stop,
		opened: make(chan struct{}), back: make(chan string, 1), ended: make(chan struct{}),
	}
	e.mcpLogins.replace(login)
	go func() {
		defer stop()
		login.failure = provider.loginToMCP(life, program, os.TempDir(), login)
		close(login.ended)
	}()
	select {
	case <-login.opened:
		return nodelink.AgentMCPLoginBegun{ID: login.id, Address: login.address}, nil
	case <-login.ended:
		return nil, e.mcpLoginProblem(login)
	case <-ctx.Done():
		stop()
		return nil, ctx.Err()
	}
}

func (e *Executor) endMCPLogin(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentMCPLoginBack
	if err := json.Unmarshal(body, &request); err != nil || len(request.Address) > nodelink.LongestMCPAddress {
		return nil, errOtherMCPLogin
	}
	login := e.mcpLogins.named(request.ID)
	if login == nil {
		return nil, errMCPLoginOver
	}
	address, err := login.belongs(request.Address)
	if err != nil {
		return nil, err
	}
	select {
	case <-login.ended:
	default:
		select {
		case login.back <- address:
		default:
			return nil, errMCPLoginGiven
		}
	}
	select {
	case <-login.ended:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if login.failure != nil {
		return nil, e.mcpLoginProblem(login)
	}
	return struct{}{}, nil
}

func (e *Executor) mcpLoginProblem(login *mcpLogin) error {
	err := login.failure
	if known, ok := errors.AsType[*nodelink.Error](err); ok {
		return known
	}
	if errors.Is(err, errTooOld) {
		return nodelink.Errorf(nodelink.CodeUnavailable, "%s on this computer is too old to log in from here", login.agent)
	}
	e.logger.Warn("a login to an MCP server failed", "provider", login.agent, "error", withoutPath(err))
	return errMCPLoginNo
}

func (l *mcpLogin) open(address string) error {
	page, err := url.Parse(address)
	if err != nil || page.Scheme != "https" || page.Host == "" || len(address) > nodelink.LongestMCPAddress {
		return errNoMCPLoginWay
	}
	asked := page.Query()
	redirect, err := url.Parse(asked.Get("redirect_uri"))
	if err != nil || redirect.Scheme != "http" || !isThisComputer(redirect.Hostname()) || asked.Get("state") == "" || asked.Get("code_challenge") == "" {
		return errNoMCPLoginWay
	}
	l.address, l.redirect, l.state = address, redirect, asked.Get("state")
	close(l.opened)
	return nil
}

func isThisComputer(host string) bool {
	address := net.ParseIP(host)
	return host == "localhost" || (address != nil && address.IsLoopback())
}

func (l *mcpLogin) belongs(given string) (string, error) {
	given = strings.TrimSpace(given)
	if !strings.Contains(given, "://") {
		given = "http://" + given
	}
	page, err := url.Parse(given)
	if err != nil || !strings.EqualFold(page.Host, l.redirect.Host) || page.Path != l.redirect.Path {
		return "", errOtherMCPLogin
	}
	told := page.Query()
	if told.Get("state") != l.state || (told.Get("code") == "" && told.Get("error") == "") {
		return "", errOtherMCPLogin
	}
	if told.Get("error") != "" {
		return "", errMCPLoginNo
	}
	kept := l.redirect.Query()
	for _, name := range mcpLoginAnswers {
		if told.Has(name) {
			kept.Set(name, told.Get(name))
		}
	}
	back := *l.redirect
	back.RawQuery = kept.Encode()
	return back.String(), nil
}

func (l *mcpLogin) returned(ctx context.Context) (string, error) {
	select {
	case address := <-l.back:
		return address, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (l *mcpLogin) deliver(ctx context.Context) {
	address, err := l.returned(ctx)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, mcpDeliverPatience)
	defer cancel()
	if err := visitLoopback(ctx, address); err != nil {
		l.stop()
	}
}

func visitLoopback(ctx context.Context, address string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return fmt.Errorf("prepare the way back: %w", err)
	}
	client := http.Client{
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	answer, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("hand the login to the agent: %w", err)
	}
	return answer.Body.Close()
}
