package identity_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"nepali-panchanga-be/internal/modules/identity"
)

func TestSignedBytesAreUnambiguous(t *testing.T) {
	first := identity.SignedBytes("x", []byte("ab"), []byte("c"))
	second := identity.SignedBytes("x", []byte("a"), []byte("bc"))
	if bytes.Equal(first, second) {
		t.Fatal("different fields encode alike")
	}
}

func TestVerify(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(rand.Reader)
	message := identity.SignedBytes("login", []byte("device"), []byte("nonce"))
	signature := ed25519.Sign(private, message)
	if !identity.Verify(public, message, signature) {
		t.Fatal("valid signature refused")
	}
	if identity.Verify(public, identity.SignedBytes("device", []byte("device"), []byte("nonce")), signature) {
		t.Fatal("signature accepted under another label")
	}
	if identity.Verify(public[:5], message, signature) {
		t.Fatal("short key accepted")
	}
}

func TestValidX25519(t *testing.T) {
	key, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if !identity.ValidX25519(key.PublicKey().Bytes()) {
		t.Fatal("valid key refused")
	}
	if identity.ValidX25519(make([]byte, 32)) || identity.ValidX25519([]byte("short")) {
		t.Fatal("bad key accepted")
	}
}
