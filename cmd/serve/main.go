// Command serve runs the plugin as a file of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	group "github.com/opencharly/plugin-group"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(group.NewServer()) }
