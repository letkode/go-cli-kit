# go-cli-kit

[Español](README.es.md)

Code shared by Letkode's command line tools written in Go. Go 1.23 or later; the only dependency is
`github.com/BurntSushi/toml`.

| Package | What it does |
|---|---|
| `update` | Downloads a signed GitHub release and replaces the executable. |
| `doctor` | Writes the findings of a tool's health checks as text or JSON. |
| `buildinfo` | Version and commit set at build time. |
| `i18n` | Picks the language (English or Spanish) and translates messages. |
| `userconfig` | Finds and reads the personal `config.toml` of a tool. |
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
err := report.WriteText(os.Stdout, doctor.LabelsFor(lang)) // or report.WriteJSON(os.Stdout)
```

`Labels` translates the output; the exit code is the tool's decision (`report.Errors()`).

## buildinfo

```bash
go build -ldflags "-X github.com/letkode/go-cli-kit/buildinfo.Version=1.0.0 -X github.com/letkode/go-cli-kit/buildinfo.Commit=abc123"
```

`buildinfo.EnvPrefix("my-tool")` is the prefix of the tool's environment variables: `MY_TOOL_`.

## Languages

Every tool resolves its language in this order: the tool's environment variable (`buildinfo.EnvPrefix(name)+"LANG"`, such as `MYTOOL_LANG`), `[ui] language` of
its personal `config.toml`, the system language (`LC_ALL`, `LC_MESSAGES`, `LANG`) and, if none is supported, English.

```go
envPrefix := buildinfo.EnvPrefix("mytool") // MYTOOL_
cfgPath, _ := userconfig.Path("mytool", os.Getenv(envPrefix+"CONFIG")) // ~/.config/mytool/config.toml
saved, _ := userconfig.Load(cfgPath)
lang := i18n.Resolve(os.Getenv(envPrefix+"LANG"), saved.Language, i18n.SystemLang(os.Getenv))

var tables = i18n.Tables{
	i18n.En: {"docker.missing": "Docker is not available"},
	i18n.Es: {"docker.missing": "Docker no está disponible"},
}
tr := i18n.New(tables).For(lang)
fmt.Println(tr.T("docker.missing"))

// A text missing in a language falls back to English. Test that none is missing:
//   if diff := i18n.Parity(tables); diff != nil { t.Fatal(diff) }
```

Rules for the texts: a message with no arguments is used as is (write `50% off`); one with arguments goes through
`fmt.Sprintf` (write `50%% off`). A translation may reorder arguments with `%[2]d de %[1]s`; `Parity` checks that each
verb still meets the same argument. On Windows the system language is the display language of Windows; Git Bash
usually sets `LANG` itself, which wins.

`userconfig.SetLanguage(path, lang)` saves the choice, keeping the rest of the file (comments, line endings,
permissions, symbolic links). It refuses with an error, and leaves the file untouched, when it cannot edit it safely. The module's own texts are
translated: `doctor.LabelsFor(lang)` for the labels, and `update.Message(err, lang)` (with the file or version when there is one) for the errors of `update`
(`ErrUnsigned`, `ErrNoPublicKey`, `ErrSignatureMismatch`, `ErrChecksumMismatch` and `ErrNoAsset` can be checked with
`errors.Is`).

## Development

`make test` and `make vet` run in Docker.
