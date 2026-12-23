# Changelog

## 0.3.0

- The module path is now `go.letkode.cl/cli-kit` (it was `github.com/letkode/go-cli-kit`). Change the import path
  and run `go get go.letkode.cl/cli-kit@v0.3.0`. Nothing else changes. Versions 0.1.0 and 0.2.0 keep the old path.

## 0.2.0

- `i18n`: language selection (environment variable, saved preference, system language, English) and translation
  tables with a parity check.
- `userconfig`: path and reading of the personal `config.toml`, and saving `[ui] language`.
- `doctor.LabelsFor` and `update.Message`: the module's own texts in English and Spanish.
- `update`: new `ErrSignatureMismatch`, `ErrChecksumMismatch` and `ErrNoAsset`; error texts are unchanged.
- `SetLanguage` edits only `[ui]`, checks the result, and keeps permissions, symbolic links, line endings and
  indentation. `Parity` accepts reordered arguments (`%[2]d`) and literal percent signs.
- `update.Message` adds the file or version of the error. On Windows the display language is used.
- `README.es.md`.

## 0.1.0

- `update`: signed GitHub releases and replacement of the executable.
- `doctor`: findings report as text or JSON.
- `buildinfo`: version, commit and environment variable prefix.
- `cmd/relsign`: release signing tool.
