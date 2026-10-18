package config

type DingDing struct {
	Url    string `mapstructure:"url" json:"url" yaml:"url"`
	Token  string `mapstructure:"token" json:"token" yaml:"token"`
	Secret string `mapstructure:"secret" json:"secret" yaml:"secret"`
}
