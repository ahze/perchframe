package birdnet

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

// isBirdNETPiURL reports whether baseURL uses the birdnetpi:// or birdnetpi+https:// scheme.
func isBirdNETPiURL(baseURL string) bool {
	lower := strings.ToLower(strings.TrimSpace(baseURL))
	return strings.HasPrefix(lower, "birdnetpi://") || strings.HasPrefix(lower, "birdnetpi+https://")
}

func birdNETPiHTTPBase(baseURL string) string {
	s := strings.TrimSpace(baseURL)
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "birdnetpi+https://"):
		return strings.TrimRight("https://"+s[len("birdnetpi+https://"):], "/")
	case strings.HasPrefix(lower, "birdnetpi://"):
		return strings.TrimRight("http://"+s[len("birdnetpi://"):], "/")
	default:
		return strings.TrimRight(s, "/")
	}
}

type rawPiDetection struct {
	ID             int64   `json:"id"`
	Date           string  `json:"Date"`
	DateLower      string  `json:"date"`
	Time           string  `json:"Time"`
	TimeLower      string  `json:"time"`
	Timestamp      string  `json:"timestamp"`
	ComName        string  `json:"Com_Name"`
	CommonName     string  `json:"common_name"`
	CommonCamel    string  `json:"commonName"`
	SciName        string  `json:"Sci_Name"`
	ScientificName string  `json:"scientific_name"`
	SciCamel       string  `json:"scientificName"`
	Confidence     float64 `json:"Confidence"`
	ConfLower      float64 `json:"confidence"`
	FileName       string  `json:"File_Name"`
	FileLower      string  `json:"filename"`
}

func (c *Client) fetchBirdNETPiDetections(ctx context.Context, rawBase string, limit int) ([]Detection, error) {
	base := birdNETPiHTTPBase(rawBase)
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	endpoints := []string{
		fmt.Sprintf("%s/api/v1/detections?limit=%d", base, limit),
		fmt.Sprintf("%s/api/detections?limit=%d", base, limit),
		fmt.Sprintf("%s/api/v1/detections/recent?limit=%d", base, limit),
	}

	var lastErr error
	for _, ep := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep, nil)
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if rerr != nil {
			lastErr = rerr
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("birdnet-pi %s returned %d", ep, resp.StatusCode)
			continue
		}

		rows, perr := parsePiDetectionsJSON(body)
		if perr != nil {
			lastErr = perr
			continue
		}
		return rows, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no birdnet-pi endpoint responded")
	}
	return nil, lastErr
}

func parsePiDetectionsJSON(body []byte) ([]Detection, error) {
	var list []rawPiDetection
	if err := json.Unmarshal(body, &list); err != nil {
		var wrap struct {
			Detections []rawPiDetection `json:"detections"`
			Data       []rawPiDetection `json:"data"`
			Results    []rawPiDetection `json:"results"`
		}
		if err2 := json.Unmarshal(body, &wrap); err2 != nil {
			return nil, err
		}
		switch {
		case len(wrap.Detections) > 0:
			list = wrap.Detections
		case len(wrap.Data) > 0:
			list = wrap.Data
		default:
			list = wrap.Results
		}
	}

	out := make([]Detection, 0, len(list))
	for _, r := range list {
		com := firstNonEmpty(r.ComName, r.CommonName, r.CommonCamel)
		if com == "" {
			continue
		}
		sci := firstNonEmpty(r.SciName, r.ScientificName, r.SciCamel)
		dStr := firstNonEmpty(r.Date, r.DateLower)
		tStr := firstNonEmpty(r.Time, r.TimeLower)
		ts := parsePiTimestamp(r.Timestamp, dStr, tStr)
		if dStr == "" {
			dStr = ts.Local().Format("2006-01-02")
		}
		if tStr == "" {
			tStr = ts.Local().Format("15:04:05")
		}
		confF := r.Confidence
		if confF <= 0 {
			confF = r.ConfLower
		}
		conf := int(math.Round(confF))
		if confF > 0 && confF <= 1.0 {
			conf = int(math.Round(confF * 100))
		}
		if conf <= 0 {
			conf = 80
		}
		id := r.ID
		if id == 0 {
			h := fnv.New64a()
			_, _ = h.Write([]byte(com + "|" + dStr + "|" + tStr))
			id = int64(h.Sum64() & 0x7fffffff)
		}
		out = append(out, Detection{
			ID:             id,
			Date:           dStr,
			Time:           tStr,
			Timestamp:      ts.UTC().Format(time.RFC3339),
			CommonName:     com,
			ScientificName: sci,
			Confidence:     conf,
			Source:         "BirdNET-Pi",
			Verified:       "unverified",
			ClipName:       firstNonEmpty(r.FileName, r.FileLower),
		})
	}
	return out, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func parsePiTimestamp(tsRaw, dateStr, timeStr string) time.Time {
	if s := strings.TrimSpace(tsRaw); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t
		}
	}
	if dateStr != "" && timeStr != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", dateStr+" "+timeStr, time.Local); err == nil {
			return t
		}
		if t, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+timeStr, time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}
