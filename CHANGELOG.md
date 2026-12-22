# Changelog

## 0.2.0

- `i18n`: language selection (environment variable, saved preference, system language, English) and translation
  tables with a parity check.
- `userconfig`: path and reading of the personal `config.toml`, and saving `[ui] language`.
- `doctor.LabelsFor` and `update.Message`: the module's own texts in English and Spanish.
- `update`: new `ErrSignatureMismatch`, `ErrChecksumMismatch` and `ErrNoAsset`; error texts are unchanged.
- `README.es.md`.

## 0.1.0

- `update`: signed GitHub releases and replacement of the executable.
- `doctor`: findings report as text or JSON.
- `buildinfo`: version, commit and environment variable prefix.
- `cmd/relsign`: release signing tool.
