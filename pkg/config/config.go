package config

import (
	"os"
	"reflect"
	"strings"

	"github.com/creasty/defaults"
	"github.com/spf13/viper"
)

type ConfigConfigurer func()

func automaticEnvConfigurerFunc() {
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
}

var AutomaticEnvConfigurer ConfigConfigurer = automaticEnvConfigurerFunc

func ReadConfig(config interface{}, name string, opts ...ConfigConfigurer) error {
	confPath := os.Getenv("CONFPATH")
	if confPath != "" {
		viper.SetConfigFile(confPath)
	} else {
		viper.SetConfigName("application.yaml")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./configs/" + name)
	}

	for _, opt := range opts {
		opt()
	}

	err := viper.ReadInConfig()
	if err != nil {
		return err
	}

	if precheckTypeForDefaults(config) {
		if err := defaults.Set(config); err != nil {
			return err
		}
	}

	return viper.Unmarshal(config)
}

func precheckTypeForDefaults(ptr interface{}) bool {
	if reflect.TypeOf(ptr).Kind() != reflect.Ptr {
		return false
	}

	v := reflect.ValueOf(ptr).Elem()
	t := v.Type()

	return t.Kind() == reflect.Struct
}
