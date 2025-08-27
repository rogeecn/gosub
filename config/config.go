package config

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/rogeecn/gosub/service/subscriber"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var C *config

type config struct {
	LogLevel string
	Host     string
	Port     uint

	Subscribers []subscriber.Subscriber
}

func (c *config) Listen() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c *config) setLogLevel() {
	lvl, err := log.ParseLevel(C.LogLevel)
	if err != nil {
		log.Warnf("Invalid log level %s, default to info", C.LogLevel)
		lvl = log.InfoLevel
	}
	log.SetLevel(lvl)
}

func Load(configFile string) error {
	viper.SetConfigType("toml")
	viper.SetConfigFile(configFile)

	// try find config file in . /etc /usr/local/etc
	viper.AddConfigPath(".")
	viper.AddConfigPath("/etc")
	viper.AddConfigPath("/usr/local/etc")

	// read config file with viper, and watch change
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %s", err)
	}

	if err := viper.Unmarshal(&C); err != nil {
		log.Errorf("Failed to unmarshal config: %s", err)
	}
	C.setLogLevel()

	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		log.Infof("Config file changed: %s", e.Name)
		if err := viper.Unmarshal(&C); err != nil {
			logrus.Errorf("Failed to unmarshal config: %s", err)
		}

		C.setLogLevel()
	})
	return nil
}
