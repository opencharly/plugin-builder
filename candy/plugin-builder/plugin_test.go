package builderkind

import (
	"context"
	"encoding/json"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func resolveRow(t *testing.T, key string, body any) (spec.ResolveOutput, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "b1", "body": body})
	if err != nil {
		t.Fatal(err)
	}
	hdr, err := json.Marshal(map[string]string{"key": key})
	if err != nil {
		t.Fatal(err)
	}
	out, rerr := server{NewMeta()}.Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: hdr})
	if rerr != nil {
		return spec.ResolveOutput{}, rerr
	}
	var ro spec.ResolveOutput
	if err := json.Unmarshal(out.GetResolve(), &ro); err != nil {
		t.Fatalf("decode resolve output: %v", err)
	}
	return ro, nil
}

func TestResolveRowCanonicalisesTheEntity(t *testing.T) {
	ro, err := resolveRow(t, "kind:builder", map[string]any{
		"kind":              "layer",
		"detect_file":       []string{"package.json"},
		"install_command":   map[string]string{"npm": "npm ci"},
		"path_contribution": []string{"node_modules/.bin"},
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if ro.Digest == "" {
		t.Error("the resolve reply carries no digest")
	}
	raw, err := json.Marshal(ro.Value)
	if err != nil {
		t.Fatal(err)
	}
	var got spec.Builder
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode resolved value as spec.Builder: %v", err)
	}
	if got.Kind != "layer" {
		t.Errorf("Kind = %q, want layer", got.Kind)
	}
	if len(got.DetectFiles) != 1 || got.DetectFiles[0] != "package.json" {
		t.Errorf("DetectFiles = %v, want [package.json]", got.DetectFiles)
	}
	if got.InstallCommands["npm"] != "npm ci" {
		t.Errorf("InstallCommands[npm] = %q, want npm ci", got.InstallCommands["npm"])
	}
	if len(got.PathContributions) != 1 || got.PathContributions[0] != "node_modules/.bin" {
		t.Errorf("PathContributions = %v, want [node_modules/.bin]", got.PathContributions)
	}
}

func TestResolveRowRefusesForeignKey(t *testing.T) {
	if _, err := resolveRow(t, "kind:init", map[string]any{}); err == nil {
		t.Fatal("resolve accepted a key for another word")
	}
	if _, err := resolveRow(t, "verb:builder", map[string]any{}); err == nil {
		t.Fatal("resolve accepted a non-kind key")
	}
}
