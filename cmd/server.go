package cmd

import (
	"github.com/spf13/cobra"
	"github.com/jiaozhouke/xiangxu/internal/config"
	"github.com/jiaozhouke/xiangxu/internal/server"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动 HTTP 服务",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile, v)
		if err != nil {
			return err
		}
		return server.Start(cfg.Addr, cfg.DictDir)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().String("addr", ":8080", "listen address")
	v.BindPFlag("addr", serverCmd.Flags().Lookup("addr"))
}
