// Package i18n holds the Chinese and English text of the Windows 7 client.
//
// web.json is exported from the desktop app's frontend/app.js (I18N.zh / I18N.en,
// string values only) so both clients use the same wording for stages, errors and
// hints; scripts/export-texts.sh refreshes it. native holds the text only this
// client needs; formatted strings are functions below.
package i18n

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/FoloToy/ai-passport-desktop/pkg/library"
)

//go:embed web.json
var webJSON []byte

var web struct {
	Zh map[string]string `json:"zh"`
	En map[string]string `json:"en"`
}

func init() {
	if err := json.Unmarshal(webJSON, &web); err != nil {
		panic("i18n: " + err.Error())
	}
}

// native is the text this client adds; each entry is {zh, en}.
var native = map[string][2]string{
	// Keep USB-only guidance when refreshing strings from the Bluetooth-capable desktop app.
	"tools_title":          {"设备工具", "Device Tools"},
	"tools_lead":           {"用数据线完成安装、备份和恢复。需要蓝牙的功能请使用手机 App 或新版桌面端。", "Install, back up and restore with a USB cable. Use the mobile app or modern desktop client for Bluetooth features."},
	"dev_lead":             {"用数据线把 AI Passport 接到电脑上，就能安装玩法、备份和恢复出厂。", "Connect AI Passport to this computer with a USB cable to install plays, back it up or restore it."},
	"ble_title":            {"蓝牙", "Bluetooth"},
	"ble_lead":             {"无线安装、蓝牙配网和编辑通行证需要用蓝牙连接设备。Windows 7 版暂不支持蓝牙，请使用安卓/iOS App 或新版桌面客户端；数据线工具已整合在左侧「设备工具」中。", "Wireless install, Bluetooth Wi-Fi setup and editing the Passport need Bluetooth. Windows 7 doesn't support BLE here—use the mobile app or modern desktop client; all USB-C tools are right in Device Tools on the left."},
	"t_edit_passport_sub":  {"需要用蓝牙连接，请在安卓 App 的「设备」页编辑。", "Needs Bluetooth. Edit it on the Device tab of the Android app."},
	"t_installer_sub":      {"用数据线装一次，之后就能用手机无线安装玩法。", "Install it once with a USB cable, then install plays from your phone wirelessly."},
	"t_installer_wifi_sub": {"需要蓝牙：设备进入安装模式后，在安卓 App 的「设备」页连接它再设置 Wi-Fi。", "Needs Bluetooth. When the device is in install mode, connect to it on the Device tab of the Android app and set up Wi-Fi."},
	"t_blufi_sub":          {"需要蓝牙：设备菜单里打开「BLUFI Setup」后，在安卓 App 里把 Wi-Fi 名称和密码发给设备。", "Needs Bluetooth. Open \"BLUFI Setup\" in the device menu, then send the Wi-Fi name and password from the Android app."},
	"app_title":            {"AI Passport", "AI Passport"},
	"edition":              {"Windows 7 版", "Windows 7 edition"},
	"col_name":             {"玩法", "App"},
	"col_category":         {"分类", "Category"},
	"col_author":           {"作者", "Author"},
	"col_downloads":        {"下载量", "Downloads"},
	"col_updated":          {"发布时间", "Published"},
	"col_status":           {"固件", "Firmware"},
	"all_categories":       {"全部分类", "All categories"},
	"only_ready":           {"只看已下载固件的", "Downloaded only"},
	"select_play":          {"在左边选择一个玩法。", "Pick an app on the left."},
	"fetch_btn":            {"下载固件", "Download firmware"},
	"fetching":             {"正在下载固件…", "Downloading firmware…"},
	"fetch_done":           {"固件已下载，可以安装了。", "Firmware downloaded. You can install it now."},
	"port_label":           {"设备", "Device"},
	"choose_port":          {"请选择设备。", "Choose a device."},
	"close":                {"关闭", "Close"},
	"log":                  {"日志", "Log"},
	"device_busy":          {"正在操作设备", "Device busy"},
	"busy_close":           {"请等待刷机、备份或恢复出厂完成后再关闭，否则设备可能无法启动。", "Wait for the install, backup or factory restore to finish before closing; otherwise the device may not start."},
	"already_running":      {"程序已经在运行了。", "The app is already running."},
	"lang_restart":         {"语言会在下次打开程序时生效。", "The language changes the next time you open the app."},
	"lang_zh":              {"中文", "中文"},
	"lang_en":              {"English", "English"},
	"choose_library":       {"选择玩法存储目录", "Choose the library folder"},
	"choose_backup":        {"选择备份目录", "Choose the backup folder"},
	"no_library":           {"还没有玩法。请先在下面选择存储目录，然后点“开始更新”。", "No apps yet. Choose a library folder below, then click “Start download”."},
	"library_empty":        {"没有符合条件的玩法。", "No apps match."},
	"sync_phase":           {"更新玩法库：", "Updating: "},
	"driver_title":         {"USB 串口驱动", "USB serial driver"},
	"driver_ok":            {"没有发现缺少驱动的 AI Passport。如果插上设备后“设备管理器”里出现黄色感叹号，再点“安装驱动”。", "No AI Passport without a driver was found. If the device shows a yellow exclamation mark in Device Manager after you plug it in, click “Install driver”."},
	"driver_missing":       {"这台电脑还没有 AI Passport 的串口驱动（Windows 7/8 需要安装一次）。点“安装驱动”，在弹出的窗口里点“是”；如果提示“无法验证发布者”，选“始终安装此驱动程序软件”。装好后重新插拔设备。", "This PC has no driver for the AI Passport serial port (Windows 7/8 need it installed once). Click “Install driver” and answer “Yes”; if Windows cannot verify the publisher, choose “Install this driver software anyway”. Reconnect the device afterwards."},
	"driver_ask":           {"插着的 AI Passport 还没有串口驱动，Windows 7/8 需要安装一次才能刷机和备份。现在安装吗？\r\n\r\n点“是”后 Windows 会请求管理员权限，请点“是”；如果提示“无法验证发布者”，选“始终安装此驱动程序软件”。装好后重新插拔设备。", "Your AI Passport is plugged in, but this PC has no driver for its USB serial port. Windows 7 and 8 need it installed once before you can install apps or back up. Install it now?\r\n\r\nWindows will ask for administrator permission; click “Yes”. If Windows can't verify the publisher, choose “Install this driver software anyway”. Reconnect the device afterwards."},
	"driver_missing_short": {"找不到设备，因为这台电脑还没有 AI Passport 的串口驱动。点“安装驱动”，装好后重新插拔设备。", "Can't find the device because this PC has no driver for the AI Passport serial port. Click “Install driver”, then reconnect the device."},
	"driver_install":       {"安装驱动", "Install driver"},
	"driver_installing":    {"正在安装驱动…", "Installing the driver…"},
	"driver_done":          {"驱动已安装，请重新插拔设备。", "Driver installed. Reconnect the device."},
	"err_driver":           {"驱动没有装好。可以按 README 的说明用 Zadig 手动安装。", "The driver was not installed. See the README to install it with Zadig."},
	"website":              {"玩法社区网站", "Community website"},
	"factory_fw":           {"出厂固件", "Factory firmware"},
	"default_folder":       {"默认", "default"},
	"stage_preparing":      {"正在准备", "Preparing"},
	"stage_waiting":        {"正在等待设备", "Waiting for the device"},
	"stage_verifying":      {"正在校验", "Verifying"},
	"stage_resetting":      {"正在重启设备", "Restarting the device"},
	"stage_cardid":         {"正在检查身份区", "Checking the identity area"},
	"stage_backup":         {"正在备份", "Backing up"},
	"backup_go":            {"开始备份", "Start backup"},
	"restore_go_q":         {"确定要恢复出厂固件吗？", "Restore the factory firmware?"},
	"tab_details":          {"详情", "Details"},
	"official":             {"官方", "Official"},
	"updated_at":           {"更新于", "Updated"},
	"published_at":         {"发布于", "Published"},
	"never_synced":         {"玩法库还没有下载。", "The library has not been downloaded yet."},
	"plays_summary":        {"共 %d 款玩法，%d 款可安装", "%d apps, %d installable"},
	"synced_at":            {"上次更新：%s", "Last update: %s"},
	// The account, the Me tab and the tools (formatted texts of community.js and tools.js).
	"welcome_back_n":        {"欢迎，%s", "Welcome, %s"},
	"followers_n":           {"关注者 %d", "%d followers"},
	"c_avg_n":               {"%s 分 · %d 人评价", "%s · %d reviews"},
	"c_replying_n":          {"回复 %s", "Replying to %s"},
	"c_col_body":            {"内容", "Comment"},
	"me_lists":              {"我的内容", "My content"},
	"me_more":               {"账号与协议", "Account and terms"},
	"me_col_title":          {"标题", "Title"},
	"me_col_date":           {"时间", "Date"},
	"me_open_hint":          {"双击一行打开玩法。", "Double-click a row to open the play."},
	"ok":                    {"确定", "OK"},
	"usb_many_n":            {"连接了 %d 台设备，一次只能操作一台。", "%d devices are connected. Connect one at a time."},
	"dev_last_play_n":       {"上次安装：%s", "Last installed: %s"},
	"dev_seen_n":            {"上次连接：%s", "Last connected: %s"},
	"help_item1":            {"换一根能传数据的 USB 线（有些线只能充电），直接插在电脑上，不要经过扩展坞。", "Use a USB cable that carries data (some only charge), plugged straight into the computer rather than a hub."},
	"help_item2":            {"请确认设备已开机；认不出时请关闭其他串口工具，重新插拔数据线或换一个 USB 口。", "Make sure the device is powered on. If not detected, close other serial tools, replug the cable, or try another USB port."},
	"help_item3":            {"Windows 7/8 第一次使用前要安装一次串口驱动：在「设备」页点“安装驱动”。", "Windows 7 and 8 need the USB serial driver once: click “Install driver” on the Device tab."},
	"help_item4":            {"装好驱动后，在“设备管理器”的“端口 (COM 和 LPT)”里能看到设备；看不到时重新插拔一次。", "With the driver installed, the device shows under “Ports (COM & LPT)” in Device Manager. If it doesn't, unplug it and plug it back in."},
	"help_item5":            {"刷机失败、设备无法启动时，可以在「设备」页的「设备工具」里恢复出厂。", "If installing fails or the device won't start, restore the default play from Device Tools on the Device tab."},
	"file_filter":           {"固件文件", "Firmware files"},
	"file_all":              {"所有文件", "All files"},
	"backups_col_kind":      {"类型", "Type"},
	"backup_mac_n":          {"设备 MAC：%s", "Device MAC: %s"},
	"batch_lead_n":          {"下载玩法社区首页第一屏 %d 个玩法的固件，下载后可以离线刷机，适合展会使用。固件服务器有下载频率限制，被限流时会自动等待后继续。", "Download the firmware of the %d plays on the first screen of the community so they can be installed offline, for example at a show. The firmware server limits downloads; when it does, the download waits and then continues."},
	"batch_running_n":       {"正在下载 %d / %d", "Downloading %d / %d"},
	"batch_done_n":          {"已下载 %d / %d", "Downloaded %d / %d"},
	"batch_failed_n":        {"，%d 个失败", ", %d failed"},
	"batch_wait_n":          {"固件服务器限流中，%s 后继续", "The firmware server is limiting downloads. Continuing in %s"},
	"sort_newest":           {"最新", "Newest"},
	"sort_downloads":        {"下载", "Downloads"},
	"operator_label":        {"运营主体", "Operator"},
	"operator_cn":           {"上海喜梨信息科技有限公司", "Shanghai SiliconPear Technology Co., Ltd."},
	"operator_global":       {"喜梨科技香港有限公司", "SiliconPear Technology (Hong Kong) Limited"},
	"sort_hearts":           {"点赞", "Likes"},
	"online_mode":           {"在线模式", "Online mode"},
	"online_loading":        {"正在加载在线玩法列表…", "Loading online apps…"},
	"online_failed":         {"无法加载在线玩法列表，请检查网络后重试。", "Couldn't load the online catalog. Check your connection and retry."},
	"online_retry":          {"重试", "Retry"},
	"online_plays_n":        {"在线模式 · 共 %d 款玩法", "Online mode · %d apps"},
	"online_showing_n":      {"已加载 %d / 共 %d 款玩法", "Showing %d of %d apps"},
	"online_load_more":      {"加载更多", "Load more"},
	"online_loading_more":   {"正在加载…", "Loading…"},
	"filter_all_devices":    {"全部机型", "All devices"},
	"filter_motion_only":    {"AI Passport Motion 体感", "AI Passport Motion"},
	"motion_badge":          {"体感专属", "Motion"},
	"offline_title":         {"离线玩法封面", "Offline covers"},
	"offline_sub":           {"默认在线浏览，不占用磁盘。如需离线保存，点下方按钮仅下载玩法信息与封面（固件仍按需下载）。", "Online browsing is enabled by default. To browse offline, download play metadata and covers here (firmware downloads on demand)."},
	"offline_start":         {"下载离线封面", "Download covers"},
	"offline_stop":          {"停止下载", "Stop download"},
	"offline_refresh":       {"更新离线封面", "Update covers"},
	"region_title":          {"社区站点", "Community region"},
	"region_cn":             {"国内版 (folotoy.cn)", "China (folotoy.cn)"},
	"region_global":         {"国际版 (folotoy.com)", "Global (folotoy.com)"},
	"region_switched":       {"已切换站点，正在刷新列表。", "Region updated. Refreshing catalog."},
	"app_update_check":      {"检查客户端更新", "Check app updates"},
	"app_update_checking":   {"正在检查更新…", "Checking for updates…"},
	"app_update_latest":     {"当前已是最新版本。", "You're up to date."},
	"app_update_avail_n":    {"发现新版本 v%s", "Update available: v%s"},
	"app_update_download":   {"下载新版", "Download update"},
	"app_update_prompt_n":   {"发现 Windows 7 客户端新版本 v%s（当前 v%s）。\r\n\r\n%s\r\n\r\n是否在浏览器中下载安装包？", "A new Windows 7 client v%s is available (current v%s).\r\n\r\n%s\r\n\r\nOpen the download in your browser?"},
	"restore_variant":       {"出厂固件版本", "Default firmware"},
	"variant_auto":          {"自动识别机型（推荐）", "Auto-detect device (recommended)"},
	"variant_standard_cn":   {"AI Passport 标准版（国内）", "AI Passport Standard (China)"},
	"variant_standard_intl": {"AI Passport 标准版（海外）", "AI Passport Standard (Global)"},
	"variant_motion_cn":     {"AI Passport Motion（国内）", "AI Passport Motion (China)"},
	"variant_motion_intl":   {"AI Passport Motion（海外）", "AI Passport Motion (Global)"},
	"variant_trae":          {"TRAE 联名定制版（活动）", "TRAE Edition (Partner)"},
	"variant_jd":            {"京东 Joy 联名版（活动）", "JD Edition (Partner)"},
	"variant_watcha":        {"Watcha 活动定制版（活动）", "Watcha Event Edition"},
	"variant_sn_ph":         {"输入设备 SN 自动高亮推荐（选填）", "Enter 12-hex SN to highlight match (optional)"},
	"variant_sn_btn":        {"按 SN 匹配", "Match SN"},
	"variant_matched":       {"★ 已匹配推荐：", "★ Matched: "},
}

// Lang is "zh" or "en".
type Lang string

// Pick resolves the saved setting ("zh", "en" or "" for the system language).
func Pick(saved, system string) Lang {
	switch {
	case saved == "en":
		return "en"
	case saved == "zh":
		return "zh"
	case strings.HasPrefix(system, "en"):
		return "en"
	}
	return "zh"
}

var current Lang = "zh"

// Set chooses the language for T. Call it once before the UI is built.
func Set(l Lang) { current = l }

// Current returns the language in use.
func Current() Lang { return current }

// T returns the text for key, falling back to Chinese and then to the key itself.
func T(key string) string {
	if n, ok := native[key]; ok {
		if current == "en" && n[1] != "" {
			return n[1]
		}
		return n[0]
	}
	if current == "en" {
		if v, ok := web.En[key]; ok {
			return v
		}
	}
	if v, ok := web.Zh[key]; ok {
		return v
	}
	return key
}

// Tf formats a native text that has %-verbs.
func Tf(key string, args ...any) string { return fmt.Sprintf(T(key), args...) }

// Has reports whether key has a translation.
func Has(key string) bool {
	if _, ok := native[key]; ok {
		return true
	}
	_, ok := web.Zh[key]
	return ok
}

// ErrText translates an error code (core.Code, flasher and syncer codes); fallback
// is the raw message shown when the code is unknown.
func ErrText(code, fallback string) string {
	if code != "" && Has("err_"+code) {
		return T("err_" + code)
	}
	if fallback != "" {
		return fallback
	}
	return T("err_other")
}

// Text returns the text in the current language, falling back to the other one.
func Text(t library.Text) string {
	if current == "en" && t.En != "" {
		return t.En
	}
	if t.Zh != "" {
		return t.Zh
	}
	return t.En
}

// The formatted texts of frontend/app.js.

func Results(n int) string {
	if current == "en" {
		return fmt.Sprintf("%d apps", n)
	}
	return fmt.Sprintf("共 %d 款玩法", n)
}

func Throttled(wait string) string {
	if current == "en" {
		return "The firmware server is rate limiting; resuming in " + wait
	}
	return "固件服务器限流中，" + wait + " 后自动继续"
}

func FirmwareProgress(a, b int) string {
	if current == "en" {
		return fmt.Sprintf("Firmware %d / %d", a, b)
	}
	return fmt.Sprintf("固件 %d / %d", a, b)
}

func FetchWait(wait string) string {
	if current == "en" {
		return "The firmware server is busy. Try again in " + wait + "."
	}
	return "固件服务器繁忙，请在 " + wait + " 后重试。"
}

func SyncCounts(added, updated, removed int) string {
	if current == "en" {
		return fmt.Sprintf("%d new, %d updated, %d removed", added, updated, removed)
	}
	return fmt.Sprintf("新增 %d，更新 %d，下架 %d", added, updated, removed)
}

func BannerUpdate(n int) string {
	if current == "en" {
		return fmt.Sprintf("%d new or updated apps are available.", n)
	}
	return fmt.Sprintf("玩法社区有 %d 个新玩法或更新。", n)
}

func Waited(s, max int) string {
	if current == "en" {
		return fmt.Sprintf("Waited %d s (up to %d s)", s, max)
	}
	return fmt.Sprintf("已等待 %d 秒（最多 %d 秒）", s, max)
}

func Code43(port string) string {
	if current == "en" {
		return "Windows reports a USB error on " + port + ". Unplug and replug the device once."
	}
	return "Windows 报告设备 USB 异常（" + port + "），请拔插一次设备。"
}

// Bytes formats a size as KB / MB / GB.
func Bytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
