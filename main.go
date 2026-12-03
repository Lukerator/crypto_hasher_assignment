package main

import (
	"os"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

func Activate(app *gtk.Application) {
	win := adw.NewApplicationWindow(app)

	win.SetTitle("Hasher")
	win.SetDefaultSize(600, 400)

	toolbarView := adw.NewToolbarView()

	headerBar := adw.NewHeaderBar()
	toolbarView.AddTopBar(&headerBar.Widget)

	win.SetContent(&toolbarView.Widget)

	win.Present()
}

func main() {
	app := adw.NewApplication("luke.hasher", gio.GApplicationDefaultFlagsValue)
	defer app.Unref()

	actcb := func(gio.Application) {
		Activate(&app.Application)
	}
	app.ConnectActivate(&actcb)

	if code := app.Run(int32(len(os.Args)), os.Args); code != 0 {
		os.Exit(int(code))
	}
}
