// Package version holds the build's commit, set at link time:
//
//	go build -ldflags "-X github.com/cinefilodelcazzo/api/internal/version.Commit=abc1234"
package version

// Commit is the short git commit the binary was built from ("dev" otherwise).
var Commit = "dev"
