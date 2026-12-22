# go-cli-kit

[English](README.md)

Código compartido por las herramientas de línea de comandos de Letkode escritas en Go. Go 1.23 o posterior; la única
dependencia es `github.com/BurntSushi/toml`.

| Paquete | Qué hace |
|---|---|
| `update` | Descarga una release firmada de GitHub y reemplaza el ejecutable. |
| `doctor` | Escribe los resultados de las comprobaciones de una herramienta como texto o JSON. |
| `buildinfo` | Versión y commit fijados al compilar. |
| `i18n` | Elige el idioma (inglés o español) y traduce los mensajes. |
| `userconfig` | Encuentra y lee el `config.toml` personal de una herramienta. |
| `cmd/relsign` | Crea la clave de firma y firma las releases. |

## update

La herramienta incluye su clave pública y aporta su repositorio y los nombres de sus archivos. Sin una firma válida no
se instala nada.

```go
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

`ChecksumsFile` es `checksums.txt` por defecto; la firma lleva ese nombre más `.sig`. Use `TagPrefix` (por ejemplo
`"v"`) si los tags llevan prefijo y llama a `Version`.

## Firmar releases

Añada el módulo al `go.mod` de la herramienta y cree la clave una sola vez. La mitad privada va directo a un secreto y
nunca se muestra:

```bash
go run github.com/letkode/go-cli-kit/cmd/relsign genkey -pub release.pub | gh secret set RELEASE_SIGNING_KEY
```

Suba `release.pub`. En el workflow de la release, con `RELEASE_SIGNING_KEY` en el entorno:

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
err := report.WriteText(os.Stdout, doctor.LabelsFor(lang)) // o report.WriteJSON(os.Stdout)
```

`Labels` traduce la salida; el código de salida lo decide la herramienta (`report.Errors()`).

## buildinfo

```bash
go build -ldflags "-X github.com/letkode/go-cli-kit/buildinfo.Version=1.0.0 -X github.com/letkode/go-cli-kit/buildinfo.Commit=abc123"
```

`buildinfo.EnvPrefix("my-tool")` es el prefijo de las variables de entorno de la herramienta: `MY_TOOL_`.

## Idiomas

Cada herramienta elige su idioma en este orden: la variable de entorno de la herramienta (`buildinfo.EnvPrefix(nombre)+"LANG"`, por ejemplo `MYTOOL_LANG`),
`[ui] language` de su `config.toml` personal, el idioma del sistema (`LC_ALL`, `LC_MESSAGES`, `LANG`) y, si ninguno
es compatible, inglés.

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

// Un texto que falta en un idioma sale en inglés. Un test comprueba que no falte ninguno:
//   if diff := i18n.Parity(tables); diff != nil { t.Fatal(diff) }
```

Reglas de los textos: un mensaje sin argumentos se usa tal cual (escriba `50% de descuento`); uno con argumentos pasa
por `fmt.Sprintf` (escriba `50%% de descuento`). Una traducción puede reordenar los argumentos con `%[2]d de %[1]s`;
`Parity` comprueba que cada marcador siga recibiendo el mismo argumento. En Windows el idioma del sistema es el idioma
de pantalla; Git Bash suele definir `LANG` por su cuenta, y esa variable gana.

`userconfig.SetLanguage(path, lang)` guarda la elección sin tocar el resto del archivo (comentarios, saltos de línea,
permisos y enlaces simbólicos). Si no puede editarlo con seguridad, devuelve un error y deja el archivo como estaba. Los textos del propio módulo
están traducidos: `doctor.LabelsFor(lang)` para las etiquetas y `update.Message(err, lang)` (con el archivo o la versión, si la hay) para los errores de
`update` (`ErrUnsigned`, `ErrNoPublicKey`, `ErrSignatureMismatch`, `ErrChecksumMismatch` y `ErrNoAsset` se comprueban
con `errors.Is`).

## Desarrollo

`make test` y `make vet` se ejecutan en Docker.
