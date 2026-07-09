package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/stn81/kate/app"

	"github.com/stn81/kate/cmd/kate/template/cli/app/kateapp/cmd"
)

var (
	rootCmd = &cobra.Command{
		Use:        app.GetName(),
		Short:      "Sample CLI",
		SuggestFor: []string{app.GetName()},
		// 命令执行期出错时不再糊一屏 usage；错误由 main 统一打印，避免重复。
		SilenceUsage:  true,
		SilenceErrors: true,
	}
)

func main() {
	cobra.EnablePrefixMatching = true
	rootCmd.PersistentFlags().StringVar(&cmd.GlobalFlags.ConfigFile, "config", app.GetDefaultConfigFile(), "config file path")

	rootCmd.AddCommand(
		cmd.NewVersionCmd(),
		cmd.NewHelloCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", app.GetName(), err)
		// 批处理必须以非零码表达失败，供调度器 / shell 判定。
		os.Exit(1)
	}
}
