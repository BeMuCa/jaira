package phone_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
)

func rsaKey(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func ecKey(t *testing.T, c elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(c, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// signsAs is an authenticator that shows one key and signs in another way.
type signsAs struct {
	crypto.Signer
	sign func(sum []byte) ([]byte, error)
}

func (s signsAs) Sign(_ io.Reader, sum []byte, _ crypto.SignerOpts) ([]byte, error) {
	return s.sign(sum)
}

// The kinds of passkey there are: ES256 (Face ID, Touch ID, Android, a security
// key, most Windows Hello) and RS256 (Windows Hello on some TPMs). Each beside
// the others, and each only with the person checked.
func TestDevicesOfEveryKindRegisterAndDecide(t *testing.T) {
	c := &clock{at: time.Date(2026, 12, 24, 1, 0, 0, 0, time.UTC)}
	s := newStore(t, c)
	kinds := []struct {
		name string
		key  crypto.Signer
	}{{"ES256", ecKey(t, elliptic.P256())}, {"RS256 of 2048", rsaKey(t, 2048)}, {"RS256 of 3072", rsaKey(t, 3072)}}
	devices := make([]*phonetest.Device, len(kinds))
	for i, k := range kinds {
		d := phonetest.NewWith(t, host, k.key)
		d.Project = s.Project
		devices[i] = d
		code, err := s.NewCode(k.name)
		if err != nil {
			t.Fatal(err)
		}
		d.Flags = phonetest.Present
		_, err = s.Register(d.Registration(code), host)
		refusedWith(t, err, "a security key needs a PIN")
		if kind := phone.KindOf(err); kind != "notVerified" {
			t.Fatalf("%s: kind %q", k.name, kind)
		}
		d.Flags |= phonetest.Verified
		if _, err := s.Register(d.Registration(code), host); err != nil {
			t.Fatalf("%s: %v", k.name, err)
		}
	}
	for i, d := range devices {
		v := c.decision(string(rune('a' + i)))
		v.Ticket = kinds[i].name
		d.Flags = phonetest.Present
		refusedWith(t, s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), v), holds), "a security key needs a PIN")
		d.Flags |= phonetest.Verified
		if err := s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), v), holds); err != nil {
			t.Errorf("%s: %v", kinds[i].name, err)
		}
	}
}

func TestAnyOtherKeyIsNotRegistered(t *testing.T) {
	c := &clock{at: time.Unix(1_800_000_000, 0)}
	s := newStore(t, c)
	code, err := s.NewCode("odd")
	if err != nil {
		t.Fatal(err)
	}
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]crypto.Signer{"ES384": ecKey(t, elliptic.P384()), "EdDSA": ed, "RSA of 1024": rsaKey(t, 1024), "RSA of 2040": rsaKey(t, 2040)} {
		_, err := s.Register(phonetest.NewWith(t, host, key).Registration(code), host)
		if err == nil {
			t.Fatalf("%s is registered", name)
		}
		refusedWith(t, err, "neither an ES256 one nor an RS256 one")
	}
	in := phonetest.New(t, host).Registration(code)
	in.Key = []byte("no key")
	_, err = s.Register(in, host)
	refusedWith(t, err, "cannot be read")
}

// The registered key alone says how a signature is checked.
func TestASignatureThatDoesNotFitTheKeyIsRefused(t *testing.T) {
	rs, es := rsaKey(t, 2048), ecKey(t, elliptic.P256())
	byRSA := func(k *rsa.PrivateKey) func([]byte) ([]byte, error) {
		return func(sum []byte) ([]byte, error) { return rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, sum) }
	}
	byEC := func(sum []byte) ([]byte, error) { return ecdsa.SignASN1(rand.Reader, es, sum) }
	for name, key := range map[string]crypto.Signer{
		"ES256 under an RSA key":   signsAs{rs, byEC},
		"RS256 under an EC key":    signsAs{es, byRSA(rs)},
		"another RSA key":          signsAs{rs, byRSA(rsaKey(t, 2048))},
		"PS256 under an RSA key":   signsAs{rs, func(sum []byte) ([]byte, error) { return rsa.SignPSS(rand.Reader, rs, crypto.SHA256, sum, nil) }},
		"nothing under an RSA key": signsAs{rs, func([]byte) ([]byte, error) { return nil, nil }},
		"nothing under an EC key":  signsAs{es, func([]byte) ([]byte, error) { return nil, nil }},
	} {
		t.Run(name, func(t *testing.T) {
			c := &clock{at: time.Unix(1_800_000_000, 0)}
			s := newStore(t, c)
			d := phonetest.NewWith(t, host, key)
			d.Project = s.Project
			code, err := s.NewCode("x")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Register(d.Registration(code), host); err != nil {
				t.Fatal(err)
			}
			refusedWith(t, s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a")), holds), "not signed by the device")
		})
	}
}

// phones.json as jaira 0.7.0 to 0.8.0 wrote it, letter for letter: whoever
// registered then goes on without a new code.
func TestARegistrationOfAnOlderJairaStaysValid(t *testing.T) {
	c := &clock{at: time.Date(2026, 12, 27, 1, 0, 0, 0, time.UTC)}
	s := newStore(t, c)
	d := phonetest.New(t, host)
	d.Project = s.Project
	b64 := base64.StdEncoding.EncodeToString
	file := fmt.Sprintf(`[
  {
    "name": "iPhone",
    "host": %q,
    "id": %q,
    "key": %q,
    "added": "2026-12-24T01:00:00Z"
  }
]
`, host, b64(d.ID), b64(d.Registration("").Key))
	dir := filepath.Join(s.Home, "phone")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "phones.json"), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a")), holds); err != nil {
		t.Fatal(err)
	}
}
