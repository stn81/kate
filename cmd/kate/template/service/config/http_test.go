package config

import (
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func TestHTTPConfigTimeoutDefaults(t *testing.T) {
	f, err := ini.Load([]byte("[http]\n"))
	if err != nil {
		t.Fatalf("parse empty http ini: %v", err)
	}

	var conf HTTPConfig
	if err := conf.Load(f.Section(conf.SectionName())); err != nil {
		t.Fatalf("load http config defaults: %v", err)
	}

	if conf.ReadHeaderTimeout != 3*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 3s", conf.ReadHeaderTimeout)
	}
	if conf.ReadTimeout != 5*time.Second {
		t.Errorf("ReadTimeout = %v, want 5s", conf.ReadTimeout)
	}
	if conf.WriteTimeout != 15*time.Second {
		t.Errorf("WriteTimeout = %v, want 15s", conf.WriteTimeout)
	}
	if conf.IdleTimeout != 90*time.Second {
		t.Errorf("IdleTimeout = %v, want 90s", conf.IdleTimeout)
	}
}

func TestHTTPConfigTimeoutOverrides(t *testing.T) {
	const raw = `[http]
read_header_timeout = 2s
read_timeout = 8s
write_timeout = 20s
idle_timeout = 120s
`
	f, err := ini.Load([]byte(raw))
	if err != nil {
		t.Fatalf("parse override http ini: %v", err)
	}

	var conf HTTPConfig
	if err := conf.Load(f.Section(conf.SectionName())); err != nil {
		t.Fatalf("load http config overrides: %v", err)
	}

	if conf.ReadHeaderTimeout != 2*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 2s", conf.ReadHeaderTimeout)
	}
	if conf.ReadTimeout != 8*time.Second {
		t.Errorf("ReadTimeout = %v, want 8s", conf.ReadTimeout)
	}
	if conf.WriteTimeout != 20*time.Second {
		t.Errorf("WriteTimeout = %v, want 20s", conf.WriteTimeout)
	}
	if conf.IdleTimeout != 120*time.Second {
		t.Errorf("IdleTimeout = %v, want 120s", conf.IdleTimeout)
	}
}
