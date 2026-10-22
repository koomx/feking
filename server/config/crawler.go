package config

type Crawler struct {
	Env             string `mapstructure:"env" json:"env" yaml:"env"`
	Region          string `mapstructure:"region" json:"region" yaml:"region"`
	DiscoveryAddr   string `mapstructure:"discovery-addr" json:"discovery-addr" yaml:"discovery-addr"`
	SchedulerApp    string `mapstructure:"scheduler-app" json:"scheduler-app" yaml:"scheduler-app"`
	MonitorApp      string `mapstructure:"monitor-app" json:"monitor-app" yaml:"monitor-app"`
	DownloaderApp   string `mapstructure:"downloader-app" json:"downloader-app" yaml:"downloader-app"`
	StartScheduler  bool   `mapstructure:"start-scheduler" json:"start-scheduler" yaml:"start-scheduler"`
	StartMonitor    bool   `mapstructure:"start-monitor" json:"start-monitor" yaml:"start-monitor"`
	StartDownloader bool   `mapstructure:"start-downloader" json:"start-downloader" yaml:"start-downloader"`
}
