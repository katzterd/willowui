//go:build !js

package widget

import "github.com/katzterd/willowui/internal/core"

func clipboardRead() (string, error) {
	return core.ClipboardRead()
}

func clipboardWrite(s string) {
	core.ClipboardWrite(s)
}
