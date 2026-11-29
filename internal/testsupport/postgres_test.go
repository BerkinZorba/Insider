package testsupport

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStartPostgresWaitsForPublishedPort(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Docker CLI wrapper requires a POSIX executable script")
	}
	if os.Getenv("TEST_DATABASE_URL") != "" {
		t.Skip("requires the Docker-managed PostgreSQL path")
	}
	realDocker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	firstPortLookup := filepath.Join(dir, "first-port-lookup")
	t.Setenv("TEST_DOCKER_BINARY", realDocker)
	t.Setenv("TEST_DOCKER_FIRST_PORT_LOOKUP", firstPortLookup)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Delay discovery once while leaving container startup and PostgreSQL real.
	const docker = `#!/bin/sh
set -eu
if [ "$1" = port ] && [ ! -e "$TEST_DOCKER_FIRST_PORT_LOOKUP" ]; then
    : > "$TEST_DOCKER_FIRST_PORT_LOOKUP"
    exit 0
fi
exec "$TEST_DOCKER_BINARY" "$@"
`
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(docker), 0700); err != nil {
		t.Fatal(err)
	}
	StartPostgres(t)
	if _, err := os.Stat(firstPortLookup); err != nil {
		t.Fatalf("empty port response was not exercised: %v", err)
	}
}
