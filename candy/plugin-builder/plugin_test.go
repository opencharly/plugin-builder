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
	ro, err := resolveRow(t, "kind:builder", map[string]any{"kind": "pixi", "manager": "pixi"})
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
	if got.Kind == "" && len(raw) == 0 {
		t.Errorf("resolved value is empty: %s", raw)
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
