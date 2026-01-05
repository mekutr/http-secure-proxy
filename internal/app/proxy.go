package app

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/rs/zerolog/log"
)

type Proxy struct {
	Port         string
	TargetUrl    *url.URL
	ReverseProxy *httputil.ReverseProxy
}

func (p *Proxy) ListenAndServe() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", p.detectAttackAndServe)
	server := &http.Server{
		Addr:    ":" + p.Port,
		Handler: mux,
	}

	log.Info().Msgf("Starting server on port: %s for target: %s", p.Port, p.TargetUrl.String())

	err := server.ListenAndServe()
	if err != nil {
		log.Panic().Err(err)
	}
}

func (p *Proxy) detectAttackAndServe(w http.ResponseWriter, r *http.Request) {
	log.Info().Msgf("Detecting any possible attack and proxying request to %s", p.TargetUrl.String())
	p.ReverseProxy.ServeHTTP(w, r)
}

func SetupProxy(port string, target string) *Proxy {
	targetUrl, err := url.Parse(target)
	if err != nil {
		log.Panic().Err(err)
	}

	return &Proxy{
		Port:         port,
		TargetUrl:    targetUrl,
		ReverseProxy: httputil.NewSingleHostReverseProxy(targetUrl),
	}
}
