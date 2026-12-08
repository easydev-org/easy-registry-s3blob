// Command registry runs a registry that contains ONLY the s3blob plugin, using
// the shared core/server bootstrap. Each plugin repo ships its own single-
// protocol registry binary this way.
package main

import (
	"flag"
	"log"
	"os"
	"time"

	_ "github.com/easydev-org/easy-registry-s3blob" // registers the s3 blob backend
	_ "github.com/easydev-org/easy-registry-generic" // the protocol this binary serves over s3
	"github.com/easydev-org/easy-registry/core/server"
)

func main() {
	listen := flag.String("listen", ":8080", "HTTP listen address")
	data := flag.String("data", "./data", "substrate root")
	selfBase := flag.String("self-base", "", "external base URL")
	proxy := flag.String("upstream-proxy", os.Getenv("HTTPS_PROXY"), "HTTP proxy for upstream fetches")
	backend := flag.String("blob-backend", "s3", "blob backend (s3)")
	flag.Parse()
	if err := server.Serve(server.Options{
		Listen: *listen, DataDir: *data, Protocols: []string{"generic"}, BlobBackend: *backend,
		SelfBase: *selfBase, UpstreamProxy: *proxy, GCInterval: time.Hour, GCGrace: time.Hour,
	}); err != nil {
		log.Fatal(err)
	}
}
