//go:build ignore

// sign-release.go generates Ed25519 release signing keys and signs checksums.txt
// for slack-rex GitHub Releases with zero external dependencies.
//
// Usage:
//
//	go run scripts/sign-release.go keygen
//	RELEASE_SIGNING_KEY=<hex-or-base64-seed> go run scripts/sign-release.go sign dist/checksums.txt dist/checksums.txt.sig
//	RELEASE_SIGNING_KEY=<hex-or-base64-seed> go run scripts/sign-release.go sign-ssh dist/checksums.txt dist/checksums.txt.sshsig
//
// "sign" writes the raw signature slack-rex update checks. "sign-ssh" writes the same key's
// signature in OpenSSH format, which install.sh can check with a stock macOS ssh-keygen.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: sign-release.go <keygen | sign <in> <out> | sign-ssh <in> <out>>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "keygen":
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("RELEASE_SIGNING_KEY (GitHub Secret, keep private):\n%s\n\n", hex.EncodeToString(priv.Seed()))
		fmt.Printf("RELEASE_PUBLIC_KEY (GitHub Repo Variable / ldflags):\n%s\n", hex.EncodeToString(pub))
	case "sign", "sign-ssh":
		if len(os.Args) != 4 {
			fmt.Fprintln(os.Stderr, "usage: sign-release.go sign|sign-ssh <input-file> <sig-output-file>")
			os.Exit(2)
		}
		keyStr := strings.TrimSpace(os.Getenv("RELEASE_SIGNING_KEY"))
		if keyStr == "" {
			fatal(fmt.Errorf("RELEASE_SIGNING_KEY is empty"))
		}
		priv, err := parsePrivateKey(keyStr)
		if err != nil {
			fatal(err)
		}
		data, err := os.ReadFile(os.Args[2])
		if err != nil {
			fatal(err)
		}
		out := []byte(hex.EncodeToString(ed25519.Sign(priv, data)) + "\n")
		if os.Args[1] == "sign-ssh" {
			out = sshSignature(priv, data)
		}
		if err := os.WriteFile(os.Args[3], out, 0o644); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		os.Exit(2)
	}
}

// sshNamespace must match SIGNER in install.sh.
const sshNamespace = "slack-rex-release"

// sshSignature implements the armored SSHSIG format (OpenSSH PROTOCOL.sshsig), as produced by
// `ssh-keygen -Y sign`.
func sshSignature(priv ed25519.PrivateKey, data []byte) []byte {
	field := func(parts ...[]byte) []byte {
		var b []byte
		for _, p := range parts {
			b = binary.BigEndian.AppendUint32(b, uint32(len(p)))
			b = append(b, p...)
		}
		return b
	}
	const magic, keyType, hashAlg = "SSHSIG", "ssh-ed25519", "sha512"
	digest := sha512.Sum512(data)
	signed := append([]byte(magic), field([]byte(sshNamespace), nil, []byte(hashAlg), digest[:])...)

	blob := binary.BigEndian.AppendUint32([]byte(magic), 1)
	blob = append(blob, field(
		field([]byte(keyType), priv.Public().(ed25519.PublicKey)),
		[]byte(sshNamespace), nil, []byte(hashAlg),
		field([]byte(keyType), ed25519.Sign(priv, signed)),
	)...)

	enc := base64.StdEncoding.EncodeToString(blob)
	var out strings.Builder
	out.WriteString("-----BEGIN SSH SIGNATURE-----\n")
	for len(enc) > 70 {
		out.WriteString(enc[:70] + "\n")
		enc = enc[70:]
	}
	out.WriteString(enc + "\n-----END SSH SIGNATURE-----\n")
	return []byte(out.String())
}

func parsePrivateKey(s string) (ed25519.PrivateKey, error) {
	decode := func(raw []byte) (ed25519.PrivateKey, bool) {
		switch len(raw) {
		case ed25519.SeedSize:
			return ed25519.NewKeyFromSeed(raw), true
		case ed25519.PrivateKeySize:
			return ed25519.PrivateKey(raw), true
		default:
			return nil, false
		}
	}
	if b, err := hex.DecodeString(s); err == nil {
		if k, ok := decode(b); ok {
			return k, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		if k, ok := decode(b); ok {
			return k, nil
		}
	}
	return nil, fmt.Errorf("invalid Ed25519 private key/seed (expected 32-byte seed or 64-byte key in hex/base64)")
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "sign-release: %v\n", err)
	os.Exit(1)
}
