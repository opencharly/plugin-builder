// Command serve is the OUT-OF-PROCESS entrypoint for the builder kind plugin: a thin shim serving
// the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly in-process
// via plugins_generated.go).
package main

import (
	builderkind "github.com/opencharly/plugin-builder/candy/plugin-builder"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(builderkind.NewServer(), builderkind.CLIMain) }
