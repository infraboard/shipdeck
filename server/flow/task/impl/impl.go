package impl

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"sync"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TaskServiceImpl{
		QueueWaitSec:         3600,
		MaxQueuedPerEnv:      100,
		MaxQueuedPerPipeline: 20,
		WakeInflightMax:      8,
		TerminationGraceSec:  30,
		CancelSlackSec:       15,
	})
}

var _ task.Service = (*TaskServiceImpl)(nil)

type TaskServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	QueueWaitSec         int `json:"queue_wait_sec" toml:"queue_wait_sec" yaml:"queue_wait_sec"`
	MaxQueuedPerEnv      int `json:"max_queued_per_env" toml:"max_queued_per_env" yaml:"max_queued_per_env"`
	MaxQueuedPerPipeline int `json:"max_queued_per_pipeline" toml:"max_queued_per_pipeline" yaml:"max_queued_per_pipeline"`
	WakeInflightMax      int `json:"wake_inflight_max" toml:"wake_inflight_max" yaml:"wake_inflight_max"`
	TerminationGraceSec  int `json:"termination_grace_sec" toml:"termination_grace_sec" yaml:"termination_grace_sec"`
	CancelSlackSec       int `json:"cancel_slack_sec" toml:"cancel_slack_sec" yaml:"cancel_slack_sec"`

	wakeOnce sync.Once
	wakeSem  chan struct{}
}

func (i *TaskServiceImpl) Name() string {
	return task.APP_NAME
}

func (i *TaskServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if i.TerminationGraceSec <= 0 {
		i.TerminationGraceSec = task.DefaultTerminationGraceSec
	}
	if i.CancelSlackSec <= 0 {
		i.CancelSlackSec = task.DefaultCancelSlackSec
	}
	task.SetStateBlobStore(stateBlobStore{})
	if datasource.Get().AutoMigrate {
		err := datasource.DB().AutoMigrate(&task.Task{}, &task.TaskStateBlob{})
		if err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
		}
	}
	registerTaskCleanable()
	return nil
}
