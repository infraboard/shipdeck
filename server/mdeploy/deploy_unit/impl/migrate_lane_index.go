package impl

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"gorm.io/gorm"
)

const laneSlotIndexName = "idx_du_lane_slot"

// ensureLaneSlotUniqueIndex 泳道内 slot_role 唯一（lane_id 非空时）；应用层 assertLaneSlotAvailable 的补充。
func ensureLaneSlotUniqueIndex(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if db.Migrator().HasIndex(&deployunit.DeployUnit{}, laneSlotIndexName) {
		return nil
	}
	switch db.Dialector.Name() {
	case "postgres":
		return db.Exec(`
CREATE UNIQUE INDEX idx_du_lane_slot ON mdeploy_deploy_units
  (namespace, service_id, environment_id, lane_id, slot_role)
  WHERE lane_id <> ''`).Error
	case "sqlite":
		return db.Exec(`
CREATE UNIQUE INDEX IF NOT EXISTS idx_du_lane_slot ON mdeploy_deploy_units
  (namespace, service_id, environment_id, lane_id, slot_role)
  WHERE lane_id != ''`).Error
	default:
		// MySQL 等不支持部分唯一索引时，依赖应用层校验
		return nil
	}
}
