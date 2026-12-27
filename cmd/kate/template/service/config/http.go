package config

import (
	"time"

	"github.com/stn81/kate/app"
	"gopkg.in/ini.v1"
)

// HTTP is the http config instance
var HTTP = &HTTPConfig{}

// HTTPConfig defines the HTTP config
type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
	MaxBodyBytes      int64
	LogFile           string
	LogSampler        LogSamplerConfig
	HandleTimeout     time.Duration
}

// SectionName implements the `Config.SectionName()` method
func (conf *HTTPConfig) SectionName() string {
	return "http"
}

// Load implements the `Config.Load()` method
func (conf *HTTPConfig) Load(section *ini.Section) error {
	conf.Addr = section.Key("addr").MustString(":8080")
	conf.ReadHeaderTimeout = section.Key("read_header_timeout").MustDuration(3 * time.Second)
	conf.ReadTimeout = section.Key("read_timeout").MustDuration(5 * time.Second)
	conf.WriteTimeout = section.Key("write_timeout").MustDuration(15 * time.Second)
	conf.IdleTimeout = section.Key("idle_timeout").MustDuration(90 * time.Second)
	conf.MaxHeaderBytes = section.Key("max_header_bytes").MustInt(1048576)
	conf.MaxBodyBytes = section.Key("max_body_bytes").MustInt64(1073741824)
	conf.LogFile = section.Key("log_file").MustString(app.GetName() + ".access")
	conf.LogSampler.Enabled = section.Key("log_sampler_enabled").MustBool(false)
	conf.LogSampler.Tick = section.Key("log_sampler_tick").MustDuration(time.Second)
	conf.LogSampler.First = section.Key("log_sampler_first").MustInt(100)
	conf.LogSampler.ThereAfter = section.Key("log_sampler_thereafter").MustInt(10000)
	conf.HandleTimeout = section.Key("handle_timeout").MustDuration(30 * time.Second)
	return nil
}
