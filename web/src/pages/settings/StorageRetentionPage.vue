<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">数据保留</h1>
          <a-tag color="arcoblue" size="medium">系统</a-tag>
        </div>
        <p class="detail-hero-desc">
          按存储等级统一配置 Task / 流水线 / 事件 / 定时触发记录的保留天数；后台异步分批清理
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="purging" @click="handlePurge">立即清理</a-button>
        <a-button v-if="activeTab === 'config'" type="primary" :loading="saving" @click="handleSave">
          保存
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel detail-tabs-card">
        <a-tabs v-model:active-key="activeTab" type="line">
          <a-tab-pane key="config" title="保留策略">
            <a-spin :loading="loading">
              <a-form :model="form" layout="vertical" class="retention-form">
                <a-divider orientation="left">各等级保留天数</a-divider>
                <a-row :gutter="16">
                  <a-col :span="12">
                    <a-form-item label="Low" extra="-1 表示不按时间清理">
                      <a-input-number v-model="form.low.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="Medium">
                      <a-input-number v-model="form.medium.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="High">
                      <a-input-number v-model="form.high.retention_days" :min="-1" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="Permanent" extra="固定为 -1（永不按时间清理）">
                      <a-input-number
                        v-model="form.permanent.retention_days"
                        :min="-1"
                        disabled
                        style="width: 100%"
                      />
                    </a-form-item>
                  </a-col>
                </a-row>
                <a-divider orientation="left">清理任务</a-divider>
                <a-row :gutter="16">
                  <a-col :span="12">
                    <a-form-item label="清理 Cron">
                      <a-input v-model="form.purge_cron" placeholder="@every 6h" allow-clear />
                    </a-form-item>
                  </a-col>
                  <a-col :span="12">
                    <a-form-item label="单批上限">
                      <a-input-number v-model="form.purge_batch" :min="100" :max="50000" style="width: 100%" />
                    </a-form-item>
                  </a-col>
                </a-row>
                <p class="hint">
                  任务执行时可选择存储等级；Permanent 与有字段变更的审计事件不会被本策略删除。每次定时或手动清理都会写入「清理记录」。
                </p>
              </a-form>
            </a-spin>
          </a-tab-pane>

          <a-tab-pane key="events" title="清理记录">
            <div class="detail-tab-panel">
              <p class="hint events-hint">
                展示定时 / 手动触发的清理执行结果；无删除也会记一条，便于确认任务是否跑过。
              </p>
              <OperationLogPanel
                ref="eventsPanelRef"
                resource-kind="storage_retention"
                :show-toolbar="true"
                :page-size="20"
              />
            </div>
          </a-tab-pane>
        </a-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { defaultRetentionForm } from '@/utils/storagegrade'

const loading = ref(false)
const saving = ref(false)
const purging = ref(false)
const activeTab = ref('config')
const form = ref(defaultRetentionForm())
const eventsPanelRef = ref(null)

const load = async () => {
  try {
    loading.value = true
    const cfg = await API.mcenter.GetStorageRetention()
    form.value = {
      ...defaultRetentionForm(),
      ...cfg,
      low: { ...defaultRetentionForm().low, ...(cfg?.low || {}) },
      medium: { ...defaultRetentionForm().medium, ...(cfg?.medium || {}) },
      high: { ...defaultRetentionForm().high, ...(cfg?.high || {}) },
      permanent: { retention_days: -1 },
    }
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  try {
    saving.value = true
    const payload = {
      ...form.value,
      permanent: { retention_days: -1 },
    }
    await API.mcenter.UpdateStorageRetention(payload)
    Message.success('已保存')
    await load()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const handlePurge = async () => {
  try {
    purging.value = true
    const res = await API.mcenter.RunStoragePurge()
    const n = Number(res?.total_deleted || 0)
    Message.success(n > 0 ? `清理完成，共删除 ${n} 条` : '清理已执行，本轮无删除')
    activeTab.value = 'events'
    eventsPanelRef.value?.reload?.()
  } catch (e) {
    Message.error(e?.message || '清理失败')
  } finally {
    purging.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.hint {
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.6;
  margin: 0;
}

.events-hint {
  margin-bottom: 12px;
}

.detail-tab-panel {
  padding-top: 4px;
}

.detail-hero-actions {
  display: flex;
  gap: 8px;
}
</style>
