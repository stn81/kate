package config

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// Config defines the config interface
type Config interface {
	// SectionName return the section name
	SectionName() string

	// Load the config in the section specified in `SectionName()`
	Load(*ini.Section) error
}

// Load load all configs
//
// CLI 原型没有 http / profiling / pid 这些常驻服务的配置段：全部配置段都来自
// 可选组件，两者都裁掉时 configs 为空切片，Load 退化为「只校验 ini 可解析」。
func Load(file string) error {
	var (
		iniFile *ini.File
		err     error
	)

	if iniFile, err = ini.Load(file); err != nil {
		return fmt.Errorf("load config: %v", err)
	}

	configs := []Config{
		//kate:begin mysql
		DB,
		//kate:end mysql
		//kate:begin redis
		Redis,
		//kate:end redis
	}

	for _, config := range configs {
		section := iniFile.Section(config.SectionName())
		if err = config.Load(section); err != nil {
			return fmt.Errorf("load config: section=%v, error=%v", config.SectionName(), err)
		}
	}
	return nil
}
