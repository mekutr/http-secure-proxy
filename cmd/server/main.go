package main

import (
	"github.com/mekutr/http-secure-proxy/internal/app"
	"github.com/mekutr/http-secure-proxy/internal/config"
	_ "github.com/mekutr/http-secure-proxy/internal/config"
)

func main() {
	app.SetupProxy(
		config.Env.ProxyPort,
		config.Env.ProxyTargetUrl,
	).ListenAndServe()
}
