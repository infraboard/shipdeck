package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type sigMetrics struct {
	Scheme   string
	Identity string
	Verified bool
}

func parseSignatureJSON(r io.Reader) (sigMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sigMetrics{}, err
	}
	var m struct {
		Scheme   string `json:"scheme"`
		Identity string `json:"identity"`
		Verified *bool  `json:"verified"`
		// alternate keys
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return sigMetrics{}, fmt.Errorf("signature json: %w", err)
	}
	out := sigMetrics{
		Scheme:   strings.TrimSpace(m.Scheme),
		Identity: strings.TrimSpace(m.Identity),
	}
	if m.Verified != nil {
		out.Verified = *m.Verified
	} else {
		out.Verified = m.OK
	}
	if out.Scheme == "" {
		out.Scheme = "cosign"
	}
	return out, nil
}

func (m sigMetrics) summary() string {
	v := "unverified"
	if m.Verified {
		v = "verified"
	}
	id := m.Identity
	if id == "" {
		id = "-"
	}
	return fmt.Sprintf("%s %s identity=%s", m.Scheme, v, id)
}

func (m sigMetrics) extra() map[string]any {
	return map[string]any{
		"scheme":   m.Scheme,
		"identity": m.Identity,
		"verified": m.Verified,
	}
}
