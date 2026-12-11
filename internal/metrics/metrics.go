package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Registry is a tiny Prometheus text-format metrics registry.
// It is intentionally dependency-free to keep Service-A simple.
type Registry struct {
	mu sync.Mutex

	httpRequests map[string]float64
	httpDuration map[string]struct {
		sum   float64
		count float64
	}
	grpcRequests    map[string]float64
	outboxClaimed   float64
	outboxPublished float64
	outboxFailed    float64
}

func NewRegistry() *Registry {
	return &Registry{
		httpRequests: make(map[string]float64),
		httpDuration: make(map[string]struct {
			sum   float64
			count float64
		}),
		grpcRequests: make(map[string]float64),
	}
}

var Default = NewRegistry()

func key(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+labels[k])
	}
	return strings.Join(pairs, "\x00")
}

func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		v := strings.ReplaceAll(labels[k], "\\", "\\\\")
		v = strings.ReplaceAll(v, "\n", "\\n")
		v = strings.ReplaceAll(v, "\"", "\\\"")
		parts = append(parts, fmt.Sprintf(`%s="%s"`, k, v))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func (r *Registry) ObserveHTTPRequest(method, path string, status int, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	labels := map[string]string{"method": method, "path": path, "status": fmt.Sprintf("%d", status)}
	k := key(labels)
	r.httpRequests[k]++
	d := r.httpDuration[k]
	d.sum += duration.Seconds()
	d.count++
	r.httpDuration[k] = d
}

func (r *Registry) IncGRPCRequest(method, code string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	labels := map[string]string{"method": method, "code": code}
	r.grpcRequests[key(labels)]++
}

func (r *Registry) AddOutboxClaimed(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outboxClaimed += float64(n)
}

func (r *Registry) IncOutboxPublished() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outboxPublished++
}

func (r *Registry) IncOutboxFailed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outboxFailed++
}

func (r *Registry) Render() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	var b strings.Builder

	// HTTP requests
	fmt.Fprintln(&b, "# HELP service_a_http_requests_total Total HTTP requests handled by Service-A")
	fmt.Fprintln(&b, "# TYPE service_a_http_requests_total counter")
	if len(r.httpRequests) == 0 {
		fmt.Fprintln(&b, "service_a_http_requests_total 0")
	} else {
		keys := make([]string, 0, len(r.httpRequests))
		for k := range r.httpRequests {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			labels := parseKey(k)
			fmt.Fprintf(&b, "service_a_http_requests_total%s %g\n", formatLabels(labels), r.httpRequests[k])
		}
	}

	// HTTP duration (sum/count)
	fmt.Fprintln(&b, "# HELP service_a_http_request_duration_seconds_sum Total HTTP request duration in seconds for Service-A")
	fmt.Fprintln(&b, "# TYPE service_a_http_request_duration_seconds_sum counter")
	fmt.Fprintln(&b, "# HELP service_a_http_request_duration_seconds_count Total HTTP request count for Service-A")
	fmt.Fprintln(&b, "# TYPE service_a_http_request_duration_seconds_count counter")
	if len(r.httpDuration) == 0 {
		fmt.Fprintln(&b, "service_a_http_request_duration_seconds_sum 0")
		fmt.Fprintln(&b, "service_a_http_request_duration_seconds_count 0")
	} else {
		keys := make([]string, 0, len(r.httpDuration))
		for k := range r.httpDuration {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			labels := parseKey(k)
			v := r.httpDuration[k]
			fmt.Fprintf(&b, "service_a_http_request_duration_seconds_sum%s %g\n", formatLabels(labels), v.sum)
			fmt.Fprintf(&b, "service_a_http_request_duration_seconds_count%s %g\n", formatLabels(labels), v.count)
		}
	}

	// gRPC requests
	fmt.Fprintln(&b, "# HELP service_a_grpc_requests_total Total gRPC requests handled by Service-A")
	fmt.Fprintln(&b, "# TYPE service_a_grpc_requests_total counter")
	if len(r.grpcRequests) == 0 {
		fmt.Fprintln(&b, "service_a_grpc_requests_total 0")
	} else {
		keys := make([]string, 0, len(r.grpcRequests))
		for k := range r.grpcRequests {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			labels := parseKey(k)
			fmt.Fprintf(&b, "service_a_grpc_requests_total%s %g\n", formatLabels(labels), r.grpcRequests[k])
		}
	}

	// Outbox metrics
	fmt.Fprintln(&b, "# HELP service_a_outbox_claimed_total Outbox messages claimed by the worker")
	fmt.Fprintln(&b, "# TYPE service_a_outbox_claimed_total counter")
	fmt.Fprintf(&b, "service_a_outbox_claimed_total %g\n", r.outboxClaimed)

	fmt.Fprintln(&b, "# HELP service_a_outbox_published_total Outbox messages successfully published to Kafka")
	fmt.Fprintln(&b, "# TYPE service_a_outbox_published_total counter")
	fmt.Fprintf(&b, "service_a_outbox_published_total %g\n", r.outboxPublished)

	fmt.Fprintln(&b, "# HELP service_a_outbox_failed_total Outbox publish attempts that failed")
	fmt.Fprintln(&b, "# TYPE service_a_outbox_failed_total counter")
	fmt.Fprintf(&b, "service_a_outbox_failed_total %g\n", r.outboxFailed)

	return b.String()
}

func parseKey(k string) map[string]string {
	if k == "" {
		return map[string]string{}
	}
	out := map[string]string{}
	parts := strings.Split(k, "\x00")
	for _, p := range parts {
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			out[kv[0]] = kv[1]
		}
	}
	return out
}

// HTTPHandler serves metrics in Prometheus text format.
func (r *Registry) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(r.Render()))
	})
}
