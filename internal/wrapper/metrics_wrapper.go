package wrapper

import (
	gometrics "github.com/diftappdev/libpackage/metrics"
	"net/http"
)

func NewRequestCounter(name, help string) *gometrics.Counter {
	return gometrics.NewCounter(name, help, "method", "path", "status")
}
func NewRequestLatency(name, help string) *gometrics.Histogram {
	return gometrics.NewHistogram(name, help, gometrics.DefBuckets, "method", "path")
}
func MetricsHandler() http.HandlerFunc { return gometrics.Handler() }
