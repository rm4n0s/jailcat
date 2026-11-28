package ui

import (
	"strconv"

	m "github.com/rm4n0s/glutter/material"

	"github.com/rm4n0s/jailcat/internal/apps"
	"github.com/rm4n0s/jailcat/internal/store"
)

// Texts of the Installed tab (SPEC §5).
const (
	// appsTabText and installedTabText are the names of the two tabs of the left pane.
	appsTabText      = "Apps"
	installedTabText = "Installed"
	// noInstalledText stands in for the list when no build is installed.
	noInstalledText = "You have not installed any sandboxes yet."
	// readingBuildsText stands in for the list while the builds are being read.
	readingBuildsText = "Reading your sandboxes…"
	// appNotFoundText is the chip of a build whose app the scan did not find.
	appNotFoundText = "app not found"
)

// installedTabLabel is the name of the Installed tab, with the number of installed builds
// when there are any.
func installedTabLabel(n int) string {
	if n == 0 {
		return installedTabText
	}
	return installedTabText + " (" + strconv.Itoa(n) + ")"
}

// InstalledListOpts are the optional parameters of [NewInstalledList].
type InstalledListOpts struct {
	// Key is the key of the widget.
	Key m.Key
	// Apps are the apps of the last scan, to find the app of each build.
	Apps []apps.App
	// Running is the version of the firejail installed now, "" when it is not known: a build
	// made with another version shows "firejail updated" (SPEC §13.3).
	Running string
	// BaseGone holds the ID of the builds whose base profile file is gone (SPEC §13.3).
	BaseGone map[int64]bool
	// Loading is true while the builds have not been read yet.
	Loading bool
	// Error is a message for the user, in plain words, when the builds could not be read.
	Error string
	// Selected is the ID of the build open in the editor, or 0.
	Selected int64
	// OnSelect is called with the build the user taps and its app. found is false when the
	// scan did not find the app: the app is then made from the build ([appOfBuild]).
	OnSelect func(b store.Build, app apps.App, found bool)
}

// InstalledList is the Installed tab of the left pane (SPEC §5): one row for each build
// that is installed now, read from the database, whether or not the scan finds its app.
type InstalledList struct {
	m.StatelessWidget
	backend Backend
	builds  []store.Build
	o       InstalledListOpts
}

// NewInstalledList creates the list of the installed builds. backend draws the icons;
// builds are the installed ones ([InstalledBuilds]), in the order to show them.
func NewInstalledList(backend Backend, builds []store.Build, opts ...InstalledListOpts) *InstalledList {
	var o InstalledListOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	return &InstalledList{StatelessWidget: m.NewStatelessWidgetBase(m.WidgetOpts{Key: o.Key}), backend: backend, builds: builds, o: o}
}

// Builds are the builds the list shows.
func (w *InstalledList) Builds() []store.Build { return w.builds }

// Build builds the list.
func (w *InstalledList) Build(bc m.BuildContext) m.Widget {
	var body m.Widget
	switch {
	case len(w.builds) > 0:
		body = m.NewListViewBuilder(func(bc m.BuildContext, i int) m.Widget {
			if i >= len(w.builds) {
				return nil
			}
			b := w.builds[i]
			app, found := appOfBuild(w.o.Apps, b)
			return NewInstalledRow(w.backend, b, app, InstalledRowOpts{
				Key:         m.NewValueKey("build:" + b.SandboxName),
				Selected:    b.ID == w.o.Selected,
				AppNotFound: !found,
				Updated:     firejailUpdatedFor(b.FirejailVersion, w.o.Running),
				BaseGone:    w.o.BaseGone[b.ID],
				OnTap: func() {
					if w.o.OnSelect != nil {
						w.o.OnSelect(b, app, found)
					}
				},
			})
		}, m.ListViewOpts{ItemCount: m.Some(len(w.builds)), ItemExtent: m.Some(rowExtent)})
	case w.o.Error != "":
		body = m.NewAlign(notice(bc, w.o.Error), m.AlignOpts{Alignment: m.AlignmentTopCenter})
	case w.o.Loading:
		body = centeredText(bc, readingBuildsText)
	default:
		body = centeredText(bc, noInstalledText)
	}
	children := []m.Widget{}
	if w.o.Error != "" && len(w.builds) > 0 {
		children = append(children, notice(bc, w.o.Error))
	}
	children = append(children, m.NewExpanded(body))
	return m.NewColumn(children, m.ColumnOpts{CrossAxisAlignment: m.CrossAxisAlignmentStretch})
}

// InstalledRowOpts are the optional parameters of [NewInstalledRow].
type InstalledRowOpts struct {
	// Key is the key of the widget.
	Key m.Key
	// Selected highlights the row.
	Selected bool
	// AppNotFound shows the "app not found" chip: the scan did not find the build's app.
	AppNotFound bool
	// Updated shows the "firejail updated" chip (SPEC §13.3).
	Updated bool
	// BaseGone shows the "base profile missing" chip (SPEC §13.3).
	BaseGone bool
	// OnTap is called when the row is tapped.
	OnTap func()
}

// InstalledRow is one row of the Installed tab: the app's icon, the app's name, the
// sandbox name under it, and chips for what is wrong with the build.
type InstalledRow struct {
	m.StatelessWidget
	backend Backend
	build   store.Build
	app     apps.App
	o       InstalledRowOpts
}

// NewInstalledRow creates the row of build, whose app is app. backend draws the icon.
func NewInstalledRow(backend Backend, build store.Build, app apps.App, opts ...InstalledRowOpts) *InstalledRow {
	var o InstalledRowOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	return &InstalledRow{StatelessWidget: m.NewStatelessWidgetBase(m.WidgetOpts{Key: o.Key}), backend: backend, build: build, app: app, o: o}
}

// SandboxBuild is the build the row shows.
func (w *InstalledRow) SandboxBuild() store.Build { return w.build }

// Build builds the row.
func (w *InstalledRow) Build(bc m.BuildContext) m.Widget {
	scheme := m.ThemeOf(bc).ColorScheme
	var specs []badgeSpec
	if w.o.AppNotFound {
		specs = append(specs, badgeSpec{appNotFoundText, scheme.ErrorContainer(), scheme.OnErrorContainer()})
	}
	if w.o.Updated {
		specs = append(specs, badgeSpec{firejailUpdatedText, scheme.TertiaryContainer(), scheme.OnTertiaryContainer()})
	}
	if w.o.BaseGone {
		specs = append(specs, badgeSpec{baseMissingText, scheme.ErrorContainer(), scheme.OnErrorContainer()})
	}
	return m.NewListTile(m.ListTileOpts{
		Leading:           NewAppIcon(w.backend, w.app),
		Title:             m.NewText(w.app.Name, m.TextOpts{MaxLines: m.Some(1), Overflow: m.TextOverflowEllipsis}),
		Subtitle:          m.NewText(w.build.SandboxName, m.TextOpts{MaxLines: m.Some(1), Overflow: m.TextOverflowEllipsis}),
		Trailing:          badgeColumn(bc, specs),
		Selected:          w.o.Selected,
		SelectedTileColor: m.Some(scheme.SecondaryContainer()),
		SelectedColor:     m.Some(scheme.OnSecondaryContainer()),
		OnTap:             w.o.OnTap,
		ContentPadding:    m.NewEdgeInsetsSymmetric(0, 12),
	})
}
