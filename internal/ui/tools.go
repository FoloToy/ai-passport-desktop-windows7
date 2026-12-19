//go:build windows

package ui

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/FoloToy/ai-passport-desktop/pkg/factory"
	"github.com/FoloToy/ai-passport-desktop/pkg/flasher"
	"github.com/FoloToy/ai-passport-desktop/pkg/settings"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/FoloToy/ai-passport-desktop-windows7/internal/driver"
	"github.com/FoloToy/ai-passport-desktop-windows7/internal/i18n"
)

// waitMax is how long a restore or backup waits for the device (pkg/device default).
const waitMax = 150

// toolsPage holds the device tools (factory restore, backup, my backups,
// local firmware, wireless installer, USB serial driver) embedded inside the
// 设备 tab, matching the Android app's 3-tab architecture.
type toolsPage struct {
	a   *app
	tab int

	backupBtn      *walk.PushButton
	restoreBtn     *walk.PushButton
	restoreVariant *walk.ComboBox
	restoreSnEdit  *walk.LineEdit
	restoreSnBtn   *walk.PushButton
	restoreMatch   *walk.TextLabel
	matchedVariant string
	stopBtn        *walk.PushButton
	fullBackup     *walk.CheckBox
	backupDir      *walk.LineEdit
	localBtn   *walk.PushButton
	backupsBtn *walk.PushButton
	instBtn    *walk.PushButton
	instStatus     *walk.TextLabel
	instWanted     bool

	stage   *walk.Label
	sub     *walk.TextLabel
	hint    *walk.TextLabel
	bar     *walk.ProgressBar
	saved   *walk.TextLabel
	openBtn *walk.PushButton
	logView *walk.TextEdit
	logs    int

	driverText *walk.TextLabel
	driverBtn  *walk.PushButton
	driverBusy bool
	driverNext time.Time
	driverDone chan string
}

// widgets returns the Device Tools sections placed inside the 设备 tab.
func (p *toolsPage) widgets() []Widget {
	wrap := Size{Width: 320}
	return []Widget{
		GroupBox{
			Title:  t("tools_title"),
			Layout: VBox{},
			Children: []Widget{
				TextLabel{Text: t("tools_lead"), TextColor: grey, MinSize: wrap},
				Composite{Layout: Grid{Columns: 2, MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &p.restoreBtn, Text: t("t_restore"), OnClicked: func() { p.restore() }},
					PushButton{AssignTo: &p.instBtn, Text: t("t_installer"), OnClicked: func() { p.installInstaller() }},
					PushButton{AssignTo: &p.backupBtn, Text: t("t_backup"), OnClicked: func() { p.backup() }},
					PushButton{AssignTo: &p.backupsBtn, Text: t("t_backups"), OnClicked: func() { runBackups(p.a) }},
					PushButton{AssignTo: &p.localBtn, Text: t("t_local"), OnClicked: func() { p.flashLocal() }},
					PushButton{AssignTo: &p.stopBtn, Text: t("restore_stop"), Enabled: false, OnClicked: func() {
						p.a.showError(p.a.c.CancelRestore())
					}},
				}},
				TextLabel{AssignTo: &p.instStatus, TextColor: grey, MinSize: wrap, Visible: false},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					LineEdit{AssignTo: &p.restoreSnEdit, CueBanner: t("variant_sn_ph")},
					PushButton{AssignTo: &p.restoreSnBtn, Text: t("variant_sn_btn"), OnClicked: p.lookupSn},
				}},
				TextLabel{AssignTo: &p.restoreMatch, TextColor: walk.RGB(0x0a, 0x8a, 0x49), MinSize: wrap, Visible: false},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					Label{Text: t("restore_variant") + "："},
					ComboBox{
						AssignTo:     &p.restoreVariant,
						Model:        p.variantLabels(""),
						CurrentIndex: 0,
						MinSize:      Size{Width: 260},
					},
					HSpacer{},
				}},
				CheckBox{AssignTo: &p.fullBackup, Text: t("r_full"), Checked: true, Alignment: AlignHNearVCenter},
				TextLabel{Text: t("r_safety") + "  " + t("r_fw") + "：" + factory.Version, TextColor: grey, MinSize: wrap},
			},
		},
		GroupBox{
			Title:  t("r_backup_dir"),
			Layout: HBox{},
			Children: []Widget{
				LineEdit{AssignTo: &p.backupDir, ReadOnly: true},
				PushButton{Text: t("change"), OnClicked: p.chooseBackupDir},
				PushButton{Text: t("open_backup"), OnClicked: func() { reveal(p.a.c.Settings.Get().Backups()) }},
			},
		},
		GroupBox{
			Title:  t("driver_title"),
			Layout: VBox{},
			Children: []Widget{
				TextLabel{AssignTo: &p.driverText, MinSize: wrap},
				Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
					PushButton{AssignTo: &p.driverBtn, Text: t("driver_install"), OnClicked: p.installDriver},
					HSpacer{},
				}},
			},
		},
	}
}

// statusWidget returns the right-column live status and log panel for backup/restore jobs.
func (p *toolsPage) statusWidget() Widget {
	wrap := Size{Width: 260}
	return GroupBox{
		Title:  t("status"),
		Layout: VBox{},
		Children: []Widget{
			Label{AssignTo: &p.stage, Font: uiFont(12, true)},
			TextLabel{AssignTo: &p.sub, MinSize: wrap},
			TextLabel{AssignTo: &p.hint, TextColor: red, MinSize: wrap},
			ProgressBar{AssignTo: &p.bar, MaxValue: 100},
			TextLabel{AssignTo: &p.saved, MinSize: wrap},
			Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
				PushButton{AssignTo: &p.openBtn, Text: t("open_backup"), Visible: false, OnClicked: func() {
					if dir, err := p.a.c.RevealPath("restore-session", ""); err == nil {
						reveal(dir)
					}
				}},
				HSpacer{},
			}},
			Label{Text: t("log"), TextColor: grey},
			TextEdit{AssignTo: &p.logView, ReadOnly: true, VScroll: true, MinSize: Size{Height: 220}},
		},
	}
}

func (p *toolsPage) init() {
	p.driverDone = make(chan string, 1)
	p.showBackupDir()
}

func (p *toolsPage) showBackupDir() {
	dir := p.a.c.Settings.Get().Backups()
	if dir == settings.DefaultBackupDir() {
		dir += "（" + t("default_folder") + "）"
	}
	setText(p.backupDir, dir)
}

func (p *toolsPage) backup() {
	p.logs = -1
	p.a.showError(p.a.c.StartBackup())
}

func (p *toolsPage) variantKeys() []string {
	return []string{
		"",
		string(factory.VariantStandardCN),
		string(factory.VariantStandardIntl),
		string(factory.VariantMotionCN),
		string(factory.VariantMotionIntl),
		string(factory.VariantTrae),
		string(factory.VariantJD),
		string(factory.VariantWatcha),
	}
}

func (p *toolsPage) variantLabels(matched string) []string {
	base := []string{
		t("variant_auto"),
		t("variant_standard_cn"),
		t("variant_standard_intl"),
		t("variant_motion_cn"),
		t("variant_motion_intl"),
		t("variant_trae"),
		t("variant_jd"),
		t("variant_watcha"),
	}
	keys := p.variantKeys()
	for i, k := range keys {
		if matched != "" && k == matched {
			base[i] = t("variant_matched") + base[i]
		}
	}
	return base
}

func (p *toolsPage) lookupSn() {
	if p.restoreSnEdit == nil {
		return
	}
	raw := strings.TrimSpace(p.restoreSnEdit.Text())
	sn := strings.ToLower(strings.NewReplacer(":", "", "-", "", " ", "").Replace(raw))
	if len(sn) != 12 {
		return
	}
	origin := p.a.c.Settings.Get().EffectiveOrigin()
	go func() {
		prod := factory.LookupProduct(context.Background(), &http.Client{Timeout: 8 * time.Second}, origin, "", sn)
		p.a.mw.Synchronize(func() {
			if prod == "unknown" {
				p.matchedVariant = ""
				setVisible(p.restoreMatch, false)
				return
			}
			v := string(factory.ResolveVariant(prod, factory.IsIntlOrigin(origin)))
			p.matchedVariant = v
			labels := p.variantLabels(v)
			if p.restoreVariant != nil {
				_ = p.restoreVariant.SetModel(labels)
				for i, k := range p.variantKeys() {
					if k == v {
						_ = p.restoreVariant.SetCurrentIndex(i)
						setText(p.restoreMatch, labels[i])
						setVisible(p.restoreMatch, true)
						break
					}
				}
			}
		})
	}()
}

func (p *toolsPage) selectedVariant() string {
	variants := p.variantKeys()
	if p.restoreVariant != nil {
		if i := p.restoreVariant.CurrentIndex(); i >= 0 && i < len(variants) {
			return variants[i]
		}
	}
	return ""
}

func (p *toolsPage) restore() {
	if walk.MsgBox(p.a.mw, t("restore_go_q"), t("restore_confirm"), walk.MsgBoxOKCancel|walk.MsgBoxIconWarning) != walk.DlgCmdOK {
		return
	}
	p.logs = -1
	p.a.showError(p.a.c.StartRestoreVariant(p.fullBackup.Checked(), p.selectedVariant()))
}

func (p *toolsPage) chooseBackupDir() {
	if dir, ok := chooseFolder(p.a.mw, t("choose_backup"), p.a.c.Settings.Get().Backups()); ok {
		p.a.showError(p.a.c.SetBackupDir(dir))
		p.showBackupDir()
	}
}

func (p *toolsPage) installDriver() {
	if p.driverBusy {
		return
	}
	p.driverBusy = true
	setText(p.driverText, t("driver_installing"))
	dir := p.a.c.StateDir + `\driver`
	go func() {
		err := driver.Install(dir)
		p.a.mw.Synchronize(func() {
			p.driverBusy = false
			p.driverNext = time.Time{}
			if err != nil {
				walk.MsgBox(p.a.form(), t("driver_title"), t("err_driver")+"\r\n\r\n"+err.Error(), walk.MsgBoxIconError)
				return
			}
			walk.MsgBox(p.a.form(), t("driver_title"), t("driver_done"), walk.MsgBoxIconInformation)
		})
	}()
}

// askInstall offers to install the driver as soon as an AI Passport without one
// is plugged in, whichever page is open. It asks once per run; the button on the
// tools page and in the install dialog stays available.
func (p *toolsPage) askInstall() {
	if p.driverBusy || !p.a.driverMissing {
		return
	}
	if walk.MsgBox(p.a.form(), t("driver_title"), t("driver_ask"), walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) == walk.DlgCmdYes {
		p.installDriver()
	}
}

// checkDriver looks for an AI Passport without a driver every few seconds.
func (p *toolsPage) checkDriver() {
	select {
	case status := <-p.driverDone:
		p.a.driverMissing = status == driver.Missing
		if p.a.driverMissing && !p.a.driverAsked && !p.driverBusy {
			p.a.driverAsked = true
			// After this refresh, so the prompt's message loop does not run inside it.
			p.a.mw.Synchronize(p.askInstall)
		}
		if !p.driverBusy {
			if status == driver.Missing {
				setText(p.driverText, t("driver_missing"))
				p.driverText.SetTextColor(red)
			} else {
				setText(p.driverText, t("driver_ok"))
				p.driverText.SetTextColor(grey)
			}
		}
	default:
	}
	if time.Now().Before(p.driverNext) || p.driverBusy {
		return
	}
	p.driverNext = time.Now().Add(3 * time.Second)
	go func() {
		status := driver.Check()
		select {
		case p.driverDone <- status:
		default:
		}
	}()
}

func (p *toolsPage) refresh() {
	p.checkDriver()
	p.refreshInstaller()
	setEnabled(p.driverBtn, !p.driverBusy)
	c := p.a.c
	st := c.Flash.Snapshot()
	busy := st.Active || (c.Sync.Running() && c.Sync.Snapshot().Kind == "move")
	for _, b := range []*walk.PushButton{p.backupBtn, p.restoreBtn, p.localBtn, p.instBtn} {
		setEnabled(b, !busy)
	}
	setEnabled(p.restoreVariant, !busy)
	setEnabled(p.stopBtn, st.Active && st.Kind != "flash" && !st.Cancelling && cancellable(st.Stage))

	mine := st.Kind == "restore" || st.Kind == "backup"
	if !mine {
		setText(p.stage, t("r_idle"))
		sub := t("r_idle_sub")
		if st.Active && st.Kind == "flash" {
			sub = t("r_busy_flash")
		}
		setText(p.sub, sub)
		setText(p.hint, "")
		setText(p.saved, "")
		setVisible(p.openBtn, false)
		setProgress(p.bar, 0)
		return
	}
	stage, sub, hint := toolStageText(st)
	if p.a.driverMissing && (st.Stage == "waiting" || st.Stage == "failed") {
		hint = t("driver_missing_short")
	}
	setText(p.stage, stage)
	setText(p.sub, sub)
	setText(p.hint, hint)
	setProgress(p.bar, st.Percent)
	saved := ""
	if st.Kind == "backup" && st.File != "" {
		saved = t("b_saved_to") + "：" + st.File
	} else if st.Session != "" && !st.Active {
		saved = t("b_saved_to") + "：" + st.Session
	}
	setText(p.saved, saved)
	setVisible(p.openBtn, st.Session != "" && !st.Active)
	if p.logs != len(st.Logs) {
		p.logs = len(st.Logs)
		p.logView.SetText(crlf(strings.Join(st.Logs, "\n")))
		p.logView.SetTextSelection(len(p.logView.Text()), len(p.logView.Text()))
	}
}

// cancellable lists the stages before anything is written to the device.
func cancellable(stage string) bool {
	switch stage {
	case "preparing", "waiting", "connecting", "checking", "backup":
		return true
	}
	return false
}

// toolStageText is the headline, detail and warning of a restore or backup.
func toolStageText(st flasher.State) (stage, sub, hint string) {
	prefix := "r_"
	if st.Kind == "backup" {
		prefix = "b_"
	}
	key := func(k string) string {
		if i18n.Has(prefix + k) {
			return t(prefix + k)
		}
		if i18n.Has("r_" + k) {
			return t("r_" + k)
		}
		return stageName(k)
	}
	stage = key(st.Stage)
	if i18n.Has(prefix+st.Stage+"_sub") || i18n.Has("r_"+st.Stage+"_sub") {
		sub = key(st.Stage + "_sub")
	}
	switch st.Stage {
	case "waiting":
		if !st.StartedAt.IsZero() {
			sub = i18n.Waited(int(time.Since(st.StartedAt).Seconds()), waitMax)
		}
		switch st.Hint {
		case "multiple":
			hint = t("r_multiple")
		case "code43":
			hint = i18n.Code43(st.Port)
		case "not_seen":
			hint = t("r_not_seen")
		case "replug":
			hint = t("r_replug")
		}
	case "done":
		if st.Kind == "restore" {
			sub = t("r_done_sub")
			if !st.Restarted {
				sub = t("r_done_replug")
			}
			switch st.CardID {
			case "blank_ff", "blank_00":
				hint = t("r_blank_id")
			case "unknown":
				hint = t("r_unknown_id")
			}
		}
		if st.MAC != "" {
			sub += "\r\nMAC: " + st.MAC
		}
	case "failed":
		sub = i18n.ErrText(st.ErrorCode, st.Error)
	}
	return stage, sub, hint
}
