package atproto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"time"
)

// dpopKey is the P-256 key that signs DPoP proofs. A session is bound to it.
type dpopKey struct {
	privateKey *ecdsa.PrivateKey
}

type ecJWK struct {
	KTY string `json:"kty"`
	CRV string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func newDPoPKey() (*dpopKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate DPoP key: %w", err)
	}
	return &dpopKey{privateKey: key}, nil
}

// publicJWK is the public half of the key, as a JWK.
func (k *dpopKey) publicJWK() ecJWK {
	return ecJWK{
		KTY: "EC", CRV: "P-256",
		X: base64.RawURLEncoding.EncodeToString(padTo32(k.privateKey.X)),
		Y: base64.RawURLEncoding.EncodeToString(padTo32(k.privateKey.Y)),
	}
}

func padTo32(n *big.Int) []byte {
	b := make([]byte, 32)
	n.FillBytes(b)
	return b
}

type dpopHeader struct {
	Typ string `json:"typ"`
	Alg string `json:"alg"`
	JWK ecJWK  `json:"jwk"`
}

type dpopClaims struct {
	JTI   string `json:"jti"`
	HTM   string `json:"htm"`
	HTU   string `json:"htu"`
	IAT   int64  `json:"iat"`
	Nonce string `json:"nonce,omitempty"`
	Ath   string `json:"ath,omitempty"`
}

// proof makes a DPoP proof for a request to the authorization server (no access token yet).
func (k *dpopKey) proof(method, target, nonce string) (string, error) {
	return k.sign(method, target, nonce, "")
}

// resourceProof makes a DPoP proof for a request to a resource server, bound to the access token.
func (k *dpopKey) resourceProof(method, target, nonce, accessToken string) (string, error) {
	digest := sha256.Sum256([]byte(accessToken))
	return k.sign(method, target, nonce, base64.RawURLEncoding.EncodeToString(digest[:]))
}

func (k *dpopKey) sign(method, target, nonce, ath string) (string, error) {
	jti, err := randomBase64URL(32)
	if err != nil {
		return "", err
	}
	header, err := json.Marshal(dpopHeader{Typ: "dpop+jwt", Alg: "ES256", JWK: k.publicJWK()})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(dpopClaims{
		JTI: jti, HTM: method, HTU: target, IAT: time.Now().Unix(), Nonce: nonce, Ath: ath,
	})
	if err != nil {
		return "", err
	}
	input := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(input))
	r, s, err := ecdsa.Sign(rand.Reader, k.privateKey, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign DPoP proof: %w", err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return input + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// marshalPrivateKey is the key as PKCS#8 DER, for the shell's Secrets store.
func (k *dpopKey) marshalPrivateKey() ([]byte, error) {
	if k == nil || k.privateKey == nil {
		return nil, fmt.Errorf("the DPoP key is missing")
	}
	return x509.MarshalPKCS8PrivateKey(k.privateKey)
}

// parseDPoPPrivateKey reads a PKCS#8 P-256 key.
func parseDPoPPrivateKey(data []byte) (*dpopKey, error) {
	key, err := x509.ParsePKCS8PrivateKey(data)
	if err != nil {
		return nil, err
	}
	ec, ok := key.(*ecdsa.PrivateKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, fmt.Errorf("the DPoP key is not a P-256 ECDSA key")
	}
	return &dpopKey{privateKey: ec}, nil
}

func randomBase64URL(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func sha256Base64URL(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
