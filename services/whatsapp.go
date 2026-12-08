package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WhatsApp providers. "log" records the message without calling anyone, which
// is what local development and tests use.
const (
	WAProviderLog    = "log"
	WAProviderFonnte = "fonnte"
	WAProviderWablas = "wablas"
	WAProviderCloud  = "cloud"
)

// WAOptions configures the outbound WhatsApp client.
type WAOptions struct {
	Provider string
	Token    string
	Endpoint string
	PhoneID  string
	Sender   string
	Timeout  time.Duration
}

// WhatsApp sends short text messages over a provider gateway.
type WhatsApp struct {
	opts   WAOptions
	client *http.Client
}

// NewWhatsApp builds a client. Unknown providers fall back to logging so a
// missing environment never breaks a request that only meant to notify.
func NewWhatsApp(opts WAOptions) *WhatsApp {
	opts.Provider = strings.ToLower(strings.TrimSpace(opts.Provider))
	if opts.Provider == "" {
		opts.Provider = WAProviderLog
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}

	return &WhatsApp{opts: opts, client: &http.Client{Timeout: opts.Timeout}}
}

// Provider reports which gateway is configured.
func (w *WhatsApp) Provider() string {
	if w == nil {
		return WAProviderLog
	}
	return w.opts.Provider
}

// Enabled reports whether a real gateway is configured. Log mode is not.
func (w *WhatsApp) Enabled() bool {
	if w == nil || w.opts.Provider == WAProviderLog {
		return false
	}
	if w.opts.Provider == WAProviderCloud {
		return w.opts.Token != "" && w.opts.PhoneID != ""
	}
	return w.opts.Token != ""
}

// ErrWADisabled is returned when Send is called without a usable gateway.
var ErrWADisabled = errors.New("services: whatsapp is not configured")

// Send delivers text to a phone number. National numbers such as 0878... are
// rewritten to the 62 form every gateway expects.
func (w *WhatsApp) Send(ctx context.Context, to, text string) error {
	number, err := NormalizePhone(to)
	if err != nil {
		return err
	}

	switch w.Provider() {
	case WAProviderFonnte:
		return w.postForm(ctx, w.endpoint("https://api.fonnte.com/send"), url.Values{
			"target":  {number},
			"message": {text},
		})
	case WAProviderWablas:
		return w.postForm(ctx, w.endpoint("https://pati.wablas.com/api/send-message"), url.Values{
			"phone":   {number},
			"message": {text},
		})
	case WAProviderCloud:
		return w.postCloud(ctx, number, text)
	default:
		return ErrWADisabled
	}
}

func (w *WhatsApp) endpoint(fallback string) string {
	if w.opts.Endpoint != "" {
		return w.opts.Endpoint
	}
	return fallback
}

func (w *WhatsApp) postForm(ctx context.Context, endpoint string, form url.Values) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", w.opts.Token)

	return w.do(req)
}

func (w *WhatsApp) postCloud(ctx context.Context, to, text string) error {
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                to,
		"type":              "text",
		"text":              map[string]any{"preview_url": false, "body": text},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("https://graph.facebook.com/v21.0/%s/messages", w.opts.PhoneID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.endpoint(endpoint), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.opts.Token)

	return w.do(req)
}

func (w *WhatsApp) do(req *http.Request) error {
	res, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	snippet, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}

	return fmt.Errorf("whatsapp: %s returned %d: %s", w.opts.Provider, res.StatusCode, strings.TrimSpace(string(snippet)))
}

// NormalizePhone rewrites a local or international number into digits with a
// 62 country code, which is the form the gateways accept.
func NormalizePhone(raw string) (string, error) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}

	digits := b.String()
	switch {
	case digits == "":
		return "", errors.New("whatsapp: empty phone number")
	case strings.HasPrefix(digits, "62"):
	case strings.HasPrefix(digits, "0"):
		digits = "62" + strings.TrimLeft(digits, "0")
	case strings.HasPrefix(digits, "8"):
		digits = "62" + digits
	default:
		return "", fmt.Errorf("whatsapp: %q is not an Indonesian number", raw)
	}

	if len(digits) < 10 || len(digits) > 15 {
		return "", fmt.Errorf("whatsapp: %q has an implausible length", raw)
	}

	return digits, nil
}
