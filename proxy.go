package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

func newProxyHandler(secret string) http.Handler {
	backend, err := url.Parse(os.Getenv("BACKEND_URL"))
	if err != nil || backend == nil || backend.Scheme != "http" || backend.Host == "" {
		log.Fatal("BACKEND_URL must be an HTTP URL, e.g. http://legacy:8080")
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(backend)
			req.Out.Header.Del("Authorization") // Do not expose the JWT to the legacy service.
			req.SetXForwarded()
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := strings.Fields(r.Header.Get("Authorization"))
		if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || !validToken(auth[1], secret) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Unauthorized: valid JWT required", http.StatusUnauthorized)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	return handler
}
