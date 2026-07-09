package cfg

import "os"

type Config struct {
	KubeConfig string `json:"kubeconfig"`
}

func NewConfig() *Config {
	return &Config{
		KubeConfig: os.Getenv("KUBECONFIG"),
	}
}
