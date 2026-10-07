package impl

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

func init() {
	ioc.Controller().Registry(&SystemComponentServiceImpl{})
}

// SystemComponentServiceImpl 目前只承担两件事：把安装记录表纳入迁移、作为组件域的 ioc 锚点。
// 组件安装的编排逻辑是纯函数式入口（见 install.go），等接入 API/UI 时再在这里补 Service 方法。
type SystemComponentServiceImpl struct {
	ioc.ObjectImpl
	// DriftInspectInterval 版本落后巡检周期；空则读 env SYSTEM_COMPONENT_DRIFT_INTERVAL，
	// 默认 1h；0/off 关闭。
	//
	// 为什么要主动巡检：漂移原本只在"安装记录列表"里可见 —— 得有人主动去看才发现
	// "平台升级了、网关上还是旧插件"。巡检把它变成平台自己会上报的事件。
	DriftInspectInterval string `json:"drift_inspect_interval" toml:"drift_inspect_interval" yaml:"drift_inspect_interval" env:"SYSTEM_COMPONENT_DRIFT_INTERVAL" description:"版本落后巡检周期，如 30m；0 关闭"`
	// NotifyWebhook 告警推送地址；空则不推送。
	//
	// 为什么需要：漂移/安装失败会被"记录成事件"，但事件不会自己找人 ——
	// 没有推送，等于"发现问题但没人知道"，与没发现差不多。
	NotifyWebhook string `json:"notify_webhook" toml:"notify_webhook" yaml:"notify_webhook" env:"SYSTEM_COMPONENT_NOTIFY_WEBHOOK" description:"告警 webhook 地址"`
	// NotifyToken 可选的鉴权串（同时以 Bearer 与 X-ShipDeck-Token 发出，接收端任选）。
	NotifyToken string `json:"notify_token" toml:"notify_token" yaml:"notify_token" env:"SYSTEM_COMPONENT_NOTIFY_TOKEN" description:"告警 webhook 鉴权串"`
	log         *zerolog.Logger
}

func (i *SystemComponentServiceImpl) Name() string { return systemcomponent.APP_NAME }

func (i *SystemComponentServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&systemcomponent.InstallRecord{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	portForwards.setLogger(i.log)

	// 显式兜底读取环境变量。
	//
	// 为什么不用框架的 env 标签就够：本模块的控制器对象**读不到 env 标签**
	// （对照组 secret 模块同样注册方式却能读到；已排除变量名、toml 节、结构体形态）。
	// 与其让"配了不生效"继续静默，这里显式接线，并把**生效值**打出来 ——
	// 配置没生效必须一眼可见，而不是靠行为反推（这条是上一轮踩坑的教训）。
	i.resolveConfigFromEnv()
	i.log.Info().
		Str("drift_interval", i.effectiveDriftInterval()).
		Bool("notify_enabled", i.NotifyWebhook != "").
		Str("notify_webhook", i.NotifyWebhook).
		Msg("system component effective config")

	setupNotifications(i.NotifyWebhook, i.NotifyToken)
	// 进程重启后隧道必然失效，而设施上登记的本地地址仍在 —— 启动时对账重建，
	// 避免"地址在、连不通"的静默状态。
	go func() {
		time.Sleep(15 * time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := portForwards.Reconcile(ctx); err != nil {
			i.log.Warn().Err(err).Msg("port-forward reconcile finished with errors")
		}
	}()
	i.startHealthReconciler()
	i.startDriftInspector()
	return nil
}

// resolveConfigFromEnv 显式从环境变量补全配置（仅在字段为空时）。
//
// 背景：本模块的控制器对象读不到 `env` 标签（同注册方式的 secret 模块可以），
// 根因尚未定位。这里显式接线，保证运维能调参、且"配了不生效"不会再静默发生。
// 字段值优先（配置文件/程序化设置），env 只做兜底。
func (i *SystemComponentServiceImpl) resolveConfigFromEnv() {
	// **env 优先**（与通行约定一致）。
	//
	// 为什么不能沿用框架的行为：mcube 装载顺序是「先 env、后配置文件」，
	// 于是**配置文件会覆盖环境变量** —— 运维改了环境变量却不生效，
	// 正是本模块刚才"配了没反应"的真实原因。这里显式把优先级摆正。
	pick := func(cur, envKey string) string {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			return v
		}
		return strings.TrimSpace(cur)
	}
	i.DriftInspectInterval = pick(i.DriftInspectInterval, "SYSTEM_COMPONENT_DRIFT_INTERVAL")
	i.NotifyWebhook = pick(i.NotifyWebhook, "SYSTEM_COMPONENT_NOTIFY_WEBHOOK")
	i.NotifyToken = pick(i.NotifyToken, "SYSTEM_COMPONENT_NOTIFY_TOKEN")
}

// effectiveDriftInterval 生效的巡检周期（用于启动日志自证）。
func (i *SystemComponentServiceImpl) effectiveDriftInterval() string {
	if strings.TrimSpace(i.DriftInspectInterval) == "" {
		return "1h(default)"
	}
	return i.DriftInspectInterval
}
