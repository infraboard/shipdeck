package job

import (
	"fmt"
	"strings"
)

const (
	// 文本
	PARAM_VALUE_TYPE_TEXT PARAM_VALUE_TYPE = "text"
	// 布尔值, 只能是ture或者false
	PARAM_VALUE_TYPE_BOOLEAN PARAM_VALUE_TYPE = "boolean"
	// 枚举
	PARAM_VALUE_TYPE_ENUM PARAM_VALUE_TYPE = "enum"
	// JSON对象
	PARAM_VALUE_TYPE_JSON PARAM_VALUE_TYPE = "json"
	// 密钥
	PARAM_VALUE_TYPE_SECRET PARAM_VALUE_TYPE = "secret"
)

type PARAM_VALUE_TYPE string

const (
	// draft 草案, 未发布状态, 允许编辑
	STATUS_DRAFT STATUS = "draft"
	// published 已发布, 已发布的 job 不允许修改
	STATUS_PUBLISHED STATUS = "published"
	// deprecated 已废弃, 已废弃的 Job 不允许再被使用
	STATUS_DEPRECATED STATUS = "deprecated"
)

// STATUS Job 生命周期状态
type STATUS string

// PURPOSE Job 用途场景（便于选用与筛选）
type PURPOSE string

const (
	// PURPOSE_GENERAL 通用：未限定具体场景
	PURPOSE_GENERAL PURPOSE = "general"
	// PURPOSE_PIPELINE 流水线步骤 Job
	PURPOSE_PIPELINE PURPOSE = "pipeline"
	// PURPOSE_BLUEPRINT 蓝图场景 Job
	PURPOSE_BLUEPRINT PURPOSE = "blueprint"
	// PURPOSE_SECRET_ROTATION 密钥轮转 Job
	PURPOSE_SECRET_ROTATION PURPOSE = "secret_rotation"
	// PURPOSE_CRON 定时调度 Job
	PURPOSE_CRON PURPOSE = "cron"
)

// NormalizePurpose 空值归一为 general。
func NormalizePurpose(v PURPOSE) PURPOSE {
	switch PURPOSE(strings.ToLower(strings.TrimSpace(string(v)))) {
	case "", PURPOSE_GENERAL:
		return PURPOSE_GENERAL
	case PURPOSE_PIPELINE:
		return PURPOSE_PIPELINE
	case PURPOSE_BLUEPRINT:
		return PURPOSE_BLUEPRINT
	case PURPOSE_SECRET_ROTATION:
		return PURPOSE_SECRET_ROTATION
	case PURPOSE_CRON:
		return PURPOSE_CRON
	default:
		return PURPOSE(strings.ToLower(strings.TrimSpace(string(v))))
	}
}

func (p PURPOSE) Validate() error {
	switch NormalizePurpose(p) {
	case PURPOSE_GENERAL, PURPOSE_PIPELINE, PURPOSE_BLUEPRINT, PURPOSE_SECRET_ROTATION, PURPOSE_CRON:
		return nil
	default:
		return fmt.Errorf("purpose 无效: %s", p)
	}
}

// CATEGORY 插件市场一级能力分类（平台固定，货架主轴）
type CATEGORY string

const (
	CATEGORY_SOURCE   CATEGORY = "source"
	CATEGORY_ARTIFACT CATEGORY = "artifact"
	CATEGORY_BUILD    CATEGORY = "build"
	CATEGORY_TEST     CATEGORY = "test"
	CATEGORY_SECURITY CATEGORY = "security"
	CATEGORY_DEPLOY   CATEGORY = "deploy"
	CATEGORY_NOTIFY   CATEGORY = "notify"
	CATEGORY_OPS      CATEGORY = "ops"
	CATEGORY_UTILITY  CATEGORY = "utility"
	CATEGORY_OTHER    CATEGORY = "other"
)

// NormalizeCategory 空值归一为 utility。
func NormalizeCategory(v CATEGORY) CATEGORY {
	switch CATEGORY(strings.ToLower(strings.TrimSpace(string(v)))) {
	case "", CATEGORY_UTILITY:
		return CATEGORY_UTILITY
	case CATEGORY_SOURCE:
		return CATEGORY_SOURCE
	case CATEGORY_ARTIFACT:
		return CATEGORY_ARTIFACT
	case CATEGORY_BUILD:
		return CATEGORY_BUILD
	case CATEGORY_TEST:
		return CATEGORY_TEST
	case CATEGORY_SECURITY:
		return CATEGORY_SECURITY
	case CATEGORY_DEPLOY:
		return CATEGORY_DEPLOY
	case CATEGORY_NOTIFY:
		return CATEGORY_NOTIFY
	case CATEGORY_OPS:
		return CATEGORY_OPS
	case CATEGORY_OTHER:
		return CATEGORY_OTHER
	default:
		return CATEGORY(strings.ToLower(strings.TrimSpace(string(v))))
	}
}

func (c CATEGORY) Validate() error {
	switch NormalizeCategory(c) {
	case CATEGORY_SOURCE, CATEGORY_ARTIFACT, CATEGORY_BUILD, CATEGORY_TEST, CATEGORY_SECURITY,
		CATEGORY_DEPLOY, CATEGORY_NOTIFY, CATEGORY_OPS, CATEGORY_UTILITY, CATEGORY_OTHER:
		return nil
	default:
		return fmt.Errorf("category 无效: %s", c)
	}
}

// NormalizeSubcategory 二级分类：可选；仅裁剪空白（允许自定义，不必在 catalog 内）。
func NormalizeSubcategory(v string) string {
	return strings.TrimSpace(v)
}
