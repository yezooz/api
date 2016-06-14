package helpers

import (
	"bitbucket.org/epicglue/common/config"
	"fmt"
	"github.com/Sirupsen/logrus"
	"github.com/Sirupsen/logrus/formatters/logstash"
	"github.com/rifflock/lfshook"
	"sync"
)

var loggers = make(map[string]*logrus.Logger)
var mutex = &sync.Mutex{}

func GetLogger(name string) *logrus.Logger {
	if loggers[name] != nil {
		return loggers[name]
	}

	var log = logrus.New()
	if config.LoadConfig().App.LogFormat == config.LOG_FORMAT_JSON {
		log.Formatter = new(logstash.LogstashFormatter)
	}

	if config.LoadConfig().App.LogLevel == "" {
		log.Level = logrus.InfoLevel
	} else {
		if config.LoadConfig().App.LogLevel == "debug" {
			log.Level = logrus.DebugLevel
		} else if config.LoadConfig().App.LogLevel == "info" {
			log.Level = logrus.InfoLevel
		} else if config.LoadConfig().App.LogLevel == "warning" {
			log.Level = logrus.WarnLevel
		} else if config.LoadConfig().App.LogLevel == "error" {
			log.Level = logrus.ErrorLevel
		} else if config.LoadConfig().App.LogLevel == "panic" {
			log.Level = logrus.PanicLevel
		}
	}

	log.Hooks.Add(lfshook.NewHook(lfshook.PathMap{
		logrus.DebugLevel: fmt.Sprintf("/var/log/epicglue/%s_debug.log", name),
		logrus.InfoLevel:  fmt.Sprintf("/var/log/epicglue/%s_info.log", name),
		logrus.WarnLevel:  fmt.Sprintf("/var/log/epicglue/%s_info.log", name),
		logrus.ErrorLevel: fmt.Sprintf("/var/log/epicglue/%s_error.log", name),
		logrus.FatalLevel: fmt.Sprintf("/var/log/epicglue/%s_error.log", name),
		logrus.PanicLevel: fmt.Sprintf("/var/log/epicglue/%s_error.log", name),
	}))

	mutex.Lock()

	loggers[name] = log
	mutex.Unlock()

	log.Debugf("Logger created (%s)", name)
	return loggers[name]
}
