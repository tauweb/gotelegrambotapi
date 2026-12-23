package bot

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type Handler func(*Context) error
type Hook = func(context.Context) error

// App collects routes before Handler or Start. Use Register for live changes.
type App struct {
	live liveRoutes
	*RouteGroup
	menu                         []*CommandRegistration
	syncMenus                    []MenuOptions
	Username                     string
	PollOptions                  updates.PollOptions
	ShutdownTimeout              time.Duration
	AskTimeout                   time.Duration
	client                       *api.Client
	routes                       []Route
	exact, general               []Route
	commands, callbacks, replies map[string]updates.Handler
	unknown, fallback            updates.Handler
	seen                         map[string]bool
	middleware                   []Middleware
	start, shutdown              []Hook
	onError                      func(*Context, error)
	err                          error
}

// New prepares an app without network calls.
func New(client *api.Client) *App {
	a := &App{
		client: client, seen: make(map[string]bool),
		commands:    make(map[string]updates.Handler),
		callbacks:   make(map[string]updates.Handler),
		replies:     make(map[string]updates.Handler),
		PollOptions: updates.DefaultPollOptions(), ShutdownTimeout: 10 * time.Second,
	}
	a.RouteGroup = &RouteGroup{app: a}
	return a
}
func (a *App) Use(m ...Middleware)             { a.middleware = append(a.middleware, m...) }
func (a *App) OnStart(h Hook)                  { a.start = append(a.start, h) }
func (a *App) OnShutdown(h Hook)               { a.shutdown = append(a.shutdown, h) }
func (a *App) OnError(h func(*Context, error)) { a.onError = h }

func (g *RouteGroup) add(key string, match Filter, h Handler) {
	a := g.app
	if a.err != nil {
		return
	}
	name, isCommand := strings.CutPrefix(key, "command:")
	if h == nil || a.seen[key] || (isCommand && a.commands[name] != nil) {
		a.err = fmt.Errorf("bot: duplicate route or missing handler for %s", key)
		return
	}
	if !isCommand {
		a.seen[key] = true
	}
	handle := routeHandler(a.client, h, g.stack)
	if handle == nil {
		a.err = errors.New("bot: route middleware returned nil")
		return
	}
	switch key {
	case "text", "media", "callback", "edited":
		a.general = append(a.general, Route{Match: match, Handle: handle})
	case "unknown":
		a.unknown = handle
	case "fallback":
		a.fallback = handle
	default:
		if name, ok := strings.CutPrefix(key, "reply:"); ok {
			a.replies[name] = handle
			return
		}
		if name, ok := strings.CutPrefix(key, "callback:"); ok {
			a.callbacks[name] = handle
			return
		}
		if key == "channelEdit" || key == "Animation" {
			a.exact = append(a.exact, Route{Match: match, Handle: handle})
			return
		}
		if isCommand {
			a.commands[name] = handle
			return
		}
		a.routes = append(a.routes, Route{Match: match, Handle: handle})
	}
}
func (g *RouteGroup) Command(name string, h Handler, m ...Middleware) *CommandRegistration {
	r := &CommandRegistration{name: name}
	if !commandName.MatchString(name) {
		g.app.err = fmt.Errorf("bot: invalid command %q", name)
		return r
	}
	g.Group(m...).add("command:"+name, nil, h)
	g.app.menu = append(g.app.menu, r)
	return r
}

// Callback matches an exact action ID or its colon-separated arguments.
func (g *RouteGroup) Callback(id string, h Handler, m ...Middleware) {
	g.Button(keyboard.Action(id, id), h, m...)
}
func (g *RouteGroup) Button(b keyboard.ButtonAction, h Handler, m ...Middleware) {
	if _, err := b.WithData(); err != nil {
		g.app.err = err
		return
	}
	g.Group(m...).add("callback:"+b.ID(), nil, h)
}
func (g *RouteGroup) OnText(h Handler, m ...Middleware) {
	g.Group(m...).add("text", func(u *models.Update) bool {
		if u.Message == nil || u.Message.Text == nil {
			return false
		}
		_, cmd := ParseCommand(u.Message)
		return !cmd
	}, h)
}
func (g *RouteGroup) OnPhoto(h Handler, m ...Middleware) {
	g.Group(m...).add("photo", func(u *models.Update) bool { return u.Message != nil && u.Message.Photo != nil }, h)
}
func (g *RouteGroup) OnDocument(h Handler, m ...Middleware) {
	g.Group(m...).add("document", func(u *models.Update) bool { return u.Message != nil && u.Message.Document != nil }, h)
}
func (g *RouteGroup) OnUnknownCommand(h Handler, m ...Middleware) {
	g.Group(m...).add("unknown", nil, h)
}
func (g *RouteGroup) OnUnhandled(h Handler, m ...Middleware) { g.Group(m...).add("fallback", nil, h) }

// Handler validates registrations and builds a reusable delivery handler.
// Named routes precede unknown commands and the catch-all fallback.
func (a *App) Handler() (updates.Handler, error) {
	if a.err != nil {
		return nil, a.err
	}
	if a.client == nil {
		return nil, errors.New("bot: missing client")
	}
	if len(a.syncMenus) > 0 {
		if _, err := a.menuParams(); err != nil {
			return nil, err
		}
	}
	for _, m := range a.middleware {
		if m == nil {
			return nil, errors.New("bot: nil middleware")
		}
	}
	routes := make([]Route, 0, len(a.routes)+2)
	username, commands := a.Username, maps.Clone(a.commands)
	unknown, fallback := a.unknown, a.fallback
	callbacks, replies := maps.Clone(a.callbacks), maps.Clone(a.replies)
	routes = append(routes, a.exact...)
	routes = append(routes, a.routes...)
	routes = append(routes, a.general...)
	if fallback != nil {
		routes = append(routes, Route{Handle: fallback})
	}
	router, err := NewRouter(routes...)
	if err != nil {
		return nil, err
	}
	if a.AskTimeout < 0 {
		return nil, errors.New("bot: negative Ask timeout")
	}
	dialogs := &dialogs{timeout: a.AskTimeout}
	if dialogs.timeout == 0 {
		dialogs.timeout = 5 * time.Minute
	}
	// Snapshot named routes once. Keep the ordered Router for overlapping event filters.
	route := func(ctx context.Context, u *models.Update) error {
		if u == nil {
			return nil
		}
		unmatchedCommand := false
		if m := u.Message; m != nil && m.Text != nil {
			if cmd, ok := ParseCommand(m); ok {
				if cmd.Username == "" || strings.EqualFold(cmd.Username, username) {
					if h := commands[cmd.Name]; h != nil {
						return h(ctx, u)
					}
					unmatchedCommand = true
				}
			} else if h := replies[*m.Text]; h != nil {
				return h(ctx, u)
			}
		}
		if q := u.CallbackQuery; q != nil && q.Data != nil {
			id, args, hasArgs := strings.Cut(*q.Data, ":")
			if h := callbacks[id]; h != nil && (!hasArgs || args != "") {
				return h(ctx, u)
			}
		}
		if matched, err := a.live.dispatch(ctx, u); matched {
			return err
		}
		if unmatchedCommand && unknown != nil {
			return unknown(ctx, u)
		}
		return router.Handle(ctx, u)
	}
	state := &dispatchState{app: a, commands: commands}
	dispatch := func(ctx context.Context, u *models.Update) error {
		return dialogs.handle(dispatchKey.With(ctx, state), u, route, username)
	}
	next := Chain(dispatch, a.middleware...)
	if next == nil {
		return nil, errors.New("bot: global middleware returned nil")
	}
	observe, client := a.onError, a.client
	if observe == nil {
		return next, nil
	}
	return func(ctx context.Context, u *models.Update) error {
		err := next(ctx, u)
		if err != nil {
			observe(&Context{Context: ctx, Client: client, Update: u}, err)
		}
		return err
	}, nil
}

// Start polls from offset zero. Use Handler and PollFromCursor for durable offsets.
func (a *App) Start(ctx context.Context) error {
	handle, err := a.Handler()
	if err != nil {
		return err
	}
	for _, h := range a.start {
		if h == nil {
			return errors.New("bot: nil startup hook")
		}
	}
	return Run(ctx, a.ShutdownTimeout, func(run context.Context) error {
		for _, h := range a.start {
			if err := h(run); err != nil {
				return err
			}
		}
		for _, opts := range a.syncMenus {
			if err := a.PublishCommands(run, opts); err != nil {
				return err
			}
		}
		_, err := updates.Poll(run, a.client, 0, a.PollOptions, handle)
		return err
	}, a.shutdown...)
}
