-- 事件表「标签拆列」回填脚本
--
-- 背景：devops_pipeline_events 上有一批**只写在 label JSON 里、却被当作查询条件**的键
-- （actor_kind / operator / credential_kind / via / blueprint_id / pipeline_task_id /
--   task_id / template_id / resource_id）。过滤它们只能生成
--   JSON_UNQUOTE(JSON_EXTRACT(label,'$.key')) = ?
-- 用不了索引，78 万行表上要全表扫描 + 逐行 JSON 提取（实测 9 秒，命中仅 2 行）。
--
-- 修复：把这些键提升为同名列并各建 (列, time) 复合索引（与表上既有的
-- idx_event_*_time 约定一致）。新写入由 SyncIndexedLabels 自动同步。
--
-- 本脚本负责**回填历史数据** —— 不回填，历史记录会因为新列是空值而被过滤条件漏掉。
--
-- 用法（幂等，可重复执行）：
--   mysql -uroot -p123456 go20 < server/scripts/backfill_event_label_columns.sql
--
-- 说明：
--  * 单条 UPDATE 一次扫描完成所有列的赋值（避免 9 次全表扫描）。
--  * 只更新"该列还是空、但 label 里有对应键"的行，重复执行不会做无谓写入。
--  * 截断长度 64 与 indexedLabelIDLen / 查询侧 ClipIndexedID 保持一致。

UPDATE devops_pipeline_events
SET
  actor_kind      = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.actor_kind')), ''), 64),
  operator        = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.operator')), ''), 64),
  credential_kind = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.credential_kind')), ''), 64),
  via             = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.via')), ''), 64),
  blueprint_id    = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.blueprint_id')), ''), 64),
  pipeline_task_id= LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.pipeline_task_id')), ''), 64),
  task_id         = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.task_id')), ''), 64),
  template_id     = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.template_id')), ''), 64),
  resource_id     = LEFT(COALESCE(JSON_UNQUOTE(JSON_EXTRACT(label, '$.resource_id')), ''), 64)
WHERE label IS NOT NULL
  AND JSON_TYPE(label) = 'OBJECT'
  AND (
       (actor_kind       = '' AND JSON_EXTRACT(label, '$.actor_kind')       IS NOT NULL)
    OR (operator         = '' AND JSON_EXTRACT(label, '$.operator')         IS NOT NULL)
    OR (credential_kind  = '' AND JSON_EXTRACT(label, '$.credential_kind')  IS NOT NULL)
    OR (via              = '' AND JSON_EXTRACT(label, '$.via')              IS NOT NULL)
    OR (blueprint_id     = '' AND JSON_EXTRACT(label, '$.blueprint_id')     IS NOT NULL)
    OR (pipeline_task_id = '' AND JSON_EXTRACT(label, '$.pipeline_task_id') IS NOT NULL)
    OR (task_id          = '' AND JSON_EXTRACT(label, '$.task_id')          IS NOT NULL)
    OR (template_id      = '' AND JSON_EXTRACT(label, '$.template_id')      IS NOT NULL)
    OR (resource_id      = '' AND JSON_EXTRACT(label, '$.resource_id')      IS NOT NULL)
  );
