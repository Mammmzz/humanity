package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	Game     GameConfig     `yaml:"game"`
	Security SecurityConfig `yaml:"security"`
}

type ServerConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	TickRate int    `yaml:"tick_rate"`
}

type DatabaseConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	User           string `yaml:"user"`
	Password       string `yaml:"password"`
	Name           string `yaml:"name"`
	MaxConnections int    `yaml:"max_connections"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type GameConfig struct {
	WorldWidth         int     `yaml:"world_width"`
	WorldHeight        int     `yaml:"world_height"`
	MaxPlayersPerWorld int     `yaml:"max_players_per_world"`
	PlayerSpeed        float64 `yaml:"player_speed"`
	JumpForce          float64 `yaml:"jump_force"`
	Gravity            float64 `yaml:"gravity"`
}

type SecurityConfig struct {
	MaxActionsPerSecond int     `yaml:"max_actions_per_second"`
	PositionTolerance   float64 `yaml:"position_tolerance"`
	SessionTimeout      int     `yaml:"session_timeout"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Override with environment variables if present
	if host := os.Getenv("DB_HOST"); host != "" {
		cfg.Database.Host = host
	}
	if redisHost := os.Getenv("REDIS_HOST"); redisHost != "" {
		cfg.Redis.Host = redisHost
	}

	return &cfg, nil
}
