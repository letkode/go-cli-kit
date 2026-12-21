# `go-cli-kit`: módulo Go compartido por las herramientas de Letkode

Estado: **aprobado**. Sustituye la decisión 1 de `db-anon-dump/docs/superpowers/specs/2026-12-21-update-doctor-brief.md`.

## Intención
Que las herramientas de línea de comandos de Letkode tengan el mismo estilo y no dupliquen el código de
actualización. Vienen más paquetes, así que el código común se extrae ahora.

## Objetivos
- Módulo `github.com/letkode/go-cli-kit`, público, con `update`, `doctor` y `buildinfo`.
- Sin nada propio de una herramienta: nombres, repo, clave y textos los pone quien lo usa.
- Listo para que `dbanondump` lo use primero y `bwkeyssh` migre después.

## No objetivos
- Cambiar `dbanondump` o `bwkeyssh` (cada uno tendrá su propio diseño).
- Las comprobaciones de cada `doctor`, la lógica de `bw` y WSL (`bw.go`), y los comandos de la CLI.
- Actualización automática o en segundo plano.

Sería un fracaso que un `bwkeyssh` ya instalado dejara de poder actualizarse tras migrar, o que el módulo
instalara un binario sin verificar.

## Restricciones
- Solo librería estándar.
- `go 1.23` en `go.mod`, para no obligar a `dbanondump` a subir de versión. `strings.SplitSeq`, que usa el
  código actual, es de Go 1.24 y hay que sustituirlo.
- El mensaje firmado no cambia (`"release <versión sin v>\n" + checksums`) y la firma sigue en base64.

## Enfoques
| Enfoque | A favor | En contra |
|---|---|---|
| Copiar el código en `dbanondump` | Rápido, sin tocar `bwkeyssh` | Código de seguridad duplicado |
| **Módulo compartido (elegido)** | Un solo sitio para corregir; sirve a los paquetes nuevos | Tercer repo y migrar `bwkeyssh` |
| `update` sin firma | Muy rápido | No protege de un binario manipulado |

Se eligió el módulo porque habrá más paquetes.

## Paquetes

### `update`
Sale de `bwkeyssh/internal/update` (`update.go`, `sign.go` y sus tests).

- `Client`: los campos actuales (`Repo`, `API`, `Token`, `PublicKey`, `HTTP`) más:
  - `ChecksumsFile`: por defecto `checksums.txt`. La firma es ese nombre con `.sig`.
  - `TagPrefix`: el prefijo de los tags que usa `Version()`. Vacío significa sin prefijo; `bwkeyssh` pone `v`.
- `Latest`, `Version`, `Fetch`, `Replace`, `Sign`, `Verify`, `IsRelease`, `Newer`: mismo comportamiento.
- `ParsePublicKey(texto)` sustituye a `PublicKey()`: cada herramienta embebe su propio `release.pub`.
- Errores en inglés, con `ErrUnsigned` y `ErrNoPublicKey` comprobables con `errors.Is`.

### `cmd/relsign`
La herramienta de firma, con la ruta de la clave pública como parámetro:
`relsign genkey -pub RUTA` y `relsign sign -pub RUTA VERSIÓN ENTRADA SALIDA`. La clave privada se lee de
`RELEASE_SIGNING_KEY`. Conserva las protecciones actuales: no pisa una clave, no muestra la privada en pantalla y
no firma con una clave que no corresponda a la pública.

### `doctor`
Solo el formato de los resultados.

- `Finding`: `check`, `status` (`ok`, `warn`, `error`), `message`, `cause`, `fix`; mismos nombres en JSON.
- `Report`: acumula resultados, cuenta errores y los escribe como texto o JSON.
- Las etiquetas (`OK`, `AVISO`, `ERROR`, `Causa`, `Arreglo`) son configurables; por defecto en inglés.
- Con las etiquetas en español, la salida es idéntica a la de `bwkeyssh doctor`.
- Los códigos de salida los decide cada herramienta.

### `buildinfo`
`Version` (`dev`) y `Commit` (`none`), que se fijan con `-ldflags -X`, y `EnvPrefix(nombre)`. El nombre y el repo
de cada herramienta se quedan en ella. Es un paquete mínimo.

## Repo
Licencia MIT, `README.md` y `CHANGELOG.md` en inglés, CI en push y PR (`go vet`, `go test -race`,
`golangci-lint`, `govulncheck`, y los tests también con Go 1.23). Primer tag: `v0.1.0`.

## A criterio de quien lo implemente
Nombres internos, reparto en archivos y detalles de los tests, partiendo de los que ya existen.

## Para los diseños siguientes
- `dbanondump`: clave de firma propia (recomendada) o la de `bwkeyssh`.
