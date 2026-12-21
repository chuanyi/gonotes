// Command verify-update checks MyGo v0.11.1's signature over the archive digest.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: verify-update archive publicKey signature")
	}
	key, err := base64.StdEncoding.DecodeString(os.Args[2])
	if err != nil || len(key) != ed25519.PublicKeySize {
		log.Fatal("invalid update public key")
	}
	signature, err := base64.StdEncoding.DecodeString(os.Args[3])
	if err != nil {
		log.Fatal("invalid signature encoding")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		log.Fatal(err)
	}
	if !ed25519.Verify(key, h.Sum(nil), signature) {
		log.Fatal("signature verification failed")
	}
}
