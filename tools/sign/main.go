// Command sign makes and uses the release signing keys for self-updates.
//
//	go run ./tools/sign keygen KEYFILE         create an Ed25519 key (mode 600) and print its public key
//	go run ./tools/sign pub KEYFILE            print the Ed25519 public key
//	go run ./tools/sign keygen-mldsa KEYFILE   create an ML-DSA-65 key (mode 600) and print its public key
//	go run ./tools/sign pub-mldsa KEYFILE      print the ML-DSA-65 public key
//	go run ./tools/sign sign KEYFILE FILE [MLDSAKEYFILE]
//	    write FILE.sig (base64 Ed25519) and, with MLDSAKEYFILE, FILE.mldsa.sig (base64 ML-DSA-65)
//
// The private keys never go in the repository. Keep a backup: without them,
// existing installs can't verify new releases.
package main

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/nerveband/townsquare/internal/update"
)

func main() {
	if len(os.Args) < 3 {
		fail("usage: sign keygen|pub|keygen-mldsa|pub-mldsa KEYFILE | sign KEYFILE FILE [MLDSAKEYFILE]")
	}
	switch os.Args[1] {
	case "keygen":
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		check(err)
		create(os.Args[2], priv.Seed())
		fmt.Println(pub(load(os.Args[2])))
	case "pub":
		fmt.Println(pub(load(os.Args[2])))
	case "keygen-mldsa":
		priv, err := mldsa.GenerateKey(mldsa.MLDSA65())
		check(err)
		create(os.Args[2], priv.Bytes())
		fmt.Println(pubMLDSA(loadMLDSA(os.Args[2])))
	case "pub-mldsa":
		fmt.Println(pubMLDSA(loadMLDSA(os.Args[2])))
	case "sign":
		if len(os.Args) < 4 {
			fail("usage: sign sign KEYFILE FILE [MLDSAKEYFILE]")
		}
		body, err := os.ReadFile(os.Args[3])
		check(err)
		sig := ed25519.Sign(load(os.Args[2]), body)
		check(os.WriteFile(os.Args[3]+".sig", []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644))
		if len(os.Args) > 4 {
			sig, err := loadMLDSA(os.Args[4]).Sign(rand.Reader, body, &mldsa.Options{Context: update.MLDSAContext})
			check(err)
			check(os.WriteFile(os.Args[3]+".mldsa.sig", []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644))
		}
	default:
		fail("unknown command " + os.Args[1])
	}
}

// create writes a new key file (base64 seed, mode 600) and refuses to overwrite one.
func create(path string, seed []byte) {
	if _, err := os.Stat(path); err == nil {
		fail(path + " already exists")
	}
	check(os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(seed)+"\n"), 0o600))
}

func seed(path string, size int) []byte {
	b, err := os.ReadFile(path)
	check(err)
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(s) != size {
		fail(path + " is not a signing key of this kind")
	}
	return s
}

func load(path string) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(seed(path, ed25519.SeedSize))
}

func loadMLDSA(path string) *mldsa.PrivateKey {
	k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed(path, mldsa.PrivateKeySize))
	check(err)
	return k
}

func pub(k ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey))
}

func pubMLDSA(k *mldsa.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
}

func check(err error) {
	if err != nil {
		fail(err.Error())
	}
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "sign:", msg)
	os.Exit(1)
}
