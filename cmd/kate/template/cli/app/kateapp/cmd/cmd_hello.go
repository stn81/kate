package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/stn81/kate/app"
	"go.uber.org/zap"

	//kate:begin redis
	"github.com/stn81/kate/rdb"
	//kate:end redis

	"github.com/stn81/kate/cmd/kate/template/cli/config"
	//kate:begin mysql
	"github.com/stn81/kate/cmd/kate/template/cli/model"
	//kate:end mysql
)

// NewHelloCmd 是批处理子命令的样板：加载配置 → 初始化依赖 → 干活 → 退出。
// 照着它写你自己的命令，然后删掉本文件。
func NewHelloCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hello",
		Short: "Sample command: load config, init deps, do work, exit",
		RunE:  helloCmdFunc,
	}
}

func helloCmdFunc(_ *cobra.Command, _ []string) error {
	if err := config.Load(GlobalFlags.ConfigFile); err != nil {
		return fmt.Errorf("load config %s: %w", GlobalFlags.ConfigFile, err)
	}

	logger := initLogger()
	defer func() { _ = logger.Sync() }()

	//kate:begin redis
	rdb.Init(config.Redis.Config)
	defer rdb.Uninit()
	//kate:end redis

	//kate:begin mysql
	model.Init(logger)
	defer model.Uninit()
	//kate:end mysql

	logger.Info("hello", zap.String("app", app.GetName()))
	_, _ = fmt.Fprintln(os.Stdout, "hello from "+app.GetName())
	return nil
}
