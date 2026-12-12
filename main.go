//go:build windows

// AI Passport for Windows 7 / 8 / 8.1: a native Win32 client. Flashing,
// factory restore, backups and the play library come from the shared packages of
// github.com/FoloToy/ai-passport-desktop (pkg/core and below); this program adds the
// window (internal/ui) and the USB serial driver installer (internal/driver).
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/FoloToy/ai-passport-desktop/pkg/account"
	"github.com/FoloToy/ai-passport-desktop/pkg/core"
	"github.com/FoloToy/ai-passport-desktop/pkg/device"
	"github.com/FoloToy/ai-passport-desktop/pkg/esp"
	"github.com/FoloToy/ai-passport-desktop/pkg/factory"
	"github.com/FoloToy/ai-passport-desktop/pkg/flasher"
	"github.com/FoloToy/ai-passport-desktop/pkg/instance"
	"github.com/FoloToy/ai-passport-desktop/pkg/settings"
	"github.com/FoloToy/ai-passport-desktop/pkg/syncer"

	"github.com/FoloToy/ai-passport-desktop-windows7/internal/driver"
	"github.com/FoloToy/ai-passport-desktop-windows7/internal/i18n"
	"github.com/FoloToy/ai-passport-desktop-windows7/internal/ui"
)

var version = "0.4.2-dev"

func main() {
	selfTest := flag.Bool("self-test", false, "Check the bundled flasher stub, factory firmware and driver, print JSON and exit")
	stateDir := flag.String("state-dir", "", "Override the private settings directory")
	origin := flag.String("origin", "", "Override community site origin (defaults to saved region setting)")
	flag.Parse()
	if *selfTest {
		runSelfTest()
		return
	}

	dir := *stateDir
	if dir == "" {
		// Same folder as the desktop app (%APPDATA%\FoloToy\AI Passport); the
		// "AI Passport Plays" folder of earlier versions is moved there.
		var err error
		if dir, err = settings.StateDir(); err != nil {
			if !ui.Activate() {
				ui.Notice(err.Error())
			}
			os.Exit(1)
		}
	}
	store, err := settings.Open(dir)
	if err != nil {
		ui.Notice(err.Error())
		os.Exit(1)
	}
	i18n.Set(i18n.Pick(store.Get().Language, settings.SystemLanguage()))

	unlock, err := instance.Acquire(dir)
	if err != nil {
		if !ui.Activate() {
			ui.Notice(i18n.T("already_running"))
		}
		return
	}
	defer unlock()
	_ = store.MigrateLibrary()

	effectiveOrigin := *origin
	if effectiveOrigin == "" {
		effectiveOrigin = store.Get().EffectiveOrigin()
	}

	runner := device.Runner{}
	sync := syncer.New(syncer.NewClient(effectiveOrigin, version))
	c := core.New(version, dir, store, sync, flasher.New(runner), runner)
	c.CheckUpdatesInBackground()
	// The community account: the same session file and allowlist as the desktop app.
	acct, err := account.New(effectiveOrigin, "AIPassportPlays/"+version+" (windows7)", dir)
	if err != nil {
		acct = nil
	}
	if err := ui.Run(c, acct); err != nil {
		ui.Notice(err.Error())
		os.Exit(1)
	}
}

// runSelfTest is used by the packaging script to check the built program.
func runSelfTest() {
	stub, err := esp.StubSize()
	if err == nil {
		err = factory.Verify()
	}
	if err == nil && len(driver.INF) == 0 {
		err = fmt.Errorf("driver INF is empty")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "self-test failed:", err)
		os.Exit(1)
	}
	fmt.Printf(`{"passed":true,"version":%q,"edition":%q,"origin":%q,"chip":"ESP32-C3","stub_bytes":%d,"factory":%q}`+"\n", version, "win7-"+settings.BuildEdition, settings.DefaultOrigin(), stub, factory.Version)
}
