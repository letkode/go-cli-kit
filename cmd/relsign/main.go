// Command relsign signs releases.
//
//	relsign genkey -pub PATH                    writes the public key to PATH and
//	                                            prints the private one, to pipe into a secret
//	relsign sign -pub PATH VERSION IN OUT       signs the checksums file IN
//
// The private key is read from RELEASE_SIGNING_KEY.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/letkode/go-cli-kit/update"
)

const keyVar = "RELEASE_SIGNING_KEY"

func main() {
	info, err := os.Stdout.Stat()
	terminal := err == nil && info.Mode()&os.ModeCharDevice != 0
	if err := run(os.Args[1:], os.Stdout, terminal, os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "relsign:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, terminal bool, getenv func(string) string) error {
	switch {
	case len(args) == 3 && args[0] == "genkey" && args[1] == "-pub":
		return genkey(args[2], stdout, terminal)
	case len(args) == 6 && args[0] == "sign" && args[1] == "-pub":
		return sign(args[2], args[3], args[4], args[5], getenv) //nolint:gosec // len(args) == 6
	}
	return errors.New("use: relsign genkey -pub PATH | relsign sign -pub PATH VERSION IN OUT")
}

func genkey(pubFile string, stdout io.Writer, terminal bool) error {
	if data, err := os.ReadFile(pubFile); err == nil && strings.TrimSpace(string(data)) != "" { //nolint:gosec // the path given
		return fmt.Errorf("%s already holds a key; empty it first to replace it", pubFile)
	}
	if terminal {
		return errors.New("pipe the output into the secret store, so the private key is never shown")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(pubFile, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil { //nolint:gosec // a public key
		return err
	}
	if _, err := fmt.Fprint(stdout, base64.StdEncoding.EncodeToString(priv.Seed())); err != nil {
		return errors.Join(err, os.Remove(pubFile)) //nolint:gosec // the path given; no private key, no public key
	}
	fmt.Fprintln(os.Stderr, "public key written to", pubFile)
	return nil
}

func sign(pubFile, version, in, out string, getenv func(string) string) error {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(getenv(keyVar)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return fmt.Errorf("%s is missing or invalid", keyVar)
	}
	key := ed25519.NewKeyFromSeed(seed)
	// A release signed with another key than the built-in one would be
	// rejected by every installed program.
	text, err := os.ReadFile(pubFile) //nolint:gosec // the path given
	if err != nil {
		return err
	}
	pub, err := update.ParsePublicKey(string(text))
	if err != nil {
		return err
	}
	if !pub.Equal(key.Public()) {
		return fmt.Errorf("%s does not match %s", keyVar, pubFile)
	}
	data, err := os.ReadFile(in) //nolint:gosec // the checksums of the release
	if err != nil {
		return err
	}
	return os.WriteFile(out, update.Sign(version, data, key), 0o644) //nolint:gosec // a signature
}
