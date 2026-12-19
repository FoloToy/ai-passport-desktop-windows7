//go:build windows

package ui

import (
	"context"
	"sort"
	"strconv"
	"time"

	"github.com/FoloToy/ai-passport-desktop/pkg/factory"
	"github.com/FoloToy/ai-passport-desktop/pkg/library"
	"github.com/FoloToy/ai-passport-desktop/pkg/settings"
	"github.com/FoloToy/ai-passport-desktop/pkg/syncer"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/FoloToy/ai-passport-desktop-windows7/internal/i18n"
	"github.com/FoloToy/ai-passport-desktop-windows7/internal/updater"
)

type settingsPage struct {
	a *app

	dir         *walk.LineEdit
	usage       *walk.Label
	data        *walk.Label
	offlineBtn  *walk.PushButton
	syncBar     *walk.ProgressBar
	syncText    *walk.Label
	update      *walk.Label
	checkBtn    *walk.PushButton
	region      *walk.ComboBox
	regionReady bool
	lang        *walk.ComboBox
	langNote    *walk.Label
	langReady   bool
	operatorLbl *walk.Label

	// App self-update check against public TOS CDN releases.json (windows7 product).
	appUpdateBtn      *walk.PushButton
	appDownloadBtn    *walk.PushButton
	appUpdateLabel    *walk.Label
	appUpdateChecking bool
	appUpdateURL      string

	// Hidden batch download for show booths, shown after five clicks on the
	// version line in About.
	advanced  *walk.GroupBox
	batchText *walk.Label
	batchBtn  *walk.PushButton
	taps      []time.Time

	usageFor  string
	usageNext time.Time
	usageDone chan string
}

// widgets are the settings groups; they sit on the right half of 我的, as the
// settings are part of the Me tab in the Android app.
func (p *settingsPage) widgets() []Widget {
	return []Widget{
		GroupBox{
			Title:  t("offline_title"),
			Layout: VBox{},
			Children: []Widget{
				TextLabel{Text: t("offline_sub"), TextColor: grey, MinSize: Size{Width: 300}},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					LineEdit{AssignTo: &p.dir, ReadOnly: true},
					PushButton{Text: t("change_dir"), OnClicked: p.changeDir},
					PushButton{Text: t("reveal_win"), OnClicked: func() {
						if dir, err := p.a.c.RevealPath("library", ""); err == nil {
							reveal(dir)
							return
						}
						reveal(p.a.c.EffectiveLibraryDir())
					}},
				}},
				Label{AssignTo: &p.usage, TextColor: grey},
				Label{AssignTo: &p.data},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &p.offlineBtn, Text: t("offline_start"), OnClicked: p.toggleOfflineSync},
					PushButton{AssignTo: &p.checkBtn, Text: t("check_update"), OnClicked: p.a.c.CheckUpdatesInBackground},
					Label{AssignTo: &p.update},
					HSpacer{},
				}},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					ProgressBar{AssignTo: &p.syncBar, MaxValue: 100, Visible: false, MinSize: Size{Width: 200}},
					Label{AssignTo: &p.syncText, TextColor: grey, Visible: false},
					HSpacer{},
				}},
			},
		},
		GroupBox{
			Title:  t("region_title"),
			Layout: HBox{},
			Children: []Widget{
				ComboBox{
					AssignTo:              &p.region,
					Model:                 []string{t("region_cn"), t("region_global")},
					OnCurrentIndexChanged: p.changeRegion,
				},
				HSpacer{},
			},
		},
		GroupBox{
			Title:  t("s_language"),
			Layout: HBox{},
			Children: []Widget{
				ComboBox{AssignTo: &p.lang, Model: []string{t("lang_auto"), t("lang_zh"), t("lang_en")}, OnCurrentIndexChanged: p.changeLang},
				Label{AssignTo: &p.langNote, Text: t("lang_restart"), TextColor: grey, Visible: false},
				HSpacer{},
			},
		},
		GroupBox{
			Title:     t("s_about"),
			Layout:    VBox{},
			Alignment: AlignHNearVNear,
			Children: []Widget{
				Label{
					Text:        settings.ProductName() + "（" + t("edition") + "）  " + t("version") + " " + p.a.c.Version,
					OnMouseDown: func(x, y int, button walk.MouseButton) { p.versionTap() },
				},
				Label{AssignTo: &p.operatorLbl, TextColor: grey},
				Label{Text: t("factory_fw") + "：" + factory.Version, TextColor: grey},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &p.appUpdateBtn, Text: t("app_update_check"), OnClicked: p.checkAppUpdate},
					PushButton{AssignTo: &p.appDownloadBtn, Text: t("app_update_download"), Visible: false, OnClicked: func() {
						if updater.AllowedURL(p.appUpdateURL) {
							openURL(p.appUpdateURL)
						}
					}},
					Label{AssignTo: &p.appUpdateLabel, TextColor: grey},
					HSpacer{},
				}},
				LinkLabel{
					Text: `<a id="site">` + t("website") + `</a>    <a id="github">GitHub</a>`,
					OnLinkActivated: func(link *walk.LinkLabelLink) {
						if link.Id() == "github" {
							openURL("https://github.com/FoloToy/ai-passport-desktop-windows7")
							return
						}
						openURL(p.a.c.Sync.Client.Origin + "/plays/")
					},
				},
			},
		},
		GroupBox{
			AssignTo:  &p.advanced,
			Title:     t("batch_title"),
			Layout:    VBox{},
			Alignment: AlignHNearVNear,
			Visible:   false,
			Children: []Widget{
				TextLabel{Text: i18n.Tf("batch_lead_n", batchSize), MinSize: Size{Width: 300}},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &p.batchBtn, Text: t("batch_start"), OnClicked: p.toggleBatch},
					Label{AssignTo: &p.batchText, TextColor: grey},
					HSpacer{},
				}},
			},
		},
		VSpacer{},
	}
}

func (p *settingsPage) init() {
	p.usageDone = make(chan string, 1)
	if p.a.c.Settings.Get().EffectiveOrigin() == settings.OriginGlobal {
		_ = p.region.SetCurrentIndex(1)
	} else {
		_ = p.region.SetCurrentIndex(0)
	}
	p.regionReady = true
	switch p.a.c.Settings.Get().Language {
	case "zh":
		_ = p.lang.SetCurrentIndex(1)
	case "en":
		_ = p.lang.SetCurrentIndex(2)
	default:
		_ = p.lang.SetCurrentIndex(0)
	}
	setVisible(p.langNote, false)
	p.langReady = true
}

func (p *settingsPage) toggleOfflineSync() {
	if p.a.c.Sync.Running() {
		if p.a.c.Sync.Snapshot().Kind == "sync" {
			p.a.c.Sync.Cancel()
		}
		return
	}
	p.a.showError(p.a.c.StartSync())
}

func (p *settingsPage) changeRegion() {
	if !p.regionReady {
		return
	}
	origin := settings.OriginCN
	if p.region.CurrentIndex() == 1 {
		origin = settings.OriginGlobal
	}
	if origin == p.a.c.Settings.Get().EffectiveOrigin() {
		return
	}
	p.a.switchOrigin(origin)
}

func (p *settingsPage) checkAppUpdate() {
	if p.appUpdateChecking {
		return
	}
	p.appUpdateChecking = true
	setEnabled(p.appUpdateBtn, false)
	setVisible(p.appDownloadBtn, false)
	setText(p.appUpdateLabel, t("app_update_checking"))
	ver := p.a.c.Version
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := updater.Check(ctx, ver)
		p.a.mw.Synchronize(func() {
			p.appUpdateChecking = false
			setEnabled(p.appUpdateBtn, true)
			if err != nil {
				setText(p.appUpdateLabel, i18n.ErrText("network", err.Error()))
				return
			}
			if !res.Available {
				p.appUpdateURL = ""
				setVisible(p.appDownloadBtn, false)
				setText(p.appUpdateLabel, t("app_update_latest"))
				return
			}
			p.appUpdateURL = res.DownloadURL
			setVisible(p.appDownloadBtn, updater.AllowedURL(res.DownloadURL))
			setText(p.appUpdateLabel, i18n.Tf("app_update_avail_n", res.LatestVersion))
			summary := res.SummaryZh
			if i18n.Current() == "en" && res.SummaryEn != "" {
				summary = res.SummaryEn
			}
			msg := i18n.Tf("app_update_prompt_n", res.LatestVersion, res.CurrentVersion, summary)
			if walk.MsgBox(p.a.mw, t("app_update_check"), msg, walk.MsgBoxYesNo|walk.MsgBoxIconInformation) == walk.DlgCmdYes {
				if updater.AllowedURL(res.DownloadURL) {
					openURL(res.DownloadURL)
				}
			}
		})
	}()
}

// versionTap shows or hides the batch download after five clicks within three seconds.
func (p *settingsPage) versionTap() {
	now := time.Now()
	taps := p.taps[:0]
	for _, at := range p.taps {
		if now.Sub(at) < 3*time.Second {
			taps = append(taps, at)
		}
	}
	p.taps = append(taps, now)
	if len(p.taps) < 5 {
		return
	}
	p.taps = nil
	on := !p.advanced.Visible() || p.a.c.Sync.Batch().Running
	setVisible(p.advanced, on)
	if on {
		setText(p.a.status, t("hidden_on"))
	} else {
		setText(p.a.status, t("hidden_off"))
	}
}

// batchSize is how many plays the booth download takes: the first screen of the
// library, as in the desktop app.
const batchSize = 16

// firstScreen is the first screen of the library: the recommended plays (filled
// up from the must-play topic, at most 12), then the newest plays.
func firstScreen(idx *library.Index) []string {
	if idx == nil {
		return nil
	}
	byID := map[int]*library.Play{}
	for i := range idx.Plays {
		byID[idx.Plays[i].ID] = &idx.Plays[i]
	}
	var featured []*library.Play
	seen := map[*library.Play]bool{}
	add := func(pl *library.Play) {
		if pl != nil && !pl.Removed && !seen[pl] {
			seen[pl] = true
			featured = append(featured, pl)
		}
	}
	for _, id := range idx.Recommendations {
		add(byID[id])
	}
	if len(featured) < 4 {
		for _, tp := range idx.Topics {
			if tp.Key == "must-play" {
				for _, id := range tp.IDs {
					add(byID[id])
				}
			}
		}
	}
	if len(featured) > 12 {
		featured = featured[:12]
	}
	newest := make([]*library.Play, 0, len(idx.Plays))
	for i := range idx.Plays {
		if !idx.Plays[i].Removed {
			newest = append(newest, &idx.Plays[i])
		}
	}
	sort.SliceStable(newest, func(i, j int) bool { return newest[i].PublishedAt > newest[j].PublishedAt })
	var out []string
	taken := map[string]bool{}
	for _, pl := range append(featured, newest...) {
		if len(out) >= batchSize {
			break
		}
		if !pl.Removed && (pl.Ready || pl.Downloadable) && !taken[pl.Slug] {
			taken[pl.Slug] = true
			out = append(out, pl.Slug)
		}
	}
	return out
}

func (p *settingsPage) toggleBatch() {
	c := p.a.c
	if c.Sync.Batch().Running {
		c.Sync.CancelBatch()
		return
	}
	idx, _, _ := c.Index()
	if idx == nil && p.a.plays != nil {
		idx = p.a.plays.index
	}
	slugs := firstScreen(idx)
	if len(slugs) == 0 {
		walk.MsgBox(p.a.mw, t("batch_title"), t("batch_none"), walk.MsgBoxIconWarning)
		return
	}
	p.a.showError(c.StartBatch(slugs))
}

func (p *settingsPage) refreshBatch() {
	b := p.a.c.Sync.Batch()
	if b.Running {
		setVisible(p.advanced, true)
		setText(p.batchBtn, t("batch_stop"))
	} else {
		setText(p.batchBtn, t("batch_start"))
	}
	text := ""
	switch {
	case b.Running && !b.ThrottledUntil.IsZero() && time.Until(b.ThrottledUntil) > 0:
		text = i18n.Tf("batch_running_n", b.Done, b.Total) + "    " + i18n.Tf("batch_wait_n", wait(b.ThrottledUntil))
	case b.Running:
		text = i18n.Tf("batch_running_n", b.Done, b.Total)
	case b.Total > 0:
		text = i18n.Tf("batch_done_n", b.Done, b.Total)
		if b.Failed > 0 {
			text += i18n.Tf("batch_failed_n", b.Failed)
		}
	}
	setText(p.batchText, text)
}

func (p *settingsPage) changeLang() {
	if !p.langReady {
		return
	}
	lang := []string{"", "zh", "en"}[max(0, p.lang.CurrentIndex())]
	if lang == p.a.c.Settings.Get().Language {
		return
	}
	p.a.showError(p.a.c.SetLanguage(lang))
	setVisible(p.langNote, true)
}

// changeDir picks a new library folder and asks whether to move the plays there.
func (p *settingsPage) changeDir() {
	c := p.a.c
	cur := c.EffectiveLibraryDir()
	dir, ok := chooseFolder(p.a.mw, t("choose_library"), cur)
	if !ok || dir == cur {
		return
	}
	mode := "switch"
	if c.HasLibraryData() {
		msg := t("move_q") + "\r\n\r\n" + "“" + t("move_yes") + "”→ " + yesNo(true) + "\r\n“" + t("move_no") + "”→ " + yesNo(false) + "（" + t("move_no_sub") + "）"
		switch walk.MsgBox(p.a.mw, t("change_dir"), msg, walk.MsgBoxYesNoCancel|walk.MsgBoxIconQuestion) {
		case walk.DlgCmdYes:
			mode = "move"
		case walk.DlgCmdNo:
		default:
			return
		}
	}
	if err := c.SetLibrary(dir, mode); err != nil {
		p.a.showError(err)
		return
	}
	p.usageNext = time.Time{}
	p.a.plays.reload()
}

func yesNo(yes bool) string {
	if i18n.Current() == "en" {
		if yes {
			return "Yes"
		}
		return "No"
	}
	if yes {
		return "是"
	}
	return "否"
}

func (p *settingsPage) refresh() {
	p.refreshBatch()
	c := p.a.c
	if c.Settings.Get().EffectiveOrigin() == settings.OriginGlobal {
		setText(p.operatorLbl, t("operator_label")+"："+t("operator_global"))
	} else {
		setText(p.operatorLbl, t("operator_label")+"："+t("operator_cn"))
	}
	info := c.LibraryInfo()
	shownDir := info.Dir
	if shownDir == "" {
		shownDir = info.DefaultDir + "（" + t("default_folder") + "）"
	}
	setText(p.dir, shownDir)

	// The folder size is counted in the background; it can take a moment.
	select {
	case s := <-p.usageDone:
		setText(p.usage, s)
	default:
	}
	targetDir := c.EffectiveLibraryDir()
	if targetDir != "" && (targetDir != p.usageFor || time.Now().After(p.usageNext)) && !c.Sync.Running() {
		p.usageFor, p.usageNext = targetDir, time.Now().Add(30*time.Second)
		lib := c.EffectiveLibrary()
		go func() {
			size, files := lib.Usage()
			s := t("usage") + " " + i18n.Bytes(size) + "（" + strconv.Itoa(files) + " " + t("files") + "）"
			if free, ok := syncer.FreeSpace(lib.Root); ok {
				s += "    " + t("free") + " " + i18n.Bytes(int64(free))
			}
			select {
			case p.usageDone <- s:
			default:
			}
		}()
	}

	data := t("online_mode")
	if info.HasIndex {
		data = i18n.Tf("plays_summary", info.Plays, info.Ready)
		if !info.SyncedAt.IsZero() {
			data += "    " + i18n.Tf("synced_at", info.SyncedAt.Local().Format("2006-01-02 15:04"))
		}
		if info.Complete {
			data += "    " + t("status") + "：" + t("complete")
		} else {
			data += "    " + t("status") + "：" + t("incomplete")
		}
	}
	setText(p.data, data)

	st := c.Sync.Snapshot()
	running := st.Running
	switch {
	case running && st.Kind == "sync":
		setText(p.offlineBtn, t("offline_stop"))
	case info.HasIndex:
		setText(p.offlineBtn, t("offline_refresh"))
	default:
		setText(p.offlineBtn, t("offline_start"))
	}
	setEnabled(p.offlineBtn, !(running && st.Kind == "move") && !c.Flash.Active())
	setEnabled(p.region, !running && !c.Flash.Active())

	showSync := running || st.Phase == "failed"
	setVisible(p.syncBar, showSync)
	setVisible(p.syncText, showSync)
	if showSync {
		text, extra := syncLine(st)
		if extra != "" {
			text += "  " + extra
		}
		setText(p.syncText, text)
		pct := 0
		if st.Total > 0 {
			pct = st.Done * 100 / st.Total
		}
		setProgress(p.syncBar, pct)
	}

	up := c.Sync.Update()
	setEnabled(p.checkBtn, info.HasIndex && !up.Checking)
	switch {
	case up.Checking:
		setText(p.update, t("checking"))
	case up.Error != "":
		setText(p.update, i18n.ErrText("network", up.Error))
	case up.Available:
		setText(p.update, i18n.BannerUpdate(up.Changes))
	case !up.CheckedAt.IsZero():
		setText(p.update, t("up_to_date"))
	default:
		setText(p.update, "")
	}
}
