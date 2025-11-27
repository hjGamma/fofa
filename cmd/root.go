package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"fofaDetection/internal/config"
	"fofaDetection/internal/fofa"
	"fofaDetection/internal/screenshot"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	searchQuery string
)


var rootCmd = &cobra.Command{
	Use:   "fofa-screenshot-cli",
	Short: "从 FOFA 搜索结果中获取网站截图并输出结果",
	Run: func(cmd *cobra.Command, args []string) {
		if config.Cfg.Query == "" {
			log.Fatal("Error: Search query (-q) is required.")
		}
		if config.Cfg.FofaAPIKey == "" {
			log.Fatal("Error: FOFA API Key (-k or config) is required.")
		}

		log.Printf("Effective Configuration: Concurrency=%d, QuerySize=%d, Proxy='%s'\n",
			config.Cfg.Concurrency, config.Cfg.QuerySize, config.Cfg.Proxy)

		fofaClient := fofa.NewClient(config.Cfg.FofaAPIKey, config.Cfg.Proxy)

		fofaResults, err := fofaClient.Search(config.Cfg.Query, config.Cfg.QuerySize)
		if err != nil {
			log.Fatalf("FOFA search failed: %v", err)
		}
		if len(fofaResults) == 0 {
			fmt.Println("No results found from FOFA.")
			return
		}

		os.MkdirAll("screenshots", 0755)

		screenshotResults := screenshot.RunCaptures(fofaResults, config.Cfg.Concurrency)

		fmt.Println("\n--- 搜索与截图结果 ---")
		for _, res := range screenshotResults {
			if res.Error != nil {

				fmt.Printf("%s, ERROR, ERROR, Failed (%v)\n", res.URL, res.Error)
			} else {
				fmt.Printf("%s, %d, %s, %s\n", res.URL, res.StatusCode, res.Title, res.ImageFile)
			}
		}
	},
}

// Execute 启动根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)


	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "config.yaml", "config file path (default is config.yaml)")


	rootCmd.PersistentFlags().StringVarP(&searchQuery, "query", "q", "", "FOFA search syntax (required)")
	rootCmd.MarkPersistentFlagRequired("query")


	rootCmd.PersistentFlags().StringVarP(&config.Cfg.FofaAPIKey, "key", "k", "", "FOFA API Key (can be set via config file or env FOFA_API_KEY)")
	rootCmd.PersistentFlags().IntVarP(&config.Cfg.Concurrency, "concurrency", "j", 5, "Number of concurrent screenshots")
	rootCmd.PersistentFlags().IntVarP(&config.Cfg.QuerySize, "size", "s", 100, "Number of FOFA results to retrieve")
	rootCmd.PersistentFlags().StringVarP(&config.Cfg.Proxy, "proxy", "p", "", "HTTP/SOCKS proxy address (e.g., http://127.0.0.1:8080)")

	// 将命令行参数与 Viper 绑定
	viper.BindPFlag("fofa_api_key", rootCmd.PersistentFlags().Lookup("key"))
	viper.BindPFlag("concurrency", rootCmd.PersistentFlags().Lookup("concurrency"))
	viper.BindPFlag("query_size", rootCmd.PersistentFlags().Lookup("size"))
	viper.BindPFlag("proxy", rootCmd.PersistentFlags().Lookup("proxy"))

}


func initConfig() {

	viper.SetDefault("concurrency", 5)
	viper.SetDefault("query_size", 100)
	viper.SetConfigFile(cfgFile)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err == nil {
		log.Printf("Successfully loaded config file: %s", viper.ConfigFileUsed())
	} else {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Printf("Warning reading config file: %v", err)
		}
	}


	viper.SetEnvPrefix("FOFA")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // 允许使用 FOFA_API_KEY
	viper.AutomaticEnv()

	if err := viper.Unmarshal(config.Cfg); err != nil {
		log.Fatalf("Unable to unmarshal config into struct: %v", err)
	}

	config.Cfg.Query = searchQuery
}
