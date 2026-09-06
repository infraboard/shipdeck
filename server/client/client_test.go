package client_test

import "github.com/infraboard/shipdeck/server/client"

var (
	// 初始化一个 ServerClient 对象
	c = client.NewServerClient("http://127.0.0.1:8080")
)
