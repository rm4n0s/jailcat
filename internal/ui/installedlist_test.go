package ui

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/glutter/gluttertest"
	m "github.com/rm4n0s/glutter/material"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/rm4n0s/jailcat/internal/apps"
	"github.com/rm4n0s/jailcat/internal/store"
)

// installedRows are the sandbox names of the rows the Installed tab has, in order.
func (p *page) installedRows() []string {
	p.t.Helper()
	list := gluttertest.WidgetAs[*InstalledList](p.ts, gluttertest.ByType[*InstalledList]())
	var out []string
	for _, b := range list.Builds() {
		out = append(out, b.SandboxName)
	}
	return out
}

// openInstalled shows the Installed tab.
func (p *page) openInstalled() {
	p.t.Helper()
	p.tap("tab:installed")
}

// installedRowHas reports whether the row of the sandbox in the Installed tab shows the text.
func (p *page) installedRowHas(sandbox, text string) bool {
	return p.ts.Exists(gluttertest.Descendant(key("build:"+sandbox), gluttertest.ByText(text)))
}

func TestInstalledTabListsInstalledBuilds(t *testing.T) {
	backend := fixtureBackend(t)
	built := time.Date(2026, 10, 21, 9, 0, 0, 0, time.UTC)
	backend.set(func(f *fakeBackend) {
		f.builds = append(f.builds,
			// Never built: a draft.
			store.Build{ID: 4, SandboxName: "firejail-calculator", AppKind: store.AppKindDesktop, DesktopFileID: "Calculator.desktop"},
			// Built, then uninstalled with its settings kept.
			store.Build{ID: 5, SandboxName: "firejail-gimp", AppKind: store.AppKindDesktop, DesktopFileID: "GIMP.desktop", BuiltAt: &built},
		)
	})
	p := newPage(t, backend)
	p.ready()

	if !p.text(installedTabLabel(3)) || installedTabLabel(3) != "Installed (3)" {
		t.Errorf("the tab is not labelled %q", installedTabLabel(3))
	}
	// The Built filter is gone: the installed builds have their own tab.
	if p.ts.Exists(gluttertest.ByText("Built")) {
		t.Error("the Built filter is still shown")
	}
	p.openInstalled()
	want := []string{"firejail-firefox", "firejail-firefox-2", "firejail-code"}
	if got := p.installedRows(); !equalStrings(got, want) {
		t.Errorf("rows = %q, want %q", got, want)
	}
	for _, row := range []struct{ sandbox, app string }{
		{"firejail-firefox", "Firefox"}, {"firejail-firefox-2", "Firefox"}, {"firejail-code", "Visual Studio Code"},
	} {
		if !p.installedRowHas(row.sandbox, row.app) || !p.installedRowHas(row.sandbox, row.sandbox) {
			t.Errorf("the row of %s does not show %q and its sandbox name", row.sandbox, row.app)
		}
		if p.installedRowHas(row.sandbox, appNotFoundText) {
			t.Errorf("the row of %s says its app is not found", row.sandbox)
		}
	}
	// The app list is out of sight.
	if p.ts.Exists(gluttertest.ByText("Calculator")) {
		t.Error("the app list is still shown")
	}
	p.tap("tab:apps")
	if !p.ts.Exists(gluttertest.ByText("Calculator")) {
		t.Error("the app list does not come back")
	}
}

func TestInstalledTabEmptyAndFailed(t *testing.T) {
	tests := []struct {
		name      string
		builds    []store.Build
		buildsErr error
		label     string
		text      string
	}{
		{"no builds", nil, nil, "Installed", noInstalledText},
		{"only a draft", []store.Build{{ID: 4, SandboxName: "firejail-calculator", AppKind: store.AppKindDesktop, DesktopFileID: "Calculator.desktop"}},
			nil, "Installed", noInstalledText},
		{"the builds cannot be read", nil, errors.New("DatabaseQueryFailed", "the disk is gone"), "Installed", buildsFailedText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := fixtureBackend(t)
			backend.set(func(f *fakeBackend) { f.builds, f.buildsErr = tt.builds, tt.buildsErr })
			p := newPage(t, backend)
			p.ready()
			if !p.ts.Exists(gluttertest.Descendant(key("tab:installed"), gluttertest.ByText(tt.label))) {
				t.Errorf("the tab is not labelled %q", tt.label)
			}
			p.openInstalled()
			if len(p.installedRows()) != 0 || !p.ts.Exists(gluttertest.Descendant(gluttertest.ByType[*InstalledList](), gluttertest.ByText(tt.text))) {
				t.Errorf("rows = %q; the text %q is missing", p.installedRows(), tt.text)
			}
		})
	}
}

func TestInstalledTabWhenTheScanFails(t *testing.T) {
	backend := fixtureBackend(t)
	backend.set(func(f *fakeBackend) { f.scanErr = errors.New("ScanFailed", "no folders") })
	p := newPage(t, backend)
	p.ready()
	p.openInstalled()
	// The builds come from the database: they are listed, though no app is known.
	want := []string{"firejail-firefox", "firejail-firefox-2", "firejail-code"}
	if got := p.installedRows(); !equalStrings(got, want) {
		t.Errorf("rows = %q, want %q", got, want)
	}
	if !p.installedRowHas("firejail-code", appNotFoundText) {
		t.Error("the row does not say the app is not found")
	}
}

func TestInstalledTabOpensTheBuild(t *testing.T) {
	backend := fixtureBackend(t)
	p := newPage(t, backend)
	p.ready()
	p.openInstalled()
	p.tap("build:firejail-firefox-2")
	e := p.editorReady()
	// Firefox has two builds, but no chooser asks which: the row is one build.
	if p.ts.Exists(gluttertest.ByType[*BuildChooserDialog]()) {
		t.Fatal("the chooser of builds is shown")
	}
	if e.Build().ID != 2 || e.App().Name != "Firefox" {
		t.Errorf("the editor has build %d of %q, want build 2 of Firefox", e.Build().ID, e.App().Name)
	}
	if row := gluttertest.WidgetAs[*InstalledRow](p.ts, key("build:firejail-firefox-2")); !row.o.Selected {
		t.Error("the row of the open build is not selected")
	}
	if !p.enabled("button:build") || !p.enabled("button:try") || !p.enabled("button:uninstall") {
		t.Error("Install, Try or Uninstall does not work for a build whose app is there")
	}
	if p.text(appMissingText) {
		t.Error("the editor says the app is missing")
	}

	// Tapping the same row again does not open it again.
	lookups := backend.lookups
	p.tap("build:firejail-firefox-2")
	p.ts.Pump()
	if p.home().editor != e || backend.lookups != lookups {
		t.Error("the open build was opened again")
	}
	// Another build of the same app opens at once.
	p.tap("build:firejail-firefox")
	p.waitFor("the other build", func() bool { h := p.home(); return h.editor != nil && h.editor.Build().ID == 1 })
}

func TestInstalledTabAppNotFound(t *testing.T) {
	built := time.Date(2026, 10, 21, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		build   store.Build
		appName string
		kind    apps.Kind
	}{
		{"a menu app", store.Build{ID: 9, SandboxName: "firejail-gone", AppKind: store.AppKindDesktop, DesktopFileID: "gone.desktop",
			BinaryPath: "/opt/gone/gone", BuiltAt: &built, Installed: true, FirejailVersion: "0.9.80"}, "gone", apps.KindDesktop},
		{"a binary of a folder not on $PATH", store.Build{ID: 9, SandboxName: "firejail-tool", AppKind: store.AppKindBinary,
			BinaryPath: "/home/u/go/bin/tool", BuiltAt: &built, Installed: true, FirejailVersion: "0.9.80"}, "tool", apps.KindBinary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend := fixtureBackend(t)
			backend.set(func(f *fakeBackend) { f.builds = append(f.builds, tt.build) })
			p := newPage(t, backend)
			p.ready()
			p.openInstalled()
			sandbox := tt.build.SandboxName
			p.waitFor("the row", func() bool { return p.ts.Exists(key("build:" + sandbox)) })
			if !p.installedRowHas(sandbox, appNotFoundText) || !p.installedRowHas(sandbox, tt.appName) {
				t.Errorf("the row does not show %q and %q", appNotFoundText, tt.appName)
			}

			p.tap("build:" + sandbox)
			e := p.editorReady()
			if e.Build().ID != 9 || e.App().Kind != tt.kind || e.App().Binary != tt.build.BinaryPath {
				t.Errorf("the editor has build %d of %+v", e.Build().ID, e.App())
			}
			if !p.text(appMissingText) {
				t.Error("the editor does not say the app is missing")
			}
			if p.enabled("button:build") || p.enabled("button:try") {
				t.Error("Install or Try works for a build whose app is missing")
			}
			if !p.enabled("button:uninstall") || !p.enabled("button:preview") {
				t.Error("Uninstall or Preview does not work for a build whose app is missing")
			}

			// A new scan does not close the editor: the build is still installed.
			p.home().refresh()
			p.ready()
			if p.home().editor != e || !p.text(appMissingText) {
				t.Error("the editor of the build went away after a scan")
			}

			// Picking an app of the list ends it.
			p.tap("tab:apps")
			p.openApp("Calculator")
			if p.home().appMissing || p.text(appMissingText) {
				t.Error("the app of the list is said to be missing")
			}
		})
	}
}

func TestInstalledTabMarks(t *testing.T) {
	backend := fixtureBackend(t)
	backend.set(func(f *fakeBackend) {
		f.builds[2].FirejailVersion = "0.9.72"
		f.builds[1].BaseProfile = "/nope/firefox.profile"
	})
	p := newPage(t, backend)
	p.ready()
	p.openInstalled()
	marks := []struct {
		sandbox, text string
		want          bool
	}{
		{"firejail-code", firejailUpdatedText, true},
		{"firejail-firefox", firejailUpdatedText, false},
		{"firejail-firefox-2", baseMissingText, true},
		{"firejail-firefox", baseMissingText, false},
	}
	for _, mk := range marks {
		if got := p.installedRowHas(mk.sandbox, mk.text); got != mk.want {
			t.Errorf("the row of %s shows %q = %v, want %v", mk.sandbox, mk.text, got, mk.want)
		}
	}
}

func TestInstalledTabKeepsTheSearchOfTheApps(t *testing.T) {
	p := newPage(t, fixtureBackend(t))
	p.ready()
	p.ts.EnterText(gluttertest.Descendant(gluttertest.ByType[*AppList](), gluttertest.ByType[*m.TextField]()), "fire")
	p.ts.Pump()
	p.ts.Tap(gluttertest.ByText("Binaries"))
	p.ts.Pump()
	p.openInstalled()
	p.tap("tab:apps")
	if got := p.list().search.Text(); got != "fire" {
		t.Errorf("the search is %q, want %q", got, "fire")
	}
}

func TestInstalledTabGetsANewBuild(t *testing.T) {
	backend := fixtureBackend(t)
	p := newPage(t, backend)
	p.ready()
	p.openApp("Calculator")
	p.tap("button:build")
	p.waitOutcome()
	p.waitFor("the new row", func() bool { return p.text(installedTabLabel(4)) })
	p.openInstalled()
	if got := p.installedRows(); len(got) != 4 || got[3] != "firejail-calculator" {
		t.Errorf("rows = %q, want the new build last", got)
	}
}

func TestAppOfBuild(t *testing.T) {
	scanned := []apps.App{
		{ID: "code.desktop", Kind: apps.KindDesktop, Name: "Visual Studio Code", Binary: "/usr/bin/code", BinaryName: "code"},
		{ID: "curl", Kind: apps.KindBinary, Name: "curl", Binary: "/usr/bin/curl", BinaryName: "curl", Terminal: true},
	}
	tests := []struct {
		name  string
		build store.Build
		want  apps.App
		found bool
	}{
		{"a menu app of the scan", store.Build{AppKind: store.AppKindDesktop, DesktopFileID: "code.desktop"}, scanned[0], true},
		{"a binary of the scan", store.Build{AppKind: store.AppKindBinary, BinaryPath: "/usr/bin//curl"}, scanned[1], true},
		{"a menu app that is gone", store.Build{SandboxName: "firejail-x", AppKind: store.AppKindDesktop, DesktopFileID: "x.y.desktop", BinaryPath: "/opt/x/run"},
			apps.App{ID: "x.y.desktop", Kind: apps.KindDesktop, Name: "x.y", Binary: "/opt/x/run", BinaryName: "run"}, false},
		{"a menu app without an ID", store.Build{SandboxName: "firejail-x", AppKind: store.AppKindDesktop, BinaryPath: "/opt/x/run"},
			apps.App{Kind: apps.KindDesktop, Name: "firejail-x", Binary: "/opt/x/run", BinaryName: "run"}, false},
		{"a binary that is gone", store.Build{AppKind: store.AppKindBinary, BinaryPath: "/home/u/bin/tool"},
			apps.App{ID: "tool", Kind: apps.KindBinary, Name: "tool", Binary: "/home/u/bin/tool", BinaryName: "tool", Terminal: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := appOfBuild(scanned, tt.build)
			if found != tt.found || got.ID != tt.want.ID || got.Kind != tt.want.Kind || got.Name != tt.want.Name ||
				got.Binary != tt.want.Binary || got.BinaryName != tt.want.BinaryName || got.Terminal != tt.want.Terminal {
				t.Errorf("appOfBuild = %+v, %v; want %+v, %v", got, found, tt.want, tt.found)
			}
		})
	}
}

// TestInstalledTabAfterRestart installs a build with the real backend and database, closes
// the database, and starts a new window on the same file: the build is in the Installed
// tab, with its app.
func TestInstalledTabAfterRestart(t *testing.T) {
	bs := newBuildSystem(t)
	res := bs.build(t, bs.editor(t, nil))
	if !res.Build.Installed {
		t.Fatalf("the build is not installed: %+v", res.Build)
	}

	// The restart: a second connection to the file, as a new Jailcat would open it.
	st, err := store.Open(context.Background(), bs.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	backend := NewLocalBackend(bs.sys.dirs, st, "", slog.New(slog.NewTextHandler(io.Discard, nil)))

	useLinux(t)
	log := &syncBuffer{}
	ts := gluttertest.New(t, gluttertest.Opts{Size: windowSize, Fonts: []gluttertest.Font{{Family: monoFamily, Data: gomono.TTF}}})
	ts.PumpWidget(NewApp(backend, slog.New(slog.NewTextHandler(log, nil))))
	p := &page{t: t, ts: ts, log: log}
	p.ready()
	p.openInstalled()
	if got := p.installedRows(); !equalStrings(got, []string{"firejail-code"}) {
		t.Fatalf("rows = %q, want the installed build; log:\n%s", got, log.String())
	}
	if p.installedRowHas("firejail-code", appNotFoundText) {
		t.Error("the app of the build is not found after the restart")
	}
	p.tap("build:firejail-code")
	e := p.editorReady()
	if e.Build().ID != res.Build.ID || !e.Build().Installed || filepath.Base(e.App().Binary) != "code" {
		t.Errorf("the editor has build %+v of %+v", e.Build(), e.App())
	}
}
