package main

import "gitlab.gutocarvalho.net/open/base/goweb/metrics"

// newMetrics is what the POET_METRICS_LISTEN listener shows: the requests by route, never by path.
func (s *server) newMetrics() *metrics.Registry {
	return metrics.New("destaque", version)
}
