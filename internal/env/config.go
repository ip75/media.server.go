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
		MaxOpenConnections int `mapstructure:"max_open_connections"`
		MaxIdleConnections int `mapstructure:"max_idle_connections"`
	} `mapstructure:"postgresql"`

	Qdrant struct {
		Host                 string  `mapstructure:"host"`
		Port                 int     `mapstructure:"port"`
		Collection           string  `mapstructure:"collection"`
		APIKey               string  `mapstructure:"api_key"`
		UseTLS               bool    `mapstructure:"use_tls"`
		SearchTimeoutSeconds int     `mapstructure:"search_timeout_seconds"`
		IndexTimeoutSeconds  int     `mapstructure:"index_timeout_seconds"`
		ScoreThreshold       float32 `mapstructure:"score_threshold"`
	} `mapstructure:"qdrant"`

	Embeddings struct {
		BaseURL          string `mapstructure:"base_url"`
		Model            string `mapstructure:"model"`
		TimeoutSeconds   int    `mapstructure:"timeout_seconds"`
		QueryInstruction string `mapstructure:"query_instruction"`
	} `mapstructure:"embeddings"`
}

// C holds the global configuration.
var config Config

// Get returns the configuration.
func GetConfig() *Config {
	return &config
}
