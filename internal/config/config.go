package config

import (
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	App struct {
		Workers         int  `yaml:"workers"`
		BatchSize       int  `yaml:"batch_size"`
		HighThroughput  bool `yaml:"high_throughput"`
	} `yaml:"app"`
	
	PatternDB struct {
		DefaultPath   string `yaml:"default_path"`
		CustomersPath string `yaml:"customers_path"`
	} `yaml:"patterndb"`
	
	Input struct {
		Path   string `yaml:"path"`
		Format string `yaml:"format"`
	} `yaml:"input"`
	
	Output struct {
		Path          string `yaml:"path"`
		MatchedDir    string `yaml:"matched_dir"`
		UnmatchedDir  string `yaml:"unmatched_dir"`
		ErrorsDir     string `yaml:"errors_dir"`
		Format        string `yaml:"format"`
	} `yaml:"output"`
	
	Metrics struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"metrics"`
}

func LoadConfig(path string) (*Config, error) {
	cfg := &Config{}
	
	cfg.App.Workers = 4
	cfg.App.BatchSize = 100
	cfg.App.HighThroughput = true
	
	cfg.PatternDB.DefaultPath = "patterns/default/patterns.xml"
	cfg.PatternDB.CustomersPath = "patterns/customers/"
	
	cfg.Input.Path = "input"
	cfg.Input.Format = "json"
	
	cfg.Output.Path = "output"
	cfg.Output.MatchedDir = "matched"
	cfg.Output.UnmatchedDir = "unmatched"
	cfg.Output.ErrorsDir = "errors"
	cfg.Output.Format = "json"
	
	cfg.Metrics.Enabled = true
	
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return cfg, nil
		}
		
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return cfg, err
		}
	}
	
	return cfg, nil
}
