package getendpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/auth"
)

// RunOptions configures a GET benchmark run.
type RunOptions struct {
	ProfileSlug       string
	BenchmarkProfile  string
	IterationsDefault int
	BaseURL           string
	OutPath           string
	JWTSecret         string
	// LegacyASGISkips applies Python ASGI exclusions for /api/feed/global(+events).
	LegacyASGISkips bool
}

// Run executes the benchmark and writes incremental JSON to OutPath.
func Run(ctx context.Context, pool *pgxpool.Pool, opt RunOptions) (*Payload, error) {
	userID, username, err := LoadUserByProfileSlug(ctx, pool, opt.ProfileSlug)
	if err != nil {
		return nil, err
	}
	token, err := auth.IssueSessionJWT(opt.JWTSecret, userID, 3600)
	if err != nil {
		return nil, err
	}
	pctx, err := LoadParamContext(ctx, pool, userID)
	if err != nil {
		return nil, err
	}
	paths := CollectGETPathTemplates()

	results, done := loadResume(opt.OutPath)
	if _, complete := done["_complete"]; complete {
		var prior Payload
		b, _ := os.ReadFile(opt.OutPath)
		_ = json.Unmarshal(b, &prior)
		return &prior, nil
	}
	payload := &Payload{
		Meta: Meta{
			Status:            "in_progress",
			BenchmarkProfile:  opt.BenchmarkProfile,
			ProfileSlug:       opt.ProfileSlug,
			UserID:            userID.String(),
			Username:          username,
			IterationsDefault: opt.IterationsDefault,
			Transport:         "http",
			BaseURL:           strings.TrimRight(opt.BaseURL, "/"),
			EndpointCount:     len(paths),
		},
		Results: results,
	}
	flushPayload(opt.OutPath, payload)

	client := &http.Client{Timeout: requestTimeoutSeconds * time.Second}
	base := strings.TrimRight(opt.BaseURL, "/")

	for idx, template := range paths {
		if _, already := done[template]; already {
			continue
		}
		fmt.Printf("[%d/%d] %s\n", idx+1, len(paths), template)

		if skipReason := skipTemplate(template, opt.LegacyASGISkips); skipReason != "" {
			payload.Results = append(payload.Results, skippedResult(template, skipReason))
			flushPayload(opt.OutPath, payload)
			continue
		}

		resolved, skipReason := ResolvePath(template, pctx)
		if resolved == "" {
			payload.Results = append(payload.Results, skippedResult(template, skipReason))
			flushPayload(opt.OutPath, payload)
			continue
		}

		nIter := IterationsForPath(template, opt.BenchmarkProfile, opt.IterationsDefault)
		reqURL := base + resolved
		authHeader := PathNeedsAuth(template)

		var latencies []float64
		var sizes []int
		var statuses []int
		errors := 0
		var memSamples []float64

		for range nIter {
			if m := ContainerMemMiB(); m != nil {
				memSamples = append(memSamples, *m)
			}
			start := time.Now()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
			if err != nil {
				errors++
				continue
			}
			if authHeader {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := client.Do(req)
			elapsed := float64(time.Since(start).Milliseconds())
			if err != nil {
				errors++
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			latencies = append(latencies, elapsed)
			statuses = append(statuses, resp.StatusCode)
			sizes = append(sizes, len(body))
			if m := ContainerMemMiB(); m != nil {
				memSamples = append(memSamples, *m)
			}
		}

		payload.Results = append(payload.Results, measuredResult(template, resolved, authHeader, nIter, latencies, sizes, statuses, errors, memSamples))
		flushPayload(opt.OutPath, payload)
	}

	payload.Meta.Status = "complete"
	flushPayload(opt.OutPath, payload)
	return payload, nil
}

func skipTemplate(template string, legacyASGI bool) string {
	if legacyASGI {
		if _, ok := LegacyASGISkipTemplates[template]; ok {
			return "excluded_asgi_hang_use_http"
		}
		return ""
	}
	if _, ok := SSESkipTemplates[template]; ok {
		return "excluded_sse_stream"
	}
	return ""
}

func skippedResult(template, reason string) EndpointResult {
	mem := ContainerMemMiB()
	return EndpointResult{
		Method:             "GET",
		PathTemplate:       template,
		PathResolved:       "",
		Auth:               PathNeedsAuth(template),
		Iterations:         0,
		StatusMode:         0,
		StatusCounts:       map[string]int{},
		Skipped:            true,
		SkipReason:         &reason,
		ContainerMemMiBAvg: mem,
	}
}

func measuredResult(
	template, resolved string,
	auth bool,
	nIter int,
	latencies []float64,
	sizes, statuses []int,
	errors int,
	memSamples []float64,
) EndpointResult {
	statusCounts := map[string]int{}
	for _, st := range statuses {
		key := fmt.Sprintf("%d", st)
		statusCounts[key]++
	}
	mode := 0
	if len(statuses) > 0 {
		mode = statusMode(statuses)
	}
	var avg, p50, p95, bodyAvg, memAvg *float64
	if len(latencies) > 0 {
		a := mean(latencies)
		avg = &a
		m := median(latencies)
		p50 = &m
		if len(latencies) >= 5 {
			v := percentile(latencies, 0.95)
			p95 = &v
		}
	}
	if len(sizes) > 0 {
		b := meanInt(sizes)
		bodyAvg = &b
	}
	if len(memSamples) > 0 {
		m := mean(memSamples)
		memAvg = &m
	}
	return EndpointResult{
		Method:             "GET",
		PathTemplate:       template,
		PathResolved:       resolved,
		Auth:               auth,
		Iterations:         nIter,
		StatusMode:         mode,
		StatusCounts:       statusCounts,
		LatencyMSAvg:       avg,
		LatencyMSP50:       p50,
		LatencyMSP95:       p95,
		BodyBytesAvg:       bodyAvg,
		Errors:             errors,
		Skipped:            false,
		SkipReason:         nil,
		ContainerMemMiBAvg: memAvg,
	}
}

func flushPayload(path string, payload *Payload) {
	var memAll []float64
	tested := 0
	for _, r := range payload.Results {
		if !r.Skipped {
			tested++
		}
		if r.ContainerMemMiBAvg != nil {
			memAll = append(memAll, *r.ContainerMemMiBAvg)
		}
	}
	payload.Meta.EndpointsRecorded = len(payload.Results)
	payload.Meta.EndpointsTested = tested
	payload.Meta.TimestampUTC = time.Now().UTC().Format(time.RFC3339)
	if len(memAll) > 0 {
		v := mean(memAll)
		payload.Meta.ContainerMemMiBOverallAvg = &v
	}
	atomicWriteJSON(path, payload)
}

func loadResume(path string) ([]EndpointResult, map[string]struct{}) {
	done := map[string]struct{}{}
	if path == "" {
		return nil, done
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, done
	}
	var prior Payload
	if json.Unmarshal(b, &prior) != nil {
		return nil, done
	}
	if prior.Meta.Status == "complete" {
		done["_complete"] = struct{}{}
	}
	for _, r := range prior.Results {
		done[r.PathTemplate] = struct{}{}
	}
	if _, complete := done["_complete"]; complete {
		return prior.Results, done
	}
	fmt.Printf("resume: %d endpoints already recorded\n", len(prior.Results))
	return prior.Results, done
}

func atomicWriteJSON(path string, payload *Payload) {
	if path == "" {
		return
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		_ = os.WriteFile(path, b, 0o644)
		return
	}
	_ = os.Rename(tmp, path)
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var s float64
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func meanInt(xs []int) float64 {
	if len(xs) == 0 {
		return 0
	}
	var s float64
	for _, x := range xs {
		s += float64(x)
	}
	return s / float64(len(xs))
}

func median(xs []float64) float64 {
	cp := append([]float64(nil), xs...)
	sort.Float64s(cp)
	n := len(cp)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return cp[n/2]
	}
	return (cp[n/2-1] + cp[n/2]) / 2
}

func percentile(xs []float64, p float64) float64 {
	cp := append([]float64(nil), xs...)
	sort.Float64s(cp)
	i := int(math.Round(p * float64(len(cp)-1)))
	if i < 0 {
		i = 0
	}
	if i >= len(cp) {
		i = len(cp) - 1
	}
	return cp[i]
}

func statusMode(statuses []int) int {
	counts := map[int]int{}
	for _, s := range statuses {
		counts[s]++
	}
	best, bestN := 0, -1
	for s, n := range counts {
		if n > bestN {
			best, bestN = s, n
		}
	}
	return best
}
