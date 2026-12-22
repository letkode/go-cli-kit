package update

import (
	"errors"

	"github.com/letkode/go-cli-kit/i18n"
)

var tables = i18n.Tables{
	i18n.En: {
		"unsigned":           "the release is not signed",
		"no_public_key":      "this build has no release signing key",
		"signature_mismatch": "the signature of the release does not match",
		"checksum_mismatch":  "the downloaded file does not match its checksum",
		"no_asset":           "the release does not have the file needed",
	},
	i18n.Es: {
		"unsigned":           "la versión publicada no está firmada",
		"no_public_key":      "este programa no trae la clave para verificar versiones",
		"signature_mismatch": "la firma de la versión no coincide",
		"checksum_mismatch":  "el archivo descargado no coincide con su checksum",
		"no_asset":           "la versión no tiene el archivo necesario",
	},
}

var catalog = i18n.New(tables)

// Message is the text of an error of this package in a language, followed by the file or version it is about
// when there is one. An error it does not know is returned as is.
func Message(err error, lang i18n.Lang) string {
	if err == nil {
		return ""
	}
	detail := ""
	var ke *kindError
	if errors.As(err, &ke) && ke.detail != "" {
		detail = ": " + ke.detail
	}
	t := catalog.For(lang)
	for _, k := range []struct {
		err error
		key string
	}{
		{ErrUnsigned, "unsigned"},
		{ErrNoPublicKey, "no_public_key"},
		{ErrSignatureMismatch, "signature_mismatch"},
		{ErrChecksumMismatch, "checksum_mismatch"},
		{ErrNoAsset, "no_asset"},
	} {
		if errors.Is(err, k.err) {
			return t.T(k.key) + detail
		}
	}
	return err.Error()
}

// kindError keeps the detailed text of an error and still answers errors.Is for its kind.
type kindError struct {
	kind   error
	msg    string
	detail string // the file or version the error is about
}

func (e *kindError) Error() string { return e.msg }
func (e *kindError) Unwrap() error { return e.kind }
