package promapi

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var apisixStatusLine = regexp.MustCompile(`^apisix_http_status\{([^}]*)\}\s+([0-9.eE+-]+)$`)

// APISIXScrapeSnapshot 从 APISIX prometheus 插件导出的 text 解析出的累计计数。
type APISIXScrapeSnapshot struct {
	TotalRequests   float64
	Error4xxTotal   float64
	Error5xxTotal   float64
	RouteTotals     map[string]float64
	RawSeries       int
}

// FetchAPISIXScrape GET metrics 文本并解析 apisix_http_status。
func FetchAPISIXScrape(ctx context.Context, metricsURL string, httpClient *http.Client) (*APISIXScrapeSnapshot, error) {
	metricsURL = strings.TrimSpace(metricsURL)
	if metricsURL == "" {
		return nil, fmt.Errorf("metrics url is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metricsURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("metrics scrape failed: %s", strings.TrimSpace(string(body)))
	}
	return ParseAPISIXScrape(resp.Body)
}

// ParseAPISIXScrape 解析 Prometheus text exposition 中的 apisix_http_status。
func ParseAPISIXScrape(r io.Reader) (*APISIXScrapeSnapshot, error) {
	out := &APISIXScrapeSnapshot{RouteTotals: map[string]float64{}}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := apisixStatusLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out.RawSeries++
		val, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			continue
		}
		labels := parseMetricLabels(m[1])
		code := labels["code"]
		route := labels["route"]
		if route == "" {
			route = "_"
		}
		out.TotalRequests += val
		out.RouteTotals[route] += val
		if strings.HasPrefix(code, "4") {
			out.Error4xxTotal += val
		} else if strings.HasPrefix(code, "5") {
			out.Error5xxTotal += val
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if out.RawSeries == 0 {
		return nil, fmt.Errorf("no apisix_http_status series found")
	}
	return out, nil
}

func parseMetricLabels(raw string) map[string]string {
	out := map[string]string{}
	for _, part := range splitMetricLabels(raw) {
		eq := strings.Index(part, "=")
		if eq <= 0 {
			continue
		}
		key := part[:eq]
		val := strings.Trim(part[eq+1:], `"`)
		out[key] = val
	}
	return out
}

func splitMetricLabels(raw string) []string {
	var parts []string
	var b strings.Builder
	inQuote := false
	for _, ch := range raw {
		switch ch {
		case '"':
			inQuote = !inQuote
			b.WriteRune(ch)
		case ',':
			if inQuote {
				b.WriteRune(ch)
			} else {
				parts = append(parts, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(ch)
		}
	}
	if b.Len() > 0 {
		parts = append(parts, b.String())
	}
	return parts
}
