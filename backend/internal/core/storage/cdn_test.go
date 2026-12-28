package storage

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
)

func encodeKey(t *testing.T, key *rsa.PrivateKey, pkcs8 bool) string {
	t.Helper()
	block := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}
	if pkcs8 {
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		block = &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	}
	return base64.StdEncoding.EncodeToString(pem.EncodeToMemory(block))
}

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestCDNFromEnv(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := cdnFromEnv(env(nil)); c != nil || err != nil {
		t.Fatalf("sem variáveis: %v %v", c, err)
	}
	partial := map[string]string{"CDN_URL": "https://cdn.example.com"}
	if _, err := cdnFromEnv(env(partial)); err == nil {
		t.Fatal("configuração parcial deveria falhar")
	}
	for _, pkcs8 := range []bool{false, true} {
		full := map[string]string{"CDN_URL": "https://cdn.example.com/", "CDN_KEY_ID": "K1", "CDN_PRIVATE_KEY": encodeKey(t, key, pkcs8)}
		c, err := cdnFromEnv(env(full))
		if err != nil {
			t.Fatalf("pkcs8=%v: %v", pkcs8, err)
		}
		link, err := c.sign("a", time.Minute)
		if err != nil || !strings.HasPrefix(link, "https://cdn.example.com/a?") {
			t.Fatalf("pkcs8=%v: %q %v", pkcs8, link, err)
		}
	}
}

func TestCDNSign(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	c := &cdn{base: "https://cdn.example.com", keyID: "K1", key: key}
	link, err := c.sign("versions/a/My App.exe", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	resource, query, _ := strings.Cut(link, "?")
	if resource != "https://cdn.example.com/versions/a/My%20App.exe" {
		t.Fatalf("resource = %s", resource)
	}
	params, err := url.ParseQuery(query)
	if err != nil || params.Get("Key-Pair-Id") != "K1" {
		t.Fatalf("params = %v %v", params, err)
	}
	policy := fmt.Sprintf(`{"Statement":[{"Resource":"%s","Condition":{"DateLessThan":{"AWS:EpochTime":%s}}}]}`, resource, params.Get("Expires"))
	signature, err := base64.StdEncoding.DecodeString(strings.NewReplacer("-", "+", "_", "=", "~", "/").Replace(params.Get("Signature")))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha1.Sum([]byte(policy))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA1, digest[:], signature); err != nil {
		t.Fatalf("assinatura inválida: %v", err)
	}
}
