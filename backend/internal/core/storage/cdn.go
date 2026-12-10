package storage

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type cdn struct {
	base  string
	keyID string
	key   *rsa.PrivateKey
}

var errCDNConfig = errors.New("defina CDN_URL, CDN_KEY_ID e CDN_PRIVATE_KEY (PEM em base64) juntos, ou nenhum deles")

func cdnFromEnv(getenv func(string) string) (*cdn, error) {
	base, keyID, encoded := getenv("CDN_URL"), getenv("CDN_KEY_ID"), getenv("CDN_PRIVATE_KEY")
	if base == "" && keyID == "" && encoded == "" {
		return nil, nil
	}
	link, err := url.Parse(base)
	if err != nil || link.Scheme != "https" || link.Host == "" || keyID == "" || encoded == "" {
		return nil, errCDNConfig
	}
	key, err := parseRSAKey(encoded)
	if err != nil {
		return nil, errors.New("CDN_PRIVATE_KEY: " + err.Error())
	}
	return &cdn{base: strings.TrimSuffix(base, "/"), keyID: keyID, key: key}, nil
}

func parseRSAKey(encoded string) (*rsa.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, errors.New("base64 inválido")
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("PEM inválido")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("chave privada inválida")
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("a chave precisa ser RSA")
	}
	return key, nil
}

func (c *cdn) sign(key string, ttl time.Duration) (string, error) {
	resource, err := url.JoinPath(c.base, key)
	if err != nil {
		return "", err
	}
	expires := time.Now().Add(ttl).Unix()
	policy := fmt.Sprintf(`{"Statement":[{"Resource":"%s","Condition":{"DateLessThan":{"AWS:EpochTime":%d}}}]}`, resource, expires)
	digest := sha1.Sum([]byte(policy))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.key, crypto.SHA1, digest[:])
	if err != nil {
		return "", err
	}
	params := url.Values{}
	params.Set("Expires", strconv.FormatInt(expires, 10))
	params.Set("Signature", cloudfrontBase64(signature))
	params.Set("Key-Pair-Id", c.keyID)
	return resource + "?" + params.Encode(), nil
}

func cloudfrontBase64(data []byte) string {
	return strings.NewReplacer("+", "-", "=", "_", "/", "~").Replace(base64.StdEncoding.EncodeToString(data))
}
