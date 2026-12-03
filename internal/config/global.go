package config

var globalConfig *Config

func SetGlobal(cfg *Config) {
	globalConfig = cfg
}

func GetGlobal() *Config {
	return globalConfig
}
