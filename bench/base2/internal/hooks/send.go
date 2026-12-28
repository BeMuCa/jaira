package hooks

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"time"
)

// The headers of a delivery.
const (
	HeaderEvent     = "X-Toolshed-Event"
	HeaderDelivery  = "X-Toolshed-Delivery"
	HeaderSignature = "X-Toolshed-Signature"
)

// Sign returns the signature of a body: "sha256=" and the HMAC-SHA256 with the
// secret of the hook as lower case hex.
func Sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// newClient returns a client that does not follow redirects: the event would
// arrive at the new address without its body.
func newClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// send makes one attempt. Every answer other than 2xx is a failure.
func (d *Dispatcher) send(p *delivery) error {
	h := d.hooks[p.Hook]
	req, err := http.NewRequest(http.MethodPost, h.URL, bytes.NewReader(p.Body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "toolshed")
	req.Header.Set(HeaderEvent, p.Event)
	req.Header.Set(HeaderDelivery, p.ID)
	req.Header.Set(HeaderSignature, Sign(h.Secret, p.Body))
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// Reading the answer lets the connection be used again.
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("receiver answered %s", resp.Status)
	}
	return nil
}
