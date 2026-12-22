//go:build windows

package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FoloToy/ai-passport-desktop/pkg/library"
	"github.com/FoloToy/ai-passport-desktop/pkg/syncer"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/FoloToy/ai-passport-desktop-windows7/internal/i18n"
)

// playModel is the table of plays after search, filter and sort.
type playModel struct {
	walk.TableModelBase
	rows  []*library.Play
	ready map[string]bool
	cats  map[string]string
}

func (m *playModel) RowCount() int { return len(m.rows) }

func (m *playModel) Value(row, col int) interface{} {
	p := m.rows[row]
	switch col {
	case 0:
		title := i18n.Text(p.Title)
		if isMotionOnly(p) {
			title = "[" + t("motion_badge") + "] " + title
		}
		return title
	case 1:
		return m.cats[p.Category]
	case 2:
		return p.Author.Name
	case 3:
		return p.Downloads
	case 4:
		return day(p.PublishedAt)
	case 5:
		return firmwareStatus(p, m.ready[p.Slug])
	}
	return ""
}

func firmwareStatus(p *library.Play, ready bool) string {
	switch {
	case p.Ready || ready:
		return t("downloaded")
	case !p.Downloadable:
		return "—"
	}
	return t("not_ready")
}

func day(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func isMotionOnly(p *library.Play) bool {
	if p == nil {
		return false
	}
	if p.MotionOnly {
		return true
	}
	if len(p.SupportedDevices) > 0 {
		hasMotion, hasStd := false, false
		for _, d := range p.SupportedDevices {
			switch strings.ToLower(strings.TrimSpace(d)) {
			case "p20", "motion":
				hasMotion = true
			case "p10", "standard":
				hasStd = true
			}
		}
		return hasMotion && !hasStd
	}
	hay := strings.ToLower(strings.Join(append([]string{
		p.Title.Zh, p.Title.En, p.Description.Zh, p.Description.En,
	}, p.Tags...), " "))
	return strings.Contains(hay, "motion") ||
		strings.Contains(hay, "p-20") ||
		strings.Contains(hay, "p20") ||
		strings.Contains(hay, "体感") ||
		strings.Contains(hay, "陀螺仪")
}

func matchesDeviceFilter(p *library.Play, mode int) bool {
	switch mode {
	case 1: // motion
		if p.MotionOnly {
			return true
		}
		if len(p.SupportedDevices) > 0 {
			for _, d := range p.SupportedDevices {
				switch strings.ToLower(strings.TrimSpace(d)) {
				case "p20", "motion":
					return true
				}
			}
			return false
		}
		return isMotionOnly(p)
	case 2: // standard
		if isMotionOnly(p) {
			return false
		}
		if len(p.SupportedDevices) == 0 {
			return true
		}
		for _, d := range p.SupportedDevices {
			switch strings.ToLower(strings.TrimSpace(d)) {
			case "p10", "standard":
				return true
			}
		}
		return false
	default:
		return true
	}
}

// filter is one entry of the category list: a category key or a topic.
type filter struct {
	name     string
	category string
	tag      string
	topic    map[int]bool
}

type playsPage struct {
	a   *app
	tab int

	// Toolbar and sync status.
	search       *walk.LineEdit
	category     *walk.ComboBox
	deviceFilter *walk.ComboBox
	sortBy       *walk.ComboBox
	onlyReady    *walk.CheckBox
	refreshBtn   *walk.PushButton
	syncBox      *walk.Composite
	syncText     *walk.Label
	syncBar      *walk.ProgressBar
	syncInfo     *walk.Label

	// Online loading / retry state when no offline index exists yet.
	onlineBox     *walk.Composite
	onlineLabel   *walk.TextLabel
	retryBtn      *walk.PushButton
	onlineLoading bool
	onlineSeq     int

	// Server-side pagination state for online mode.
	pageBar       *walk.Composite
	pageInfo      *walk.Label
	loadMoreBtn   *walk.PushButton
	onlinePlays   []library.Play
	onlineTotal   int
	onlineHasMore bool
	pageLoading   bool
	pageSeq       int
	searchTimer   *time.Timer
	suppressQuery bool

	browse    *walk.Splitter
	table     *walk.TableView
	model     *playModel
	filters   []filter
	index     *library.Index
	readyVer  int
	lastSync  string
	selected  string
	lastCover *walk.Bitmap

	coverMu    sync.Mutex
	coverCache map[string][]byte
	coverOrder []string

	// Detail panel.
	detail      *walk.Composite
	empty       *walk.Label
	cover       *walk.ImageView
	title       *walk.Label
	meta        *walk.TextLabel
	fwInfo      *walk.Label
	flashBtn    *walk.PushButton
	fetchBtn    *walk.PushButton
	openDirBtn  *walk.PushButton
	intro       *walk.TextEdit
	usage       *walk.TextEdit
	changelog   *walk.TextEdit
	fetchStatus *walk.Label

	// Likes, favorites and comments, live from the community site.
	heartBtn   *walk.PushButton
	favBtn     *walk.PushButton
	commentBtn *walk.PushButton
	viewTimer  *time.Timer
}

func (p *playsPage) page() TabPage {
	p.model = &playModel{ready: map[string]bool{}, cats: map[string]string{}}
	p.coverCache = map[string][]byte{}
	bold := uiFont(12, true)
	return TabPage{
		Title:  t("nav_plays"),
		Layout: VBox{},
		Children: []Widget{
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					LineEdit{AssignTo: &p.search, CueBanner: t("search_ph"), MinSize: Size{Width: 200}, MaxSize: Size{Width: 340}, OnTextChanged: p.onSearchChanged},
					ComboBox{AssignTo: &p.category, MinSize: Size{Width: 150}, OnCurrentIndexChanged: p.onFilterChanged},
					ComboBox{AssignTo: &p.deviceFilter, Model: []string{t("dev_filter_all"), t("dev_filter_motion"), t("dev_filter_standard")}, CurrentIndex: 0, MinSize: Size{Width: 100}, OnCurrentIndexChanged: p.onFilterChanged},
					ComboBox{AssignTo: &p.sortBy, Model: []string{t("sort_newest"), t("sort_downloads"), t("sort_hearts")}, CurrentIndex: 0, OnCurrentIndexChanged: p.onFilterChanged},
					CheckBox{AssignTo: &p.onlyReady, Text: t("only_ready"), OnCheckedChanged: p.apply},
					HSpacer{},
					PushButton{AssignTo: &p.refreshBtn, Text: t("refresh"), OnClicked: func() { p.loadOnline(true) }},
				},
			},
			Composite{
				AssignTo: &p.syncBox,
				Visible:  false,
				Layout:   HBox{MarginsZero: true},
				Children: []Widget{
					Label{AssignTo: &p.syncText},
					ProgressBar{AssignTo: &p.syncBar, MaxValue: 100, MinSize: Size{Width: 240}},
					Label{AssignTo: &p.syncInfo, TextColor: grey},
					HSpacer{},
				},
			},
			Composite{
				AssignTo: &p.onlineBox,
				Visible:  false,
				Layout:   VBox{Margins: Margins{Left: 40, Top: 40, Right: 40, Bottom: 30}},
				Children: []Widget{
					TextLabel{AssignTo: &p.onlineLabel, Text: t("online_loading"), MinSize: Size{Width: 400}},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							PushButton{AssignTo: &p.retryBtn, Text: t("online_retry"), Visible: false, OnClicked: func() { p.loadOnline(true) }},
							HSpacer{},
						},
					},
					VSpacer{},
				},
			},
			HSplitter{
				AssignTo:      &p.browse,
				StretchFactor: 1,
				Children: []Widget{
					Composite{
						StretchFactor: 3,
						Layout:        VBox{MarginsZero: true},
						Children: []Widget{
							TableView{
								AssignTo:            &p.table,
								StretchFactor:       1,
								AlternatingRowBG:    true,
								LastColumnStretched: true,
								Columns: []TableViewColumn{
									{Title: t("col_name"), Width: 230},
									{Title: t("col_category"), Width: 110},
									{Title: t("col_author"), Width: 110},
									{Title: t("col_downloads"), Width: 70, Alignment: AlignFar},
									{Title: t("col_updated"), Width: 90},
									{Title: t("col_status"), Width: 70},
								},
								Model:                 p.model,
								OnCurrentIndexChanged: p.selectRow,
								OnItemActivated:       p.flashSelected,
							},
							Composite{
								AssignTo: &p.pageBar,
								Visible:  false,
								Layout:   HBox{MarginsZero: true},
								Children: []Widget{
									Label{AssignTo: &p.pageInfo, TextColor: grey},
									HSpacer{},
									PushButton{AssignTo: &p.loadMoreBtn, Text: t("online_load_more"), OnClicked: func() { p.queryOnlinePage(true) }},
								},
							},
						},
					},
					Composite{
						StretchFactor: 2,
						MinSize:       Size{Width: 400},
						Layout:        VBox{MarginsZero: true},
						Children: []Widget{
							Label{AssignTo: &p.empty, Text: t("select_play"), TextColor: grey},
							Composite{
								AssignTo: &p.detail,
								Visible:  false,
								Layout:   VBox{MarginsZero: true},
								Children: []Widget{
									ImageView{AssignTo: &p.cover, Mode: ImageViewModeZoom, MinSize: Size{Width: 320, Height: 180}, MaxSize: Size{Height: 180}},
									Label{AssignTo: &p.title, Font: bold},
									TextLabel{AssignTo: &p.meta, TextColor: grey, MinSize: Size{Width: 200}},
									Composite{
										Layout: HBox{MarginsZero: true},
										Children: []Widget{
											PushButton{AssignTo: &p.heartBtn, OnClicked: func() {
												if pl := p.current(); pl != nil {
													p.a.toggleHeart(pl)
												}
											}},
											PushButton{AssignTo: &p.favBtn, OnClicked: func() {
												if pl := p.current(); pl != nil {
													p.a.toggleFavorite(pl)
												}
											}},
											PushButton{AssignTo: &p.commentBtn, OnClicked: func() {
												if pl := p.current(); pl != nil {
													runComments(p.a, pl)
												}
											}},
											HSpacer{},
										},
									},
									Label{AssignTo: &p.fwInfo},
									Composite{
										Layout: HBox{MarginsZero: true},
										Children: []Widget{
											PushButton{AssignTo: &p.flashBtn, Text: t("flash_device"), OnClicked: p.flashSelected},
											PushButton{AssignTo: &p.fetchBtn, Text: t("fetch_btn"), OnClicked: p.fetchSelected},
											PushButton{AssignTo: &p.openDirBtn, Text: t("open_folder"), OnClicked: func() {
												if p.selected == "" {
													return
												}
												if dir, err := p.a.c.RevealPath("play", p.selected); err == nil {
													reveal(dir)
													return
												}
												reveal(p.a.c.EffectiveLibrary().PlayDir(p.selected))
											}},
											PushButton{Text: t("open_web"), OnClicked: func() {
												if url, err := p.a.c.PlayURL(p.selected); err == nil {
													openURL(url)
												}
											}},
											HSpacer{},
										},
									},
									Label{AssignTo: &p.fetchStatus, TextColor: grey},
									TabWidget{
										Pages: []TabPage{
											{Title: t("tab_intro"), Layout: VBox{MarginsZero: true}, Children: []Widget{TextEdit{AssignTo: &p.intro, ReadOnly: true, VScroll: true}}},
											{Title: t("tab_usage"), Layout: VBox{MarginsZero: true}, Children: []Widget{TextEdit{AssignTo: &p.usage, ReadOnly: true, VScroll: true}}},
											{Title: t("tab_changelog"), Layout: VBox{MarginsZero: true}, Children: []Widget{TextEdit{AssignTo: &p.changelog, ReadOnly: true, VScroll: true}}},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (p *playsPage) init() {
	p.reload()
}

// reload reads the local offline index if present, otherwise loads the online
// catalog directly (browser-like online mode with no upfront download prompt).
func (p *playsPage) reload() {
	if idx, _, err := p.a.c.Index(); err == nil && idx != nil {
		p.setIndex(idx)
		return
	}
	p.loadOnline(false)
}

// loadOnline fetches the live play catalog in the background without writing
// covers or firmware to disk.
func (p *playsPage) loadOnline(forceRefresh bool) {
	p.onlineSeq++
	seq := p.onlineSeq
	p.onlineLoading = true
	setEnabled(p.refreshBtn, false)
	if p.index == nil {
		setText(p.onlineLabel, t("online_loading"))
		setVisible(p.retryBtn, false)
		setVisible(p.onlineBox, true)
		setVisible(p.browse, false)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		idx, _, err := p.a.c.Catalog(ctx, forceRefresh)
		p.a.mw.Synchronize(func() {
			if seq != p.onlineSeq {
				return
			}
			p.onlineLoading = false
			setEnabled(p.refreshBtn, true)
			if err != nil || idx == nil {
				if p.index == nil {
					setText(p.onlineLabel, t("online_failed"))
					setVisible(p.retryBtn, true)
					setVisible(p.onlineBox, true)
					setVisible(p.browse, false)
				} else if forceRefresh {
					p.a.showError(err)
				}
				return
			}
			p.setIndex(idx)
		})
	}()
}

func (p *playsPage) setIndex(idx *library.Index) {
	p.index = idx
	setVisible(p.onlineBox, false)
	setVisible(p.browse, true)
	p.model.cats = map[string]string{}
	p.filters = []filter{{name: t("all_categories")}}
	for _, c := range idx.Categories {
		name := i18n.Text(c.Name)
		p.model.cats[c.Key] = name
		p.filters = append(p.filters, filter{name: name + "（" + strconv.Itoa(c.Count) + "）", category: c.Key})
	}
	for _, tp := range idx.Topics {
		ids := map[int]bool{}
		for _, id := range tp.IDs {
			ids[id] = true
		}
		label := t("topics") + "：" + i18n.Text(tp.Name)
		if tp.Count > 0 {
			label += "（" + strconv.Itoa(tp.Count) + "）"
		}
		p.filters = append(p.filters, filter{name: label, tag: tp.Tag, topic: ids})
	}
	names := make([]string, len(p.filters))
	for i, f := range p.filters {
		names[i] = f.name
	}
	cur := p.category.CurrentIndex()
	p.suppressQuery = true
	_ = p.category.SetModel(names)
	if cur < 0 || cur >= len(names) {
		cur = 0
	}
	_ = p.category.SetCurrentIndex(cur)
	p.suppressQuery = false

	if idx.Online {
		p.onlinePlays = append([]library.Play(nil), idx.Plays...)
		p.onlineTotal = idx.Total
		if p.onlineTotal == 0 {
			p.onlineTotal = len(p.onlinePlays)
		}
		p.onlineHasMore = idx.HasMore
		p.pageLoading = false
		setVisible(p.pageBar, true)
		if p.hasActiveOnlineFilter() {
			p.queryOnlinePage(false)
			return
		}
	} else {
		p.onlinePlays = nil
		p.onlineTotal = 0
		p.onlineHasMore = false
		p.pageLoading = false
		setVisible(p.pageBar, false)
	}
	p.apply()
}

func (p *playsPage) hasActiveOnlineFilter() bool {
	if p.search != nil && strings.TrimSpace(p.search.Text()) != "" {
		return true
	}
	if p.category != nil && p.category.CurrentIndex() > 0 {
		return true
	}
	if p.deviceFilter != nil && p.deviceFilter.CurrentIndex() > 0 {
		return true
	}
	if p.sortBy != nil && p.sortBy.CurrentIndex() > 0 {
		return true
	}
	return false
}

func (p *playsPage) onSearchChanged() {
	if p.index == nil || !p.index.Online {
		p.apply()
		return
	}
	if p.searchTimer != nil {
		p.searchTimer.Stop()
	}
	p.searchTimer = time.AfterFunc(260*time.Millisecond, func() {
		p.a.mw.Synchronize(func() { p.queryOnlinePage(false) })
	})
}

func (p *playsPage) onFilterChanged() {
	if p.suppressQuery {
		return
	}
	if p.index != nil && p.index.Online {
		p.queryOnlinePage(false)
		return
	}
	p.apply()
}

func (p *playsPage) onlineQuery(offset int) syncer.OnlineQuery {
	q := syncer.OnlineQuery{Limit: 30, Offset: offset}
	if p.search != nil {
		q.Q = strings.TrimSpace(p.search.Text())
	}
	if i := p.category.CurrentIndex(); i >= 0 && i < len(p.filters) {
		f := p.filters[i]
		q.Category = f.category
		q.Tag = f.tag
	}
	if p.deviceFilter != nil {
		switch p.deviceFilter.CurrentIndex() {
		case 1:
			q.Device = "motion"
		case 2:
			q.Device = "standard"
		}
	}
	if p.sortBy != nil {
		switch p.sortBy.CurrentIndex() {
		case 1:
			q.Sort = "downloads"
		case 2:
			q.Sort = "hearts"
		default:
			q.Sort = "newest"
		}
	}
	return q
}

func (p *playsPage) updatePageBar() {
	if p.index == nil || !p.index.Online {
		setVisible(p.pageBar, false)
		return
	}
	setVisible(p.pageBar, true)
	setText(p.pageInfo, fmt.Sprintf(t("online_showing_n"), len(p.onlinePlays), p.onlineTotal))
	if p.pageLoading {
		setText(p.loadMoreBtn, t("online_loading_more"))
		setEnabled(p.loadMoreBtn, false)
		setVisible(p.loadMoreBtn, true)
	} else {
		setText(p.loadMoreBtn, t("online_load_more"))
		setEnabled(p.loadMoreBtn, p.onlineHasMore)
		setVisible(p.loadMoreBtn, p.onlineHasMore)
	}
}

func (p *playsPage) queryOnlinePage(appendMode bool) {
	if p.index == nil || !p.index.Online {
		return
	}
	if appendMode && (p.pageLoading || !p.onlineHasMore) {
		return
	}
	if !appendMode && !p.hasActiveOnlineFilter() && len(p.index.Plays) > 0 {
		p.pageSeq++
		p.onlinePlays = append([]library.Play(nil), p.index.Plays...)
		p.onlineTotal = p.index.Total
		p.onlineHasMore = p.index.HasMore
		p.pageLoading = false
		p.apply()
		return
	}
	p.pageSeq++
	seq := p.pageSeq
	offset := 0
	if appendMode {
		offset = len(p.onlinePlays)
	}
	query := p.onlineQuery(offset)
	p.pageLoading = true
	p.updatePageBar()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		page, err := p.a.c.QueryPlays(ctx, query)
		p.a.mw.Synchronize(func() {
			if seq != p.pageSeq {
				return
			}
			p.pageLoading = false
			if err != nil || page == nil {
				p.updatePageBar()
				if err != nil {
					p.a.showError(err)
				}
				return
			}
			if appendMode {
				seen := make(map[int]bool, len(p.onlinePlays))
				for _, x := range p.onlinePlays {
					seen[x.ID] = true
				}
				for _, x := range page.Plays {
					if !seen[x.ID] {
						seen[x.ID] = true
						p.onlinePlays = append(p.onlinePlays, x)
					}
				}
			} else {
				p.onlinePlays = append([]library.Play(nil), page.Plays...)
			}
			p.onlineTotal = page.Total
			p.onlineHasMore = page.HasMore && len(page.Plays) > 0
			p.apply()
		})
	}()
}

// apply filters and sorts the plays into the table, keeping the selection.
func (p *playsPage) apply() {
	if p.index == nil || p.model == nil || p.table == nil {
		return
	}
	only := p.onlyReady.Checked()
	rows := p.model.rows[:0:0]
	if p.index.Online {
		for i := range p.onlinePlays {
			pl := &p.onlinePlays[i]
			if pl.Removed && !pl.Ready {
				continue
			}
			if only && !(pl.Ready || p.model.ready[pl.Slug]) {
				continue
			}
			rows = append(rows, pl)
		}
		p.updatePageBar()
	} else {
		q := strings.ToLower(strings.TrimSpace(p.search.Text()))
		f := filter{}
		if i := p.category.CurrentIndex(); i >= 0 && i < len(p.filters) {
			f = p.filters[i]
		}
		devMode := 0
		if p.deviceFilter != nil && p.deviceFilter.CurrentIndex() > 0 {
			devMode = p.deviceFilter.CurrentIndex()
		}
		for i := range p.index.Plays {
			pl := &p.index.Plays[i]
			if pl.Removed && !pl.Ready {
				continue
			}
			if f.category != "" && pl.Category != f.category {
				continue
			}
			if f.topic != nil && !f.topic[pl.ID] {
				continue
			}
			if !matchesDeviceFilter(pl, devMode) {
				continue
			}
			if only && !(pl.Ready || p.model.ready[pl.Slug]) {
				continue
			}
			if q != "" && !matches(pl, q) {
				continue
			}
			rows = append(rows, pl)
		}
		switch p.sortBy.CurrentIndex() {
		case 1:
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].Downloads > rows[j].Downloads })
		case 2:
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].Hearts > rows[j].Hearts })
		default:
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].PublishedAt > rows[j].PublishedAt })
		}
	}
	p.model.rows = rows
	p.model.PublishRowsReset()
	sel := -1
	for i, r := range rows {
		if r.Slug == p.selected {
			sel = i
			break
		}
	}
	_ = p.table.SetCurrentIndex(sel)
	if sel < 0 {
		p.show(nil)
	}
}

func matches(p *library.Play, q string) bool {
	for _, s := range []string{p.Title.Zh, p.Title.En, p.Description.Zh, p.Description.En, p.Author.Name, p.Slug} {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

func (p *playsPage) current() *library.Play {
	i := p.table.CurrentIndex()
	if i < 0 || i >= len(p.model.rows) {
		return nil
	}
	return p.model.rows[i]
}

func (p *playsPage) selectRow() { p.show(p.current()) }

func (p *playsPage) setCoverBitmap(bmp *walk.Bitmap) {
	_ = p.cover.SetImage(bmp)
	if p.lastCover != nil {
		p.lastCover.Dispose()
	}
	p.lastCover = bmp
	setVisible(p.cover, bmp != nil)
}

func (p *playsPage) loadRemoteCover(slug, rawURL string, dpi int) {
	p.coverMu.Lock()
	cached, ok := p.coverCache[rawURL]
	p.coverMu.Unlock()
	if ok {
		if img, _, err := image.Decode(bytes.NewReader(cached)); err == nil {
			if bmp, err := walk.NewBitmapFromImageForDPI(img, dpi); err == nil {
				p.setCoverBitmap(bmp)
			}
		}
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return
		}
		req.Header.Set("User-Agent", "AI-Passport-Windows7/"+p.a.c.Version)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil || len(data) == 0 {
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		p.coverMu.Lock()
		if _, exists := p.coverCache[rawURL]; !exists {
			if len(p.coverOrder) >= 40 {
				delete(p.coverCache, p.coverOrder[0])
				p.coverOrder = p.coverOrder[1:]
			}
			p.coverCache[rawURL] = data
			p.coverOrder = append(p.coverOrder, rawURL)
		}
		p.coverMu.Unlock()
		p.a.mw.Synchronize(func() {
			if p.selected != slug {
				return
			}
			if bmp, err := walk.NewBitmapFromImageForDPI(img, p.a.mw.DPI()); err == nil {
				p.setCoverBitmap(bmp)
			}
		})
	}()
}

// show fills the detail panel.
func (p *playsPage) show(pl *library.Play) {
	setVisible(p.detail, pl != nil)
	setVisible(p.empty, pl == nil)
	if pl == nil {
		p.selected = ""
		return
	}
	changed := pl.Slug != p.selected
	p.selected = pl.Slug
	if changed {
		p.viewed(pl)
		var bmp *walk.Bitmap
		lib := p.a.c.EffectiveLibrary()
		// Try local cover/thumb first (cover-only offline sync stores thumb.* locally).
		for _, rel := range []string{pl.Cover, pl.Thumb} {
			if rel == "" || strings.HasPrefix(rel, "https://") || strings.HasPrefix(rel, "http://") {
				continue
			}
			if path, ok := lib.Resolve(rel); ok {
				if bmp = loadImage(path, p.a.mw.DPI()); bmp != nil {
					break
				}
			}
		}
		p.setCoverBitmap(bmp)
		if bmp == nil {
			for _, ref := range []string{pl.Thumb, pl.Cover} {
				if strings.HasPrefix(ref, "https://") {
					p.loadRemoteCover(pl.Slug, ref, p.a.mw.DPI())
					break
				}
			}
		}
		setText(p.intro, crlf(i18n.Text(pl.Description)))
		setText(p.usage, crlf(i18n.Text(pl.Instructions)))
		setText(p.changelog, crlf(i18n.Text(pl.Changelog)))
	}
	title := i18n.Text(pl.Title)
	if isMotionOnly(pl) {
		title += "（" + t("motion_only") + "）"
	}
	if pl.Removed {
		title += "（" + t("removed") + "）"
	}
	setText(p.title, plain(title))
	meta := []string{}
	if pl.Author.Name != "" {
		author := pl.Author.Name
		if pl.Official || pl.Author.Official {
			author += "（" + t("official") + "）"
		}
		meta = append(meta, author)
	}
	if c := p.model.cats[pl.Category]; c != "" {
		meta = append(meta, c)
	}
	if d := day(pl.UpdatedAt); d != "" {
		meta = append(meta, t("updated_at")+" "+d)
	} else if d := day(pl.PublishedAt); d != "" {
		meta = append(meta, t("published_at")+" "+d)
	}
	meta = append(meta, t("downloads")+" "+strconv.Itoa(pl.Downloads))
	setText(p.meta, plain(strings.Join(meta, "  ·  ")))
	p.refreshEngagement()
	p.refreshFirmware(pl)
}

func (p *playsPage) refreshFirmware(pl *library.Play) {
	ready := pl.Ready || p.model.ready[pl.Slug] || p.a.c.FirmwareReady(pl.Slug)
	fw := t("firmware") + "："
	switch {
	case ready:
		fw += t("downloaded")
		if pl.Firmware.Size > 0 {
			fw += "，" + t("size") + " " + i18n.Bytes(pl.Firmware.Size)
		}
	case !pl.Downloadable:
		fw += "—"
	default:
		fw += t("not_ready")
	}
	setText(p.fwInfo, fw)
	busy := p.a.c.Flash.Active()
	setEnabled(p.flashBtn, ready && !busy)
	fetch := p.a.c.Sync.Fetch()
	fetching := fetch.Running && fetch.Slug == pl.Slug
	setVisible(p.fetchBtn, !ready && pl.Downloadable)
	setEnabled(p.fetchBtn, !fetching)
	setVisible(p.openDirBtn, ready || p.a.c.LibraryInfo().HasIndex)
	status := ""
	if fetch.Slug == pl.Slug {
		switch {
		case fetching && !fetch.ThrottledUntil.IsZero() && time.Until(fetch.ThrottledUntil) > 0:
			status = i18n.FetchWait(wait(fetch.ThrottledUntil))
		case fetching:
			status = t("fetching")
		case fetch.ErrorCode != "" || fetch.Error != "":
			status = i18n.ErrText(fetch.ErrorCode, fetch.Error)
		case ready:
			status = t("fetch_done")
		}
	}
	setText(p.fetchStatus, status)
}

func wait(until time.Time) string {
	d := time.Until(until).Round(time.Second)
	if d < 0 {
		d = 0
	}
	if d >= time.Minute {
		return strconv.Itoa(int(d.Minutes())) + " min"
	}
	return strconv.Itoa(int(d.Seconds())) + " s"
}

func (p *playsPage) flashSelected() {
	pl := p.current()
	if pl == nil || !(pl.Ready || p.model.ready[pl.Slug] || p.a.c.FirmwareReady(pl.Slug)) {
		return
	}
	runFlashDialog(p.a, pl)
}

func (p *playsPage) fetchSelected() {
	if pl := p.current(); pl != nil {
		p.a.showError(p.a.c.FetchFirmware(pl.Slug))
	}
}

// refresh updates the sync row (when offline sync is triggered from Settings),
// the update banner and ready markers.
func (p *playsPage) refresh() {
	c := p.a.c
	st := c.Sync.Snapshot()
	if v := c.ReadyVersion(); v != p.readyVer {
		p.readyVer = v
		slugs, _ := c.Sync.Ready()
		p.model.ready = map[string]bool{}
		for _, s := range slugs {
			p.model.ready[s] = true
		}
		if n := len(p.model.rows); n > 0 {
			p.model.PublishRowsChanged(0, n-1)
		}
	}

	running := st.Running
	setVisible(p.syncBox, running || st.Phase == "failed")
	if running || st.Phase == "failed" {
		text, info := syncLine(st)
		setText(p.syncText, text)
		setText(p.syncInfo, info)
		pct := 0
		if st.Total > 0 {
			pct = st.Done * 100 / st.Total
		}
		setProgress(p.syncBar, pct)
		if st.Phase == "failed" {
			p.syncText.SetTextColor(red)
		} else {
			p.syncText.SetTextColor(walk.RGB(0, 0, 0))
		}
	}
	key := st.Phase + st.FinishedAt.String()
	if !running && key != p.lastSync {
		p.lastSync = key
		if st.Phase == "done" || st.Phase == "cancelled" {
			p.reload()
		}
	}

	if pl := p.current(); pl != nil {
		p.refreshFirmware(pl)
	}
}

// syncLine describes the sync state: the phase and the counters.
func syncLine(st syncer.State) (string, string) {
	if st.Phase == "failed" {
		return t("sync_failed") + "：" + i18n.ErrText(st.ErrorCode, st.Error), ""
	}
	phase := t("phase_" + st.Phase)
	if !i18n.Has("phase_" + st.Phase) {
		phase = t("sync_running")
	}
	info := []string{}
	if st.Total > 0 {
		info = append(info, strconv.Itoa(st.Done)+" / "+strconv.Itoa(st.Total))
	}
	if st.FirmwareTotal > 0 && st.Phase != "moving" {
		info = append(info, i18n.FirmwareProgress(st.FirmwareDone, st.FirmwareTotal))
	}
	if st.Failed > 0 {
		info = append(info, t("failed_count")+" "+strconv.Itoa(st.Failed))
	}
	if !st.ThrottledUntil.IsZero() && time.Until(st.ThrottledUntil) > 0 {
		info = append(info, i18n.Throttled(wait(st.ThrottledUntil)))
	}
	return t("sync_phase") + phase, strings.Join(info, "    ")
}

// viewed counts a view once a play has stayed selected for a moment (so that
// scrolling through the list with the arrow keys does not count every row) and
// loads its live likes and favorites.
func (p *playsPage) viewed(pl *library.Play) {
	if p.viewTimer != nil {
		p.viewTimer.Stop()
	}
	slug := pl.Slug
	p.viewTimer = time.AfterFunc(800*time.Millisecond, func() {
		p.a.mw.Synchronize(func() {
			if cur := p.current(); cur != nil && cur.Slug == slug {
				p.a.recordView(cur)
				p.a.loadEngagement(cur)
			}
		})
	})
}

// refreshEngagement shows the like, favorite and comment counts of the selected play.
func (p *playsPage) refreshEngagement() {
	pl := p.current()
	if pl == nil || p.heartBtn == nil {
		return
	}
	e := p.a.engagementOf(pl)
	heart, fav := "♡ "+t("like"), "☆ "+t("fav")
	if e.liked {
		heart = "♥ " + t("liked")
	}
	if e.saved {
		fav = "★ " + t("faved")
	}
	setText(p.heartBtn, heart+" "+strconv.Itoa(e.hearts))
	setText(p.favBtn, fav+" "+strconv.Itoa(e.favorites))
	setText(p.commentBtn, t("tab_comments")+" "+strconv.Itoa(pl.Comments))
}

// reloadEngagement fetches the selected play's counts again (after signing in).
func (p *playsPage) reloadEngagement() {
	if pl := p.current(); pl != nil {
		p.a.loadEngagement(pl)
	}
	p.refreshEngagement()
}

// selectSlug selects a play in the table, clearing filters that hide it.
func (p *playsPage) selectSlug(slug string) {
	for pass := 0; pass < 2; pass++ {
		for i, r := range p.model.rows {
			if r.Slug == slug {
				_ = p.table.SetCurrentIndex(i)
				p.table.EnsureItemVisible(i)
				return
			}
		}
		setText(p.search, "")
		_ = p.category.SetCurrentIndex(0)
		if p.deviceFilter != nil {
			_ = p.deviceFilter.SetCurrentIndex(0)
		}
		p.onlyReady.SetChecked(false)
		p.apply()
	}
}
