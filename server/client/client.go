package client

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"resty.dev/v3"
)

// NewServerClient 创建一个 ServerClient 对象
func NewServerClient(url string) *ServerClient {
	return &ServerClient{
		client: resty.New().
			SetTimeout(10*time.Second).
			SetDebug(true).
			SetGenerateCurlCmd(true).
			// body 的 Content-Type 是 application/json
			SetHeader("Content-Type", "application/json").
			SetBaseURL(url).
			AddRequestMiddleware(func(c *resty.Client, r *resty.Request) error {
				fmt.Println("BeforeRequest")
				return nil
			}).
			AddResponseMiddleware(func(c *resty.Client, r *resty.Response) error {
				// 响应拦截器, 处理自定义异常
				if r.IsError() {
					e := &exception.ApiException{}
					if err := json.Unmarshal(r.Bytes(), e); err != nil {
						return err
					}
					return e
				}
				return nil
			}),
	}
}

type ServerClient struct {
	// 基础的 resty 客户端
	client *resty.Client
}
