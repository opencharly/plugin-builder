// Package builderkind is the importable form of charly's `builder` plugin KIND: the authored
// `builder:` entity is decoded into the contract's spec.Builder and served on the method table's
// `resolve` row. Usable COMPILED-IN (NewServer via plugins_generated.go) OR served OUT-OF-PROCESS
// by the cmd/serve shim.
package builderkind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its kind capability
// (Class "kind", word "builder", gate def `#BuilderInput`) and the CUE schema that defines it.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "kind", Word: "builder", InputDef: "#BuilderInput"}},
		schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the constructor cmd/serve passes to transport.Main and
// the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the `builder` word: the authored entity is decoded into
// spec.Builder and returned as `#ResolveOutput{value, digest}`.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	if _, err := servedWord(in.GetHeaderJson()); err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("builder kind: decode node: %w", err)
		}
	}
	body, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("builder kind: marshal body: %w", err)
	}
	var entity spec.Builder
	if len(body) > 0 && string(body) != "null" {
		if err := json.Unmarshal(body, &entity); err != nil {
			return nil, fmt.Errorf("builder kind: decode entity: %w", err)
		}
	}
	raw, err := json.Marshal(entity)
	if err != nil {
		return nil, fmt.Errorf("builder kind: marshal entity: %w", err)
	}
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("builder kind: decode resolved value: %w", err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("builder kind: marshal resolved value: %w", err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("builder kind: digest resolved value: %w", err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("builder kind: marshal reply: %w", err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// servedWord reads the call's registry key from the call header (`<role>:<word>`, D-ROLE-6) and
// refuses anything that is not this plugin's kind word.
func servedWord(headerJSON []byte) (string, error) {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return "", fmt.Errorf("builder kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return "", fmt.Errorf("builder kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	if word != "builder" {
		return "", fmt.Errorf("builder kind: key %q does not name this plugin's word", h.Key)
	}
	return word, nil
}

// CLIMain is the command-mode entry: a kind serves the `resolve` row and has no CLI.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-builder: no command mode (asked with %v); a kind serves the `resolve` row\n", args)
	return 2
}
