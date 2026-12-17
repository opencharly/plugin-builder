package builderkind

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashicorp/go-hclog"
	goplugin "github.com/hashicorp/go-plugin"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"github.com/opencharly/spec/transport"
)

// TestServeOverGoPluginGRPC proves the out-of-process placement end to end: the cmd/serve binary
// (transport.Main(NewServer(), CLIMain)) completes the go-plugin handshake, answers describe from
// sdk.Meta with kind:builder, and answers the resolve row over gRPC with the canonical builder
// entity and its digest.
func TestServeOverGoPluginGRPC(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "plugin-builder-serve")
	build := exec.Command("go", "build", "-o", bin, "./cmd/serve")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build cmd/serve: %v\n%s", err, out)
	}
	client := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  transport.Handshake,
		Plugins:          transport.PluginMap(nil),
		Cmd:              exec.Command(bin),
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		AutoMTLS:         true,
		Logger:           hclog.NewNullLogger(),
	})
	defer client.Kill()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rpcClient, err := client.Client()
	if err != nil {
		t.Fatalf("go-plugin client: %v", err)
	}
	raw, err := rpcClient.Dispense(transport.DispenseKey)
	if err != nil {
		t.Fatalf("dispense: %v", err)
	}
	conn, ok := raw.(*transport.Conn)
	if !ok {
		t.Fatalf("dispensed %T, want *transport.Conn", raw)
	}
	caps, err := conn.Charly.Describe(ctx, &pb.Empty{})
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	found := false
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "kind" && c.GetWord() == "builder" {
			found = true
		}
	}
	if !found {
		t.Fatalf("describe provided %v, want kind:builder", caps.GetProvided())
	}

	node, err := json.Marshal(map[string]any{
		"identity": "my-builder",
		"body": map[string]any{
			"kind":            "layer",
			"detect_file":     []string{"package.json"},
			"install_command": map[string]string{"npm": "npm ci"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	hdr, _ := json.Marshal(map[string]string{"key": "kind:builder"})
	out, err := conn.Charly.Resolve(ctx, &pb.ResolveInput{Resolve: node, HeaderJson: hdr})
	if err != nil {
		t.Fatalf("resolve row: %v", err)
	}
	var ro spec.ResolveOutput
	if err := json.Unmarshal(out.GetResolve(), &ro); err != nil {
		t.Fatalf("decode #ResolveOutput: %v", err)
	}
	if ro.Digest == "" {
		t.Error("the resolve reply carries no digest")
	}
	rawVal, err := json.Marshal(ro.Value)
	if err != nil {
		t.Fatal(err)
	}
	var got spec.Builder
	if err := json.Unmarshal(rawVal, &got); err != nil {
		t.Fatalf("decode value as spec.Builder: %v", err)
	}
	if got.Kind != "layer" || got.InstallCommands["npm"] != "npm ci" {
		t.Errorf("resolve value = %+v, want kind layer and npm install command", got)
	}
}
