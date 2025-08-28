package config

type Config struct {
	Addr string
}

func LoadConfig() *Config {
	return &Config{
		Addr: ":9000",
	}
}
