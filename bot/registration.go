package bot

import (
	"context"
	"errors"
	"slices"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// RouteGroup shares registration with its parent and wraps only its own handlers.
type RouteGroup struct {
	app   *App
	stack []Middleware
}

func (g *RouteGroup) Group(m ...Middleware) *RouteGroup {
	for _, mw := range m {
		if mw == nil {
			g.app.err = errors.New("bot: nil group middleware")
		}
	}
	return &RouteGroup{app: g.app, stack: append(slices.Clone(g.stack), m...)}
}

type CommandRegistration struct {
	name        string
	description *string
}

// Description includes the command in menus. Undescribed commands stay private to routing.
func (r *CommandRegistration) Description(text string) *CommandRegistration {
	r.description = &text
	return r
}

type MenuOptions struct {
	Scope        *models.BotCommandScope
	LanguageCode string
}

// SyncCommands schedules menu replacement at Start, after startup hooks.
func (a *App) SyncCommands(options ...MenuOptions) {
	if len(options) == 0 {
		options = []MenuOptions{{}}
	}
	a.syncMenus = append(a.syncMenus, options...)
}
func (a *App) menuParams() (*api.SetMyCommandsParams, error) {
	if a.err != nil {
		return nil, a.err
	}
	var entries []CommandRoute
	for _, r := range a.menu {
		if r.description != nil {
			entries = append(entries, CommandRoute{Name: r.name, Description: *r.description, Handle: a.commands[r.name]})
		}
	}
	_, params, err := CommandMenu(a.Username, entries...)
	return params, err
}

// PublishCommands replaces one Telegram menu immediately, including for webhook apps.
func (a *App) PublishCommands(ctx context.Context, opts MenuOptions) error {
	if a.client == nil {
		return errors.New("bot: missing client")
	}
	p, err := a.menuParams()
	if err != nil {
		return err
	}
	p.Scope = opts.Scope
	if opts.LanguageCode != "" {
		p.LanguageCode = &opts.LanguageCode
	}
	ok, err := a.client.SetMyCommands(ctx, p)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("bot: Telegram rejected command menu")
	}
	return nil
}
