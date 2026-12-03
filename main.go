package main

import (
	"os"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

var algs = []Algorithm{AlgMD5, AlgSHA1, AlgSHA256, AlgSHA384, AlgSHA512, AlgSHA3_256, AlgSHA3_384, AlgSHA3_512}

func Activate(app *gtk.Application) {
	win := adw.NewApplicationWindow(app)

	win.SetTitle("Hasher")
	win.SetDefaultSize(600, 600)

	toolbarView := adw.NewToolbarView()

	headerBar := adw.NewHeaderBar()
	toolbarView.AddTopBar(&headerBar.Widget)

	page := adw.NewPreferencesPage()

	algGroup := adw.NewPreferencesGroup()
	algGroup.SetTitle("Algorithm Settings")

	algComboRow := adw.NewComboRow()
	algComboRow.SetTitle("Algorithm")

	algNames := make([]string, len(algs))
	for i, alg := range algs {
		algNames[i] = string(alg)
	}
	algModel := gtk.NewStringList(algNames)

	algComboRow.SetModel(algModel)

	hmacExpander := adw.NewExpanderRow()
	hmacExpander.SetTitle("Enable HMAC")
	hmacExpander.SetShowEnableSwitch(true)
	hmacExpander.SetEnableExpansion(false)

	keyRow := adw.NewPasswordEntryRow()
	keyRow.SetTitle("Secret Key")
	hmacExpander.AddRow(&keyRow.Widget)

	algGroup.Add(&algComboRow.Widget)
	algGroup.Add(&hmacExpander.Widget)

	inputGroup := adw.NewPreferencesGroup()
	outputGroup := adw.NewPreferencesGroup()

	page.Add(algGroup)
	page.Add(inputGroup)
	page.Add(outputGroup)

	toolbarView.SetContent(&page.Widget)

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
