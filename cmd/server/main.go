package main

import (
	"github.com/mekutr/http-secure-proxy/internal/app/proxy"
	"github.com/mekutr/http-secure-proxy/internal/config"
	_ "github.com/mekutr/http-secure-proxy/internal/config"
)

func main() {
	proxy.SetupProxy(
		config.Env.ProxyPort,
		config.Env.ProxyTargetUrl,
	).ListenAndServe()
}
