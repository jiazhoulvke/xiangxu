package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/jiaozhouke/xiangxu/internal/config"
	"github.com/jiaozhouke/xiangxu/internal/dict"
	"github.com/jiaozhouke/xiangxu/internal/render"
)

var jsonOutput bool

var dictCmd = &cobra.Command{
	Use:   "dict [word]",
	Short: "查询单词释义",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile, v)
		if err != nil {
			return err
		}
		mgr := dict.NewManager(cfg.DictDir)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("load dicts: %w", err)
		}
		defer mgr.Close()
		query := args[0]
		results := mgr.Lookup(query)
		if len(results) == 0 {
			if jsonOutput {
				json.NewEncoder(cmd.OutOrStdout()).Encode(
					map[string]string{"error": fmt.Sprintf("not found: %s", query)})
				return nil
			}
			fmt.Printf("未找到 %q\n", query)
			return nil
		}
		if jsonOutput {
			type item struct {
				Dict       string `json:"dict"`
				Definition string `json:"definition"`
			}
			resp := struct {
				Query   string `json:"query"`
				Results []item `json:"results"`
			}{
				Query:   query,
				Results: make([]item, 0, len(results)),
			}
			for _, r := range results {
				resp.Results = append(resp.Results, item{
					Dict:       r.DictName,
					Definition: string(r.Record),
				})
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetEscapeHTML(false)
			enc.Encode(resp)
			return nil
		}
		for _, r := range results {
			fmt.Printf("\n=== %s ===\n", r.DictName)
			fmt.Println(render.RenderTerminal(string(r.Record)))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(dictCmd)
	dictCmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
}
