package config

import (
	"os"
	"strconv"

	"github.com/rs/zerolog/log"
)

var Env *Environment

type Environment struct {
	ProxyPort           string
	ProxyTargetUrl      string
	EnablePrettyLogging bool
}

func initEnv() {
	env := &Environment{}

	env.ProxyPort = os.Getenv("PROXY_PORT")
	if env.ProxyPort == "" {
		log.Panic().Msg("PROXY_PORT environment variable not set")
	}

	env.ProxyTargetUrl = os.Getenv("PROXY_TARGET_URL")
	if env.ProxyTargetUrl == "" {
		log.Panic().Msg("PROXY_TARGET_URL environment variable not set")
	}

	var err error
	env.EnablePrettyLogging, err = strconv.ParseBool(os.Getenv("ENABLE_PRETTY_LOGGING"))
	if err != nil {
		log.Panic().Msg("ENABLE_PRETTY_LOGGING environment variable not set")
	}

	Env = env
}
