package connect

import (
	"github.com/infraboard/mcube/v2/ioc"
)

const (
	APP_NAME = "agent_connect"
)

func Get() *Client {
	return ioc.Config().Get(APP_NAME).(*Client)
}
