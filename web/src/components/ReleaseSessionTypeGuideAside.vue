<template>
  <aside class="wizard-aside">
    <div class="preview-card page-panel">
      <template v-if="guide">
        <div class="preview-head">
          <div class="preview-title-row">
            <div class="preview-title">{{ typeLabel }}</div>
            <a-tag v-if="recommended" size="small" color="purple">推荐</a-tag>
          </div>
          <p class="preview-tagline">{{ guide.tagline }}</p>
        </div>

        <div v-if="guide.deploy_unit_spec" class="guide-block guide-block-highlight">
          <div class="guide-block-title">部署单元要求</div>
          <p v-if="guide.deploy_unit_spec.count_summary" class="guide-count">
            {{ guide.deploy_unit_spec.count_summary }}
          </p>
          <p v-if="guide.deploy_unit_spec.description" class="guide-text">
            {{ guide.deploy_unit_spec.description }}
          </p>
          <ul v-if="guide.deploy_unit_spec.roles?.length" class="guide-role-list">
            <li v-for="(role, i) in guide.deploy_unit_spec.roles" :key="`role-${i}`">
              <span class="guide-role-name">{{ role.name }}</span>
              <span class="guide-role-desc">{{ role.desc }}</span>
            </li>
          </ul>
          <p v-if="guide.deploy_unit_spec.lane_note" class="guide-lane-note">
            {{ guide.deploy_unit_spec.lane_note }}
          </p>
        </div>

        <div v-if="guide.when_to_use?.length" class="guide-block">
          <div class="guide-block-title">适用场景</div>
          <ul class="guide-list">
            <li v-for="(item, i) in guide.when_to_use" :key="`use-${i}`">{{ item }}</li>
          </ul>
        </div>

        <div v-if="guide.avoid_when?.length" class="guide-block">
          <div class="guide-block-title">不建议选用</div>
          <ul class="guide-list is-muted">
            <li v-for="(item, i) in guide.avoid_when" :key="`avoid-${i}`">{{ item }}</li>
          </ul>
        </div>

        <div v-if="guide.typical_flow?.length" class="guide-block">
          <div class="guide-block-title">典型流程</div>
          <ol class="guide-steps">
            <li v-for="(step, i) in guide.typical_flow" :key="`flow-${i}`">
              <span class="step-no">{{ i + 1 }}</span>
              <span>{{ step }}</span>
            </li>
          </ol>
        </div>

        <div v-if="guide.prerequisites" class="guide-block">
          <div class="guide-block-title">前置条件</div>
          <p class="guide-text">{{ guide.prerequisites }}</p>
        </div>

        <div class="guide-block">
          <div class="guide-block-title">说明</div>
          <p class="guide-text">{{ guide.summary }}</p>
        </div>

        <div v-if="guide.compare_with?.length" class="guide-block">
          <div class="guide-block-title">与相近方案对照</div>
          <div v-for="(c, i) in guide.compare_with" :key="`cmp-${i}`" class="compare-row">
            <div class="compare-name">{{ c.name }}</div>
            <div class="compare-note">{{ c.note }}</div>
          </div>
        </div>

        <div v-if="guide.industry_analog" class="guide-block">
          <div class="guide-block-title">行业对标</div>
          <p class="guide-text">{{ guide.industry_analog }}</p>
        </div>

        <slot name="after-guide" />
      </template>

      <template v-else>
        <div class="preview-head">
          <div class="preview-title">如何选择会话类型</div>
          <p class="preview-desc">
            五种类型的<strong>共同目标</strong>：在一次会话内完成<strong>对外服务</strong>版本升级；
            办结时新版本稳态承接流量，旧版本已缩容至 0 或停止。点击下方卡片可预览详情（需先选环境与服务后再创建）。
          </p>
        </div>

        <div class="guide-block guide-block-highlight">
          <div class="guide-block-title">按诉求快速选型</div>
          <ul class="guide-decision-list">
            <li v-for="row in decisionMatrix" :key="row.type">
              <span class="guide-decision-need">{{ row.need }}</span>
              <span class="guide-decision-arrow">→</span>
              <button
                type="button"
                class="guide-decision-type"
                :disabled="!scopeReady"
                @click="emitPick(row.type)"
              >
                {{ row.label }}
              </button>
            </li>
          </ul>
        </div>

        <div class="guide-block">
          <div class="guide-block-title">五种类型对照</div>
          <p v-if="!scopeReady" class="guide-text guide-text-muted">
            请先选择环境与服务；系统将结合已有部署单元标注「推荐」。
          </p>
          <div class="type-compare-list">
            <button
              v-for="item in typeGuideRows"
              :key="item.session_type"
              type="button"
              class="type-compare-card"
              :class="{
                'is-recommended': isTypeRecommended(item.session_type),
                'is-disabled': !scopeReady,
              }"
              :disabled="!scopeReady"
              @click="emitPick(item.session_type)"
            >
              <div class="type-compare-head">
                <span class="type-compare-label">{{ item.label }}</span>
                <a-tag v-if="isTypeRecommended(item.session_type)" size="small" color="purple">
                  推荐
                </a-tag>
              </div>
              <p v-if="item.tagline" class="type-compare-tagline">{{ item.tagline }}</p>
              <p v-if="item.countSummary" class="type-compare-units">{{ item.countSummary }}</p>
              <ul v-if="item.whenToUse.length" class="type-compare-use">
                <li v-for="(u, i) in item.whenToUse.slice(0, 2)" :key="i">{{ u }}</li>
              </ul>
            </button>
          </div>
        </div>

        <p class="guide-pre-release-note">
          <strong>预发槽</strong>（validation / pre_release）不是独立会话类型，属于可选部署单元。
          预发全量验证请用<strong>直发</strong>对准预发单元。白名单验证是发版会话里的<strong>灰度白名单验证阶段</strong>，不在这里单选；
          正式方式的「灰度」是<strong>灰度滚动</strong>（slot_rollout，A/B 对等双槽）。
        </p>
      </template>
    </div>
  </aside>
</template>

<script setup>
import { computed } from 'vue'
import {
  RELEASE_SESSION_TYPE_GUIDES,
  RELEASE_SESSION_TYPE_OPTIONS,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'

const props = defineProps({
  guide: { type: Object, default: null },
  sessionType: { type: String, default: '' },
  recommended: { type: Boolean, default: false },
  recommendedTypes: { type: Array, default: () => [] },
  scopeReady: { type: Boolean, default: false },
})

const emit = defineEmits(['pick'])

const typeLabel = computed(() => releaseSessionTypeLabel(props.sessionType))

// 顺序与文案以 catalog 为唯一来源（`disabled` 的「灰度白名单验证」是发布**阶段**，不是可选会话类型，故不列出）。
const typeGuideRows = computed(() =>
  RELEASE_SESSION_TYPE_OPTIONS.filter((opt) => !opt.disabled).map((opt) => {
    const st = opt.value
    const g = RELEASE_SESSION_TYPE_GUIDES.find((x) => x.session_type === st)
    return {
      session_type: st,
      label: opt.label || releaseSessionTypeLabel(st),
      tagline: g?.tagline || opt.description || opt.hint || '',
      countSummary: g?.deploy_unit_spec?.count_summary || '',
      whenToUse: g?.when_to_use || [],
    }
  }),
)

const decisionMatrix = computed(() => [
  { need: '单槽滚动、测试/热修/预发单元', type: 'direct', label: releaseSessionTypeLabel('direct') },
  { need: '人控每批实例个数（先 +N 验活，再 -N）', type: 'blue_green', label: releaseSessionTypeLabel('blue_green') },
  { need: '另一槽整版就绪后放量到 100%、再退旧槽', type: 'slot_rollout', label: releaseSessionTypeLabel('slot_rollout') },
  { need: '按流量权重渐进（5% → 100%）', type: 'canary', label: releaseSessionTypeLabel('canary') },
  { need: 'VM / 主机逐台替换', type: 'sequential', label: releaseSessionTypeLabel('sequential') },
])

const isTypeRecommended = (type) => props.recommendedTypes.includes(type)

const emitPick = (type) => {
  if (!props.scopeReady || !type) return
  emit('pick', type)
}
</script>

<style scoped>
.wizard-aside {
  position: sticky;
  top: 16px;
}

.preview-card {
  padding: 24px;
}

.preview-head {
  margin-bottom: 16px;
}

.preview-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.preview-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preview-tagline {
  margin: 8px 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.preview-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.guide-block-highlight {
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid rgb(var(--purple-2));
  border-radius: 0;
  background: var(--color-fill-1);
}

.guide-block-highlight .guide-block-title {
  color: rgb(var(--purple-6));
}

.guide-count {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--color-text-1);
}

.guide-role-list {
  margin: 8px 0 0;
  padding: 0;
  list-style: none;
}

.guide-role-list li {
  padding: 8px 0;
  border-top: 1px dashed var(--color-border-2);
  font-size: 12px;
  line-height: 1.55;
}

.guide-role-list li:first-child {
  border-top: none;
  padding-top: 0;
}

.guide-role-name {
  display: block;
  font-weight: 600;
  color: var(--color-text-1);
}

.guide-role-desc {
  display: block;
  margin-top: 2px;
  color: var(--color-text-3);
}

.guide-lane-note {
  margin: 10px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.guide-block:not(.guide-block-highlight) {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px dashed var(--color-border-2);
}

.guide-block-title {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.guide-text {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.guide-text-muted {
  color: var(--color-text-3);
  margin-bottom: 10px;
}

.guide-list {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.guide-list.is-muted {
  color: var(--color-text-3);
}

.guide-steps {
  margin: 0;
  padding: 0;
  list-style: none;
}

.guide-steps li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 6px 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.step-no {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--color-fill-3);
  color: var(--color-text-2);
  font-size: 11px;
  font-weight: 600;
  line-height: 18px;
  text-align: center;
}

.compare-row {
  padding: 8px 0;
  border-bottom: 1px solid var(--color-border-1);
}

.compare-row:last-child {
  border-bottom: none;
}

.compare-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-1);
}

.compare-note {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.guide-decision-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.guide-decision-list li {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 6px 0;
  font-size: 12px;
  line-height: 1.5;
}

.guide-decision-need {
  flex: 1;
  color: var(--color-text-2);
}

.guide-decision-arrow {
  flex-shrink: 0;
  color: var(--color-text-4);
}

.guide-decision-type {
  flex-shrink: 0;
  padding: 0;
  border: none;
  background: none;
  color: rgb(var(--purple-6));
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  text-align: right;
}

.guide-decision-type:disabled {
  color: var(--color-text-4);
  cursor: not-allowed;
}

.type-compare-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.type-compare-card {
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s;
}

.type-compare-card:hover:not(:disabled) {
  border-color: rgb(var(--purple-3));
  background: var(--color-fill-1);
}

.type-compare-card.is-recommended {
  border-color: rgb(var(--purple-4));
}

.type-compare-card.is-disabled {
  cursor: not-allowed;
  opacity: 0.72;
}

.type-compare-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.type-compare-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.type-compare-tagline {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.type-compare-units {
  margin: 6px 0 0;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--color-text-1);
}

.type-compare-use {
  margin: 8px 0 0;
  padding-left: 16px;
  font-size: 11px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.guide-pre-release-note {
  margin: 14px 0 0;
  padding: 12px 14px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--color-text-2);
  border: 1px dashed var(--color-border-2);
  background: var(--color-fill-1);
}
</style>
