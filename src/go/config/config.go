package config

import (
	"fmt"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the application
type Config struct {
	Detection   DetectionConfig   `yaml:"detection"`
	Community   CommunityConfig   `yaml:"community"`
	BlastRadius BlastRadiusConfig `yaml:"blast_radius"`
	API         APIConfig         `yaml:"api"`
	Performance PerformanceConfig `yaml:"performance"`
	Logging     LoggingConfig     `yaml:"logging"`
}

// DetectionConfig holds detection-related configuration
type DetectionConfig struct {
	Threshold float64       `yaml:"threshold"`
	Weights   WeightsConfig `yaml:"weights"`
}

// WeightsConfig holds scoring weight configuration
type WeightsConfig struct {
	HighRiskEdge   float64 `yaml:"high_risk_edge"`
	VisitOverlap   float64 `yaml:"visit_overlap"`
	AddressOverlap float64 `yaml:"address_overlap"`
}

// CommunityConfig holds community detection configuration
type CommunityConfig struct {
	Resolution  float64 `yaml:"resolution"`
	NumWorkers  int     `yaml:"num_workers"`
	Incremental bool    `yaml:"incremental"`
}

// BlastRadiusConfig holds blast radius calculation configuration
type BlastRadiusConfig struct {
	AvgBillingPerVisit   float64 `yaml:"avg_billing_per_visit"`
	AvgBillingPerPatient float64 `yaml:"avg_billing_per_patient"`
}

// APIConfig holds API server configuration
type APIConfig struct {
	Address string `yaml:"address"`
	Timeout int    `yaml:"timeout"`
}

// PerformanceConfig holds performance optimization settings
type PerformanceConfig struct {
	MaxPatients         int    `yaml:"max_patients"`
	EnableProfiling     bool   `yaml:"enable_profiling"`
	MemoryOptimization string `yaml:"memory_optimization"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level string `yaml:"level"`
}

var (
	cfg  *Config
	once sync.Once
)

// Load loads configuration from the specified file path
func Load(configPath string) (*Config, error) {
	var loadErr error
	once.Do(func() {
		data, err := os.ReadFile(configPath)
		if err != nil {
			loadErr = fmt.Errorf("failed to read config file: %w", err)
			return
		}

		cfg = &Config{}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			loadErr = fmt.Errorf("failed to parse config file: %w", err)
			return
		}

		// Set defaults if not specified
		setDefaults(cfg)
	})

	if loadErr != nil {
		return nil, loadErr
	}
	return cfg, nil
}

// Get returns the loaded configuration
func Get() *Config {
	if cfg == nil {
		// Try loading from default paths
		defaultPaths := []string{
			"config.yaml",
			"../config.yaml",
			"../../config.yaml",
			"../../../config.yaml",
		}
		for _, p := range defaultPaths {
			if _, err := Load(p); err == nil {
				break
			}
		}
	}
	return cfg
}

// setDefaults sets default values for configuration
func setDefaults(c *Config) {
	if c.Detection.Threshold == 0 {
		c.Detection.Threshold = 10.0
	}
	if c.Detection.Weights.HighRiskEdge == 0 {
		c.Detection.Weights.HighRiskEdge = 10.0
	}
	if c.Detection.Weights.VisitOverlap == 0 {
		c.Detection.Weights.VisitOverlap = 5.0
	}
	if c.Detection.Weights.AddressOverlap == 0 {
		c.Detection.Weights.AddressOverlap = 3.0
	}
	if c.Community.Resolution == 0 {
		c.Community.Resolution = 1.0
	}
	if c.Community.NumWorkers == 0 {
		c.Community.NumWorkers = 0 // 0 = auto-detect based on CPU cores
	}
	if c.BlastRadius.AvgBillingPerVisit == 0 {
		c.BlastRadius.AvgBillingPerVisit = 800.0
	}
	if c.BlastRadius.AvgBillingPerPatient == 0 {
		c.BlastRadius.AvgBillingPerPatient = 500.0
	}
	if c.API.Address == "" {
		c.API.Address = ":8080"
	}
	if c.API.Timeout == 0 {
		c.API.Timeout = 30
	}
	if c.Performance.MaxPatients == 0 {
		c.Performance.MaxPatients = 0 // 0 = no limit
	}
	if c.Performance.MemoryOptimization == "" {
		c.Performance.MemoryOptimization = "basic"
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
}
