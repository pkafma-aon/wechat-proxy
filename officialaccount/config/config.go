package config

import (
	"github.com/silenceper/wechat/v2/cache"
)

// Config .config for 微信公众号
type Config struct {
	AppID          string `json:"app_id"`           // appid
	AppSecret      string `json:"app_secret"`       // appsecret
	Token          string `json:"token"`            // token
	EncodingAESKey string `json:"encoding_aes_key"` // EncodingAESKey
	Cache          cache.Cache
	UseStableAK    bool   // use the stable access_token
	Proxy          *Proxy `json:"proxy"`
}

type Proxy struct {
	Host     string `json:"host"`
	Port     int64  `json:"port"`
	UserName string `json:"username"`
	Password string `json:"password"`
}
