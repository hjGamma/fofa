package config


type Config struct {
	FofaAPIKey  string `mapstructure:"fofa_api_key"`
	Concurrency int    `mapstructure:"concurrency"` 
	QuerySize   int    `mapstructure:"query_size"`  
	Proxy       string `mapstructure:"proxy"`       

	Query string `mapstructure:"-"`
}

var Cfg = &Config{}
