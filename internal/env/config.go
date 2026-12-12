package env

// Config defines the configuration structure.
type Config struct {
	General struct {
		Listen             string `mapstructure:"listen"`
		AssetsPath         string `mapstructure:"assets_path"`
		MediaPath          string `mapstructure:"media_path"`
		Streamer           string `mapstructure:"streamer"`
		Version            string `mapstructure:"version"`
		AudioStreamBaseURL string `mapstructure:"audio_stream_base_url"`
		TLSCertFile        string `mapstructure:"tls_cert_file"`
		TLSKeyFile         string `mapstructure:"tls_key_file"`
	} `mapstructure:"general"`

	PostgreSQL struct {
		DSN                string `mapstructure:"dsn"`
		Automigrate        bool
		MaxOpenConnections int `mapstructure:"max_open_connections"`
		MaxIdleConnections int `mapstructure:"max_idle_connections"`
	} `mapstructure:"postgresql"`
}

// C holds the global configuration.
var config Config

// Get returns the configuration.
func GetConfig() *Config {
	return &config
}
