<template>
  <div class="detail-hero-page page-container">
    <section class="detail-hero">
      <a-button type="text" class="detail-hero-back" @click="goBack">
        <template #icon><icon-left /></template>
      </a-button>
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">选择部署方式</h1>
          <a-tag color="arcoblue" size="medium">新建</a-tag>
        </div>
        <p class="detail-hero-desc">
          先选择运行平台；进入后再选发布会话类型，系统会按类型一次创建所需部署单元。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goBack">取消</a-button>
      </div>
    </section>

    <div class="detail-body">
      <div class="form-card page-panel">
        <div class="type-grid">
          <button
            v-for="item in CREATE_TYPES"
            :key="item.id"
            type="button"
            class="type-card"
            :class="{ 'is-disabled': item.disabled }"
            :disabled="item.disabled"
            @click="goType(item)"
          >
            <div class="type-card-icon" :style="{ color: item.color }">
              <component :is="item.icon" />
            </div>
            <div class="type-card-body">
              <div class="type-card-head">
                <span class="type-card-title">{{ item.title }}</span>
                <a-tag v-if="item.badge" size="small" :color="item.badgeColor || 'arcoblue'">
                  {{ item.badge }}
                </a-tag>
                <a-tag v-if="item.disabled" size="small" color="gray">即将支持</a-tag>
              </div>
              <p class="type-card-desc">{{ item.description }}</p>
              <ul class="type-card-points">
                <li v-for="(h, idx) in item.highlights || item.points" :key="idx">{{ h }}</li>
              </ul>
            </div>
            <icon-right class="type-card-arrow" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRoute, useRouter } from 'vue-router'
import {
  IconCloud,
  IconCode,
  IconCommon,
  IconLeft,
  IconRight,
  IconStorage,
} from '@arco-design/web-vue/es/icon'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  DEPLOY_UNIT_CREATE_TYPES,
  getDeployUnitCreateGuide,
} from '@/utils/deployUnit'

const router = useRouter()
const route = useRoute()
const { goBack } = useFootprintBack({ name: 'DeployManage' })

const ICON_MAP = {
  k8s: IconCommon,
  vm: IconStorage,
  lambda: IconCode,
  'aws-stack': IconCloud,
}

const CREATE_TYPES = DEPLOY_UNIT_CREATE_TYPES.map((item) => ({
  ...item,
  icon: ICON_MAP[item.id] || IconCommon,
  highlights: item.highlights || getDeployUnitCreateGuide(item.id)?.highlights || item.points,
}))

const goType = (item) => {
  if (item.disabled || !item.routeName) return
  const q = {}
  for (const k of ['app_id', 'service_id', 'environment_id', 'session_type', 'lane_id', 'slot_role', 'release_shape', 'capacity_class']) {
    const v = String(route.query[k] || '').trim()
    if (v) q[k] = v
  }
  router.push({ name: item.routeName, query: Object.keys(q).length ? q : undefined })
}
</script>

<style scoped>
.type-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.type-card {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  width: 100%;
  margin: 0;
  padding: 20px 18px;
  text-align: left;
  cursor: pointer;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  transition:
    border-color 0.15s ease,
    background 0.15s ease;
}

.type-card:hover:not(.is-disabled) {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.03);
}

.type-card:hover:not(.is-disabled) .type-card-arrow {
  color: rgb(var(--primary-6));
}

.type-card:focus-visible:not(.is-disabled) {
  outline: none;
  border-color: rgb(var(--primary-6));
  box-shadow: 0 0 0 2px rgba(var(--primary-6), 0.14);
}

.type-card.is-disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.type-card-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  background: rgba(var(--primary-6), 0.06);
  border: 1px solid rgba(var(--primary-6), 0.14);
  font-size: 22px;
}

.type-card-body {
  flex: 1;
  min-width: 0;
}

.type-card-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 6px;
}

.type-card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.type-card-desc {
  margin: 0 0 8px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}

.type-card-points {
  margin: 0;
  padding-left: 16px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.55;
}

.type-card-arrow {
  flex-shrink: 0;
  margin-top: 12px;
  color: var(--color-text-3);
  font-size: 16px;
}

@media (max-width: 900px) {
  .type-grid {
    grid-template-columns: 1fr;
  }
}
</style>
