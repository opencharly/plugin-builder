package builder

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestTheKindResolvesToItsBody(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, body := range []spec.Opaque{
		{"description": "d", "bootstrap": map[string]any{"command": "pacstrap /rootfs", "box": "arch-builder"}},
		{"description": "d", "manager": map[string]any{"pixi": "arch-builder"}},
	} {
		seen, failed := plugintest.Resolve(t.Context(), t, plugin, "builder", spec.NodeInput{Identity: "n", Body: body})
		if failed != "" || !reflect.DeepEqual(seen.Value, body) {
			t.Errorf("resolved to %+v, error %q, want the body %+v", seen.Value, failed, body)
		}
	}
}
