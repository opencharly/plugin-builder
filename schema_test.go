package builder

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestABuilderDoesExactlyOneThing(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Builder": {
			`{"description":"d","bootstrap":{"command":"pacstrap /rootfs"}}`:                           true,
			`{"description":"d","bootstrap":{"command":"pacstrap /rootfs","box":"arch.arch-builder"}}`: true,
			`{"description":"d","manager":{"pixi":"arch-builder","npm":"arch-builder"}}`:               true,
			`{"description":"d"}`:                                                               false,
			`{"bootstrap":{"command":"pacstrap /rootfs"}}`:                                      false,
			`{"description":"d","bootstrap":{"box":"arch-builder"}}`:                            false,
			`{"description":"d","bootstrap":{"command":"c"},"manager":{"pixi":"arch-builder"}}`: false,
			`{"description":"d","manager":{"pixi":["arch-builder"]}}`:                           false,
			`{"description":"d","manager":{"pixi":"Arch Builder"}}`:                             false,
			`{"description":"d","manager":{"pixi":"arch-builder"},"detect_file":"pixi.toml"}`:   false,
			`{"description":"d","kind":"layer","install_command":{"npm":"npm ci"}}`:             false,
		},
	})
}
