package main

import (
	"os"
	"strings"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gdk"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/gobject"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

var selectedFile string
var algs = []Algorithm{AlgMD5, AlgSHA1, AlgSHA224, AlgSHA256, AlgSHA384, AlgSHA512, AlgSHA3_224, AlgSHA3_256, AlgSHA3_384, AlgSHA3_512}

func Activate(app *gtk.Application) {
	win := adw.NewApplicationWindow(app)

	win.SetTitle("Hasher")
	win.SetDefaultSize(600, 530)
	win.SetSizeRequest(450, 530)

	toolbarView := adw.NewToolbarView()

	headerBar := adw.NewHeaderBar()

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

	expandFnc := func(_ gobject.Object, _ uintptr) {
		if hmacExpander.GetExpanded() {
			win.SetDefaultSize(600, 590)
			win.SetSizeRequest(450, 590)
		} else {
			win.SetDefaultSize(600, 530)
			win.SetSizeRequest(450, 530)
		}
	}
	hmacExpander.ConnectNotify(&expandFnc)

	keyRow := adw.NewPasswordEntryRow()
	keyRow.SetTitle("Secret Key")
	hmacExpander.AddRow(&keyRow.Widget)

	algGroup.Add(&algComboRow.Widget)
	algGroup.Add(&hmacExpander.Widget)

	inputGroup := adw.NewPreferencesGroup()
	inputGroup.SetTitle("Input")

	modeBox := gtk.NewBox(gtk.OrientationHorizontalValue, 8)
	modeBox.SetValign(gtk.AlignCenterValue)

	modeLabel := gtk.NewLabel("File Mode")
	fileSwitch := gtk.NewSwitch()
	fileSwitch.SetValign(gtk.AlignCenterValue)

	modeBox.Append(&modeLabel.Widget)
	modeBox.Append(&fileSwitch.Widget)

	inputGroup.SetHeaderSuffix(&modeBox.Widget)

	textRow := adw.NewEntryRow()
	textRow.SetTitle("Input text")

	fileRow := adw.NewActionRow()
	fileRow.SetTitle("Input file")
	fileRow.SetSubtitle("No file chosen")

	browseBtn := gtk.NewButtonWithLabel("Browse...")
	browseBtn.SetValign(gtk.AlignCenterValue)
	fileRow.AddSuffix(&browseBtn.Widget)

	textList := gtk.NewListBox()
	textList.AddCssClass("boxed-list")
	textList.Append(&textRow.Widget)

	fileList := gtk.NewListBox()
	fileList.AddCssClass("boxed-list")
	fileList.Append(&fileRow.Widget)

	inputStack := gtk.NewStack()
	inputStack.SetTransitionType(gtk.StackTransitionTypeCrossfadeValue)
	inputStack.SetTransitionDuration(200)

	inputStack.AddNamed(&textList.Widget, "text")
	inputStack.AddNamed(&fileList.Widget, "file")
	inputStack.SetVisibleChildName("text")

	inputGroup.Add(&inputStack.Widget)

	fileModeFnc := func(_ gobject.Object, _ uintptr) {
		if fileSwitch.GetActive() {
			inputStack.SetVisibleChildName("file")
		} else {
			inputStack.SetVisibleChildName("text")
		}
	}

	fileSwitch.ConnectNotify(&fileModeFnc)

	browseFnc := func(gtk.Button) {
		dialog := gtk.NewFileDialog()
		dialog.SetTitle("Choose a File")

		var cb gio.AsyncReadyCallback
		cb = func(_ uintptr, res uintptr, _ uintptr) {
			asyncRes := &gio.AsyncResultBase{Ptr: res}
			file, err := dialog.OpenFinish(asyncRes)
			if err != nil {
				return
			}

			selectedFile = file.GetPath()
			fileRow.SetSubtitle(file.GetBasename())

			filePtr := gobject.Object{Ptr: file.Ptr}
			filePtr.Unref()
		}

		dialog.Open(&win.Window, nil, &cb, 0)
	}

	browseBtn.ConnectClicked(&browseFnc)

	outputGroup := adw.NewPreferencesGroup()
	outputGroup.SetTitle("Output")

	resultRow := adw.NewActionRow()
	resultRow.SetSubtitle("Hash result")
	resultRow.SetSubtitleSelectable(false)

	copyBtn := gtk.NewButtonFromIconName("edit-copy-symbolic")
	copyBtn.SetValign(gtk.AlignCenterValue)
	copyBtn.SetTooltipText("Copy hash")

	copyFnc := func(gtk.Button) {
		clipboard := gdk.DisplayGetDefault().GetClipboard()
		clipboard.SetText(resultRow.GetSubtitle())
	}
	copyBtn.ConnectClicked(&copyFnc)

	resultRow.AddSuffix(&copyBtn.Widget)
	outputGroup.Add(&resultRow.Widget)

	page.Add(algGroup)
	page.Add(inputGroup)
	page.Add(outputGroup)

	computeBtn := gtk.NewButtonWithLabel("Compute")

	computeFnc := func(gtk.Button) {
		alg := algs[algComboRow.GetSelected()]

		var key []byte
		if hmacExpander.GetEnableExpansion() {
			key = []byte(keyRow.GetText())
		}

		var output string
		var err error

		if fileSwitch.GetActive() {
			if selectedFile == "" {
				resultRow.SetSubtitle("Error: please choose a file first")
				return
			}
			f, openErr := os.Open(selectedFile)
			if openErr != nil {
				resultRow.SetSubtitle("Error: " + openErr.Error())
				return
			}

			output, err = ComputeHash(alg, f, key, hmacExpander.GetEnableExpansion())

			f.Close()
		} else {
			output, err = ComputeHash(alg, strings.NewReader(textRow.GetText()), key, hmacExpander.GetEnableExpansion())
		}

		if err != nil {
			resultRow.SetSubtitle("Error: " + err.Error())
			return
		}

		output = strings.ToUpper(output)

		resultRow.SetSubtitle(output)
	}

	computeBtn.ConnectClicked(&computeFnc)
	headerBar.PackEnd(&computeBtn.Widget)

	toolbarView.AddTopBar(&headerBar.Widget)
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
