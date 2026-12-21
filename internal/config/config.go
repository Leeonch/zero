// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

type HTTPConfig struct {
	rest.RestConf
	MySQL *MySQLConfig `json:",optional"`
}

type RPCConfig struct {
	Log          logx.LogConf
	GRPCListenOn string
	MySQL        *MySQLConfig `json:",optional"`
}

type MySQLConfig struct {
	Host          string
	Port          int `json:",default=3306,range=[1:65535]"`
	User          string
	Database      string
	TLSSkipVerify bool `json:",optional"`
}
