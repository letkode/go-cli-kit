# go-cli-kit

Code shared by Letkode's command line tools written in Go. Standard library only, Go 1.23 or later.

| Package | What it does |
|---|---|
| `update` | Downloads a signed GitHub release and replaces the executable. |
| `doctor` | Writes the findings of a tool's health checks as text or JSON. |
| `buildinfo` | Version and commit set at build time. |
| `cmd/relsign` | Creates the signing key and signs releases. |

## update

The tool embeds its public key and brings its own repository and file names. Nothing is installed without a
valid signature.

```go
import (
	"context"
	_ "embed"
	"os"
	"path/filepath"

	"github.com/letkode/go-cli-kit/buildinfo"
	"github.com/letkode/go-cli-kit/update"
)

//go:embed release.pub
var releasePub string

func selfUpdate(ctx context.Context) error {
	key, err := update.ParsePublicKey(releasePub)
	if err != nil {
		return err
	}
	client := update.Client{Repo: "owner/tool", PublicKey: key, ChecksumsFile: "SHA256SUMS"}
	release, err := client.Latest(ctx)
	if err != nil || !update.Newer(release.Version, buildinfo.Version) {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return err
	}
	staged := self + ".new"
	defer os.Remove(staged)
	if err := client.Fetch(ctx, release, "tool-linux-amd64", staged); err != nil {
		return err
	}
	return update.Replace(self, staged)
}
```

`ChecksumsFile` defaults to `checksums.txt`; the signature is that name plus `.sig`. Set `TagPrefix` (for
example `"v"`) if tags carry one and you call `Version`.

## Signing releases

Add the module to the tool's `go.mod`, then, once, create the key. The private half goes straight into a secret
and is never shown:

```bash
go run github.com/letkode/go-cli-kit/cmd/relsign genkey -pub release.pub | gh secret set RELEASE_SIGNING_KEY
```

Commit `release.pub`. In the release workflow, with `RELEASE_SIGNING_KEY` in the environment:

```bash
go run github.com/letkode/go-cli-kit/cmd/relsign sign -pub release.pub "$VERSION" SHA256SUMS SHA256SUMS.sig
```

## doctor

```go
report := &doctor.Report{}
report.OK("docker", "docker is available")
report.Add(doctor.Finding{
	Check: "config", Status: doctor.StatusError, Message: "config.yaml is not valid",
	Cause: "unknown key", Fix: "run: tool validate",
})
err := report.WriteText(os.Stdout, doctor.Labels{}) // or report.WriteJSON(os.Stdout)
```

`Labels` translates the output; the exit code is the tool's decision (`report.Errors()`).

## buildinfo

```bash
go build -ldflags "-X github.com/letkode/go-cli-kit/buildinfo.Version=1.0.0 -X github.com/letkode/go-cli-kit/buildinfo.Commit=abc123"
```

`buildinfo.EnvPrefix("my-tool")` is the prefix of the tool's environment variables: `MY_TOOL_`.

## Development

`make test` and `make vet` run in Docker.
