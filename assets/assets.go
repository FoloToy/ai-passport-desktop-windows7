// Package assets embeds the app and tab icons.
package assets

import _ "embed"

//go:embed icon.png
var Icon []byte

//go:embed tab_device.png
var TabDevice []byte

//go:embed tab_plays.png
var TabPlays []byte

//go:embed tab_me.png
var TabMe []byte
