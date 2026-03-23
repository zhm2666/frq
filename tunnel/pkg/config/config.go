package config

import (
	"github.com/spf13/viper"
	"log"
)

type Config struct {
	Http struct {
		IP   string
		Port int
		Mode string
	}
	DependOnServices struct {
		User struct {
			Address string
		}
	} `mapstructure:"dependOnServices"`
	Mysql struct {
		DSN         string
		MaxLifeTime int
		MaxOpenConn int
		MaxIdleConn int
	}
	Redis struct {
		Host string
		Port int
		Pwd  string `mapstructure:"pwd"`
	}
	Log struct {
		Level   string
		LogPath string `mapstructure:"logPath"`
	} `mapstructure:"log"`
	TunnelServer struct {
		IP         string
		MinPort    int
		MaxPort    int
		Image      string
		AppName    string
		Network    string
		ConfigName string
		Replicas   uint64
	}
	ServerResource struct {
		Limit struct {
			CPU    int64
			Memory int64
		}
		Reservation struct {
			CPU    int64
			Memory int64
		}
	}
	TunnelClient struct {
		AppName    string
		Image      string
		ConfigName string
		RootDomain string
	}
	DockerRegistry struct {
		UserName   string
		Password   string
		ServerAddr string
	}
	AliYunDomain struct {
		AccessKeyID     string
		AccessKeySecret string
		RootDomain      string
		Endpoint        string
	}
	NginxGateway struct {
		Image      string
		AppName    string
		ConfigPath string
		Port       uint32
	}
}

var conf *Config

func InitConfig(filePath string, typ ...string) {
	v := viper.New()
	v.SetConfigFile(filePath)
	if len(typ) > 0 {
		v.SetConfigType(typ[0])
	}
	err := v.ReadInConfig()
	if err != nil {
		log.Fatal(err)
	}
	conf = &Config{}
	err = v.Unmarshal(conf)
	if err != nil {
		log.Fatal(err)
	}

}

func GetConfig() *Config {
	return conf
}
