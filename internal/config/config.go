package config

import "github.com/spf13/viper"

type Config struct {
	DictDir string `mapstructure:"dict_dir"`
	Addr    string `mapstructure:"addr"`
}

func Load(cfgFile string, v *viper.Viper) (*Config, error) {
	v.SetConfigType("toml")
	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName("config")
		v.AddConfigPath("$HOME/.config/xiangxu")
	}
	v.SetDefault("dict_dir", "./dict")
	v.SetDefault("addr", ":8080")
	v.AutomaticEnv()
	v.SetEnvPrefix("XIANGXU")
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}
	var cfg Config
	return &cfg, v.Unmarshal(&cfg)
}
