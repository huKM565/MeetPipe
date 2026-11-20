package server

import (
	"net"
	"net/http"
	"net/http/pprof"
	"net/netip"

	"github.com/openlibrecommunity/olcrtc/internal/logger"
)

// ai-generated: mounts stats and optionally pprof without using the default mux.
func statsHTTPHandler(stats http.Handler, listen string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/stats", stats)

	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		logger.Warnf("stats: pprof disabled on invalid listener %s", listen)
		return mux
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || !addr.IsLoopback() {
		logger.Warnf("stats: pprof disabled on non-loopback listener %s", listen)
		return mux
	}

	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}
