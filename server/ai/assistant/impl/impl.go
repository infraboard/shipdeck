package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&AssistantServiceImpl{})
}

var _ assistant.Service = (*AssistantServiceImpl)(nil)

type AssistantServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *AssistantServiceImpl) Name() string {
	return assistant.APP_NAME
}

func (i *AssistantServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}
