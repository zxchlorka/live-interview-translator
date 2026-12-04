// Package app holds the Wails bindings exposed to the frontend.
package app

import "context"

type App struct {
	ctx context.Context
}

func New() *App { return &App{} }

// Startup is called by Wails when the window is ready.
func (a *App) Startup(ctx context.Context) { a.ctx = ctx }
