package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Kural struct {
	Ad           string `yaml:"name"`
	Kalıp        string `yaml:"pattern"`
	KritikSeviye string `yaml:"severity"`
}

type Config struct {
	Kurallar []Kural `yaml:"rules"`
}

func KurallariYukle(dosyaYolu string) (*Config, error) {
	dosya, hata := os.ReadFile(dosyaYolu)
	if hata != nil {
		return nil, hata
	}

	var cfg Config
	hata = yaml.Unmarshal(dosya, &cfg)
	if hata != nil {
		return nil, hata
	}

	return &cfg, nil
}
