package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestInstallScriptVerifiesSignature runs the real install.sh against a local "release", with a
// stand-in curl, signed by the real signing script using a throwaway key.
func TestInstallScriptVerifiesSignature(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		t.Skip("needs a POSIX shell")
	}
	hasSSH := exec.Command("ssh-keygen", "-Y", "verify").Run() != nil && commandExists("ssh-keygen")
	hasOpenSSL := false
	for _, bin := range []string{"openssl", "/opt/homebrew/opt/openssl@3/bin/openssl", "/usr/local/opt/openssl@3/bin/openssl"} {
		out, _ := exec.Command(bin, "pkeyutl", "-help").CombinedOutput()
		hasOpenSSL = hasOpenSSL || bytes.Contains(out, []byte("-rawin"))
	}

	root := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(nil)
	script, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	pinned := regexp.MustCompile(`(?m)^RELEASE_PUBLIC_KEY="[0-9a-f]{64}"$`)
	if !pinned.Match(script) {
		t.Fatal("install.sh does not pin a release key")
	}
	script = pinned.ReplaceAll(script, []byte(fmt.Sprintf("RELEASE_PUBLIC_KEY=%q", hex.EncodeToString(pub))))
	write(t, filepath.Join(root, "install.sh"), script, 0o755)

	archive := fmt.Sprintf("slack-rex_v9.9.9_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	release := func(name, content string) string {
		dir := filepath.Join(root, name)
		_ = os.MkdirAll(dir, 0o755)
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		_ = tw.WriteHeader(&tar.Header{Name: "slack-rex", Mode: 0o755, Size: int64(len(content))})
		_, _ = tw.Write([]byte(content))
		_ = tw.Close()
		_ = gz.Close()
		write(t, filepath.Join(dir, archive), buf.Bytes(), 0o644)
		write(t, filepath.Join(dir, "checksums.txt"), []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(buf.Bytes()), archive)), 0o644)
		return dir
	}

	good := release("good", "genuine")
	signer := filepath.Join(root, "signer")
	if out, err := exec.Command("go", "build", "-o", signer, "../../scripts/sign-release.go").CombinedOutput(); err != nil {
		t.Fatalf("build signer: %v\n%s", err, out)
	}
	for mode, ext := range map[string]string{"sign": ".sig", "sign-ssh": ".sshsig"} {
		cmd := exec.Command(signer, mode, filepath.Join(good, "checksums.txt"), filepath.Join(good, "checksums.txt"+ext))
		cmd.Env = append(os.Environ(), "RELEASE_SIGNING_KEY="+hex.EncodeToString(priv.Seed()))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", mode, err, out)
		}
	}
	// An attacker who can replace release files can make the checksum match, but not the signature.
	evil := release("evil", "tampered")

	bin := filepath.Join(root, "bin")
	_ = os.MkdirAll(bin, 0o755)
	write(t, filepath.Join(bin, "curl"), []byte("#!/bin/sh\nexec cp \"$FAKE_RELEASE/${2##*/}\" \"$4\"\n"), 0o755)

	for _, tt := range []struct {
		name, dir, sig, skip string
		need, ok             bool
	}{
		{"ssh signature", good, ".sshsig", "", hasSSH, true},
		{"openssl signature", good, ".sig", "", hasOpenSSL, true},
		{"tampered, ssh signature", evil, ".sshsig", "", hasSSH, false},
		{"tampered, openssl signature", evil, ".sig", "", hasOpenSSL, false},
		{"signature removed", evil, "", "", true, false},
		{"unsigned, explicitly allowed", good, "", "1", true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.need {
				t.Skip("no tool here can check this signature format")
			}
			serve := t.TempDir()
			for _, f := range []string{archive, "checksums.txt"} {
				copyFile(t, filepath.Join(tt.dir, f), filepath.Join(serve, f))
			}
			if tt.sig != "" {
				copyFile(t, filepath.Join(good, "checksums.txt"+tt.sig), filepath.Join(serve, "checksums.txt"+tt.sig))
			}
			dest := t.TempDir()
			cmd := exec.Command("sh", filepath.Join(root, "install.sh"))
			cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "FAKE_RELEASE="+serve,
				"SLACK_REX_VERSION=v9.9.9", "INSTALL_DIR="+dest, "SLACK_REX_SKIP_SIGNATURE="+tt.skip)
			out, err := cmd.CombinedOutput()
			got, _ := os.ReadFile(filepath.Join(dest, "slack-rex"))
			if tt.ok && (err != nil || string(got) != "genuine") {
				t.Fatalf("install failed: %v\n%s", err, out)
			}
			if !tt.ok && (err == nil || got != nil || !strings.Contains(string(out), "signature")) {
				t.Fatalf("installed an unverified release: %v\n%s", err, out)
			}
		})
	}
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func write(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	write(t, to, data, 0o644)
}
