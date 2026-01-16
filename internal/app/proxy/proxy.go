package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/mekutr/http-secure-proxy/internal/app/attack/bruteforce"
	"github.com/mekutr/http-secure-proxy/internal/app/attack/fileinclusion"
	"github.com/mekutr/http-secure-proxy/internal/app/attack/sqli"
	"github.com/mekutr/http-secure-proxy/internal/app/util"
	requestUtil "github.com/mekutr/http-secure-proxy/internal/app/util/request"
	"github.com/rs/zerolog/log"
)

type Proxy struct {
	Port         string
	TargetUrl    *url.URL
	ReverseProxy *httputil.ReverseProxy
}

func (p *Proxy) ListenAndServe() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", p.ReverseProxy.ServeHTTP)
	server := &http.Server{
		Addr:    ":" + p.Port,
		Handler: mux,
	}

	log.Info().
		Str("Listening on port", p.Port).
		Str("Target URL", p.TargetUrl.String()).
		Msg("Starting proxy")

	err := server.ListenAndServe()
	if err != nil {
		log.Panic().
			Err(err).
			Msg("Error starting proxy")
	}
}

func SetupProxy(port string, target string) *Proxy {
	target = strings.TrimRight(target, "/")
	targetUrl, err := url.Parse(target)
	if err != nil {
		log.Panic().Err(err)
	}

	return &Proxy{
		Port:         port,
		TargetUrl:    targetUrl,
		ReverseProxy: setupReverseProxy(targetUrl),
	}
}

func setupReverseProxy(target *url.URL) *httputil.ReverseProxy {
	bfDetector := bruteforce.New()
	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			director(req)
			req.URL = &url.URL{
				Scheme: target.Scheme,
				Host:   target.Host,
				Path:   req.URL.Path,
			}
		},

		ModifyResponse: func(res *http.Response) error {
			return modifyResponse(res, bfDetector)
		},
	}
}

func director(req *http.Request) {
	addr, err := requestUtil.GetRemoteHost(req)
	if err != nil {
		log.Error().
			Err(err).
			Str("Addr", addr).
			Msg("Failed to get remote host")
	}

	requestData, err := util.Bind(req)
	// If binder errors out, log the error and proxy the traffic
	// The reason we are proxying because we don't want to affect the app usability if something errors out
	// Instead, we prefer to log and fix it later
	if err != nil {
		log.Error().
			Err(err).
			Msg("Failed to bind request")
		return
	}

	// detect and log file inclusion attack
	for _, val := range requestData {
		reasons, err := fileinclusion.Detect(val)
		if err != nil {
			log.Error().
				Err(err).
				Msg("Failed to detect file inclusion")
		}
		for _, reason := range reasons {
			log.Warn().
				Str("Addr", addr).
				Str("Reason", reason).
				Msg("File inclusion attach detected")
		}
	}

	// detect and log sql injection attack
	for _, val := range requestData {
		reasons, err := sqli.Detect(val)
		if err != nil {
			log.Error().
				Err(err).
				Msg("Failed to detect file inclusion")
		}
		for _, reason := range reasons {
			log.Warn().
				Str("Addr", addr).
				Str("Pattern", reason.Pattern).
				Str("Description", reason.Description).
				Msg("SQL injection attach detected")
		}
	}
}

func modifyResponse(res *http.Response, bruteforceDetector *bruteforce.Detector) error {
	if res.StatusCode != http.StatusUnauthorized && res.StatusCode != http.StatusForbidden {
		return nil
	}

	req := res.Request
	addr, err := requestUtil.GetRemoteHost(req)
	if err != nil {
		log.Error().
			Err(err).
			Str("RemoteAddr", addr).
			Msg("Failed to get remote host")
	}
	token := requestUtil.GetAuthToken(req)

	reasons := bruteforceDetector.Detect(addr, token)
	for _, reason := range reasons {
		log.Warn().
			Str("Addr", addr).
			Str("Reason", reason).
			Msg("Bruteforce attack detected")
	}

	return nil
}
