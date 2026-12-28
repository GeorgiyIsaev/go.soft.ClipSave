// Package assets хранит встроенные ресурсы приложения: значки для трея.
package assets

import _ "embed"

// IconICO — значок трея для Windows (формат .ico).
//
//go:embed icon.ico
var IconICO []byte

// IconPNG — значок трея для Linux (формат .png).
//
//go:embed icon.png
var IconPNG []byte
