// Package version holds the build's version (`git describe --tags --always`), set at link time:
//
//	go build -ldflags "-X github.com/cinefilodelcazzo/api/internal/version.Version=v1.0.0"
package version

// Version is the git describe output the binary was built from ("dev" otherwise).
var Version = "dev"
