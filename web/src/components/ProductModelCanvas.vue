<template>
  <section class="product-model page-panel" aria-label="产品核心模型说明">
    <div class="pm-head">
      <div>
        <h2 class="pm-title">产品核心模型</h2>
        <p class="pm-desc">
          一条主线贯穿软件生命周期：<strong>先立项建上下文</strong> → <strong>再研发交付制品</strong> →
          <strong>最后运维部署上线</strong>。人和 AI 走同一套权限：谁能看、谁能改、改了能查。
        </p>
      </div>
      <div class="pm-legend">
        <span class="pm-legend-item"><i class="dot is-project" />项目</span>
        <span class="pm-legend-item"><i class="dot is-delivery" />交付</span>
        <span class="pm-legend-item"><i class="dot is-ops" />维护</span>
      </div>
    </div>

    <div
      class="pm-flow-orbit"
      role="list"
      aria-label="产品生命周期主线"
      @mouseleave="activeKey = ''"
    >
      <template v-for="(step, index) in flowSteps" :key="step.key">
        <button
          type="button"
          class="pm-orbit-node"
          :class="[
            `is-${step.key}`,
            {
              'is-lit': highlightKey === step.key,
              'is-passed': highlightIndex > index,
            },
          ]"
          :style="{ '--step-color': step.color, '--step-bg': step.bg }"
          role="listitem"
          @mouseenter="activeKey = step.key"
          @focus="activeKey = step.key"
          @blur="activeKey = ''"
        >
          <div class="pm-orbit-visual">
            <span class="pm-orbit-orbit" aria-hidden="true" />
            <span class="pm-orbit-orbit pm-orbit-orbit--reverse" aria-hidden="true" />
            <span class="pm-orbit-core">
              <component :is="step.icon" class="pm-orbit-icon" />
            </span>
            <span class="pm-orbit-no" :style="{ background: step.color }">
              {{ String(index + 1).padStart(2, '0') }}
            </span>
          </div>
          <div class="pm-orbit-label">
            <strong class="pm-orbit-title">{{ step.title }}</strong>
            <span class="pm-orbit-phase">{{ step.phase }}</span>
            <span class="pm-orbit-desc">{{ step.desc }}</span>
          </div>
        </button>

        <div
          v-if="index < flowSteps.length - 1"
          class="pm-orbit-bridge"
          :class="[
            `is-after-${step.key}`,
            { 'is-flowing': bridgeFlowing(index), 'is-done': highlightIndex > index },
          ]"
          aria-hidden="true"
        >
          <span class="pm-bridge-track">
            <span class="pm-bridge-fill" />
            <span class="pm-bridge-packet" />
          </span>
        </div>
      </template>
    </div>

    <div class="pm-stages">
      <article
        v-for="(stage, index) in stages"
        :key="stage.key"
        class="pm-stage"
        :class="[`is-${stage.key}`, { 'is-active': highlightKey === stage.key }]"
        @mouseenter="activeKey = stage.key"
        @mouseleave="activeKey = ''"
        @focusin="activeKey = stage.key"
        @focusout="activeKey = ''"
      >
        <div class="pm-stage-index">{{ String(index + 1).padStart(2, '0') }}</div>
        <div class="pm-stage-head">
          <div class="pm-stage-icon" :style="{ color: stage.color, background: stage.bg }">
            <component :is="stage.icon" />
          </div>
          <div>
            <h3 class="pm-stage-title">{{ stage.title }}</h3>
            <p class="pm-stage-tagline">{{ stage.tagline }}</p>
          </div>
        </div>

        <p class="pm-stage-summary">{{ stage.summary }}</p>

        <div class="pm-modules">
          <div
            v-for="mod in stage.modules"
            :key="mod.key"
            class="pm-module"
          >
            <div class="pm-module-head">
              <span class="pm-module-name">{{ mod.name }}</span>
              <a-tag size="small" :color="stage.tagColor">{{ mod.badge }}</a-tag>
            </div>
            <p class="pm-module-desc">{{ mod.desc }}</p>
            <div class="pm-module-items">
              <button
                v-for="item in mod.items"
                :key="item.title"
                type="button"
                class="pm-item-btn"
                @click="emitNavigate(item)"
              >
                <component :is="item.icon" class="pm-item-icon" />
                <span class="pm-item-text">
                  <span class="pm-item-title">{{ item.title }}</span>
                  <span class="pm-item-hint">{{ item.hint }}</span>
                </span>
                <IconRight class="pm-item-arrow" />
              </button>
            </div>
          </div>
        </div>

        <div v-if="index < stages.length - 1" class="pm-stage-arrow" aria-hidden="true">
          <svg viewBox="0 0 48 24" class="pm-arrow-svg">
            <path d="M2 12 H38 M32 6 L40 12 L32 18" fill="none" stroke="currentColor" stroke-width="2" />
          </svg>
        </div>
      </article>
    </div>

    <div class="pm-foot">
      <div class="pm-foot-card">
        <span class="pm-foot-label">价值闭环</span>
        <p class="pm-foot-text">
          项目空间划定「谁在做、在哪个空间」；资产中心沉淀环境与资源底座；研发交付产出可部署制品；
          运维部署把制品稳定跑在生产。AI 用项目钥匙去查、按授权去改，不另开一套权限。
        </p>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  IconApps,
  IconBranch,
  IconCloud,
  IconCode,
  IconDashboard,
  IconFolder,
  IconLayers,
  IconLocation,
  IconNotification,
  IconRight,
  IconRobot,
  IconSafe,
  IconSearch,
  IconSend,
  IconStorage,
  IconTags,
  IconThunderbolt,
} from '@arco-design/web-vue/es/icon'

const emit = defineEmits(['navigate'])

const flowSteps = [
  {
    key: 'project',
    title: '项目',
    phase: '建立上下文',
    desc: '空间 · 环境 · 资源',
    color: 'rgb(var(--primary-6))',
    bg: 'rgb(var(--primary-1))',
    icon: IconFolder,
  },
  {
    key: 'delivery',
    title: '交付',
    phase: '构建与发布',
    desc: '制品 · 流水线 · 任务',
    color: '#0d9488',
    bg: 'rgba(13, 148, 136, 0.12)',
    icon: IconSend,
  },
  {
    key: 'ops',
    title: '维护',
    phase: '运行与演进',
    desc: '部署 · 配置 · 观测',
    color: '#ea580c',
    bg: 'rgba(234, 88, 12, 0.12)',
    icon: IconCloud,
  },
]

const activeKey = ref('')
const flowPhase = ref(0)
let flowTimer = null

const highlightKey = computed(() => {
  if (activeKey.value) return activeKey.value
  return flowSteps[flowPhase.value]?.key || ''
})

const highlightIndex = computed(() =>
  flowSteps.findIndex((step) => step.key === highlightKey.value),
)

const bridgeFlowing = (index) => {
  if (activeKey.value) {
    const idx = flowSteps.findIndex((step) => step.key === activeKey.value)
    return idx === index
  }
  return flowPhase.value === index
}

onMounted(() => {
  flowTimer = window.setInterval(() => {
    if (!activeKey.value) {
      flowPhase.value = (flowPhase.value + 1) % flowSteps.length
    }
  }, 2800)
})

onUnmounted(() => {
  if (flowTimer) window.clearInterval(flowTimer)
})

const stages = [
  {
    key: 'project',
    title: '项目',
    tagline: '立项 · 组织 · 底座',
    summary: '为团队划定协作边界，并把环境、资源等基础设施元数据统一管理。',
    color: 'rgb(var(--primary-6))',
    bg: 'rgb(var(--primary-1))',
    tagColor: 'purple',
    icon: IconFolder,
    modules: [
      {
        key: 'pm',
        name: '项目管理',
        badge: '协作入口',
        desc: '空间、成员、权限，以及给 AI 用的项目钥匙。',
        items: [
          {
            title: '项目空间',
            hint: '切换空间、成员与配额',
            route: 'ProjectList',
            system: 'ProjectSystem',
            icon: IconFolder,
          },
          {
            title: 'AI / 助手',
            hint: '给 AI 开权限，默认只能看',
            route: 'ProjectList',
            system: 'ProjectSystem',
            icon: IconThunderbolt,
          },
        ],
      },
      {
        key: 'asset',
        name: '资产中心',
        badge: '基础设施',
        desc: '环境、网关与资源台账，为交付和部署提供统一视图。',
        items: [
          {
            title: '环境管理',
            hint: 'dev / test / prod 环境',
            route: 'EnvManage',
            system: 'ResourceSystem',
            icon: IconLocation,
          },
          {
            title: '网关管理',
            hint: '环境南北向入口，默认 APISIX',
            route: 'GatewayList',
            system: 'ResourceSystem',
            icon: IconCloud,
          },
          {
            title: '资源检索',
            hint: '跨环境资源发现',
            route: 'ResourceSearch',
            system: 'ResourceSystem',
            icon: IconSearch,
          },
        ],
      },
    ],
  },
  {
    key: 'delivery',
    title: '交付',
    tagline: '构建 · 测试 · 发布',
    summary: '从代码到可部署制品：流水线负责做出来，上线放量另有账本。人和 AI 都能用，要改须授权。',
    color: '#0d9488',
    bg: 'rgba(13, 148, 136, 0.12)',
    tagColor: 'cyan',
    icon: IconSend,
    modules: [
      {
        key: 'rd',
        name: '研发交付',
        badge: '构建与发布',
        desc: '应用、制品、流水线与执行能力，支撑应用发布与自动化交付。',
        items: [
          {
            title: '应用管理',
            hint: '应用 / 服务 / 仓库',
            route: 'AppList',
            system: 'DevelopSystem',
            icon: IconApps,
          },
          {
            title: '应用制品',
            hint: '构建产物与质量门禁',
            route: 'AppArtifactList',
            system: 'DevelopSystem',
            icon: IconTags,
          },
          {
            title: '流水线模板',
            hint: '可视化编排发布流程',
            route: 'PipelineManage',
            system: 'DevelopSystem',
            icon: IconBranch,
          },
          {
            title: '插件市场',
            hint: 'Job 与执行器',
            route: 'JobList',
            system: 'DevelopSystem',
            icon: IconCode,
          },
          {
            title: 'Agent 管理',
            hint: '执行任务的机器；保持在线才能接到活',
            route: 'AgentList',
            system: 'DevelopSystem',
            icon: IconRobot,
          },
          {
            title: 'Agent 接入看板',
            hint: '看 Agent 连在哪、忙不忙；可摊匀空闲连接',
            route: 'AgentGatewayBoard',
            system: 'DevelopSystem',
            icon: IconDashboard,
          },
        ],
      },
    ],
  },
  {
    key: 'ops',
    title: '维护',
    tagline: '部署 · 配置 · 观测',
    summary: '把制品稳定部署到目标环境，管理配置与密钥，并持续观测运行状态。',
    color: '#ea580c',
    bg: 'rgba(234, 88, 12, 0.12)',
    tagColor: 'orangered',
    icon: IconCloud,
    modules: [
      {
        key: 'deploy',
        name: '运维部署',
        badge: '生产运行',
        desc: '部署单元、配置发布与运维凭证，保障服务可持续运行。',
        items: [
          {
            title: '服务部署',
            hint: '部署单元与发布记录',
            route: 'DeployManage',
            system: 'OpsSystem',
            icon: IconLayers,
          },
          {
            title: '公共配置',
            hint: '配置块与多环境复用',
            route: 'ConfigBlockManage',
            system: 'OpsSystem',
            icon: IconStorage,
          },
          {
            title: '密钥管理',
            hint: '运维侧敏感配置',
            route: 'OpsSecretList',
            system: 'OpsSystem',
            icon: IconSafe,
          },
          {
            title: '监控告警',
            hint: '运行态可观测',
            route: 'MonitorAlarm',
            system: 'OpsSystem',
            icon: IconNotification,
          },
        ],
      },
    ],
  },
]

const emitNavigate = (item) => {
  emit('navigate', { route: item.route, system: item.system })
}
</script>

<style scoped>
.product-model {
  margin-bottom: 16px;
  padding: 28px 32px 24px;
}

.pm-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 20px;
}

.pm-title {
  margin: 0;
  font-size: 18px;
  font-weight: 650;
  color: var(--color-text-1);
}

.pm-desc {
  margin: 8px 0 0;
  max-width: 720px;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
}

.pm-desc strong {
  color: var(--color-text-1);
  font-weight: 600;
}

.pm-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  flex-shrink: 0;
}

.pm-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}

.dot.is-project {
  background: rgb(var(--primary-6));
}

.dot.is-delivery {
  background: #0d9488;
}

.dot.is-ops {
  background: #ea580c;
}

.pm-flow-orbit {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0;
  width: 100%;
  max-width: 100%;
  margin-bottom: 28px;
  padding: 28px 24px 24px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  box-sizing: border-box;
}

.pm-orbit-node {
  position: relative;
  z-index: 1;
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  width: min(168px, 28vw);
  min-width: 120px;
  padding: 4px 4px 0;
  border: none;
  background: transparent;
  color: var(--step-color);
  text-align: center;
  cursor: default;
  transition: transform 0.3s ease;
}

.pm-orbit-node.is-lit {
  transform: translateY(-2px);
}

.pm-orbit-node.is-passed {
  background: transparent;
}

.pm-orbit-node:focus-visible {
  outline: none;
}

.pm-orbit-node:focus-visible .pm-orbit-core {
  outline: 2px solid var(--step-color);
  outline-offset: 4px;
}

.pm-orbit-visual {
  position: relative;
  width: 88px;
  height: 88px;
  flex-shrink: 0;
}

.pm-orbit-orbit {
  position: absolute;
  inset: 0;
  border: 2px dashed color-mix(in srgb, var(--step-color) 28%, var(--color-border-3));
  border-radius: 50%;
  animation: pm-orbit-spin 18s linear infinite;
}

.pm-orbit-orbit--reverse {
  inset: 6px;
  border-style: dotted;
  animation-direction: reverse;
  animation-duration: 14s;
  opacity: 0.7;
}

.pm-orbit-node.is-lit .pm-orbit-orbit {
  border-style: solid;
  border-color: color-mix(in srgb, var(--step-color) 55%, transparent);
  animation: pm-orbit-pulse 2.4s ease-in-out infinite;
}

.pm-orbit-node.is-passed .pm-orbit-orbit {
  border-style: solid;
  border-color: color-mix(in srgb, var(--step-color) 40%, transparent);
  opacity: 0.85;
}

.pm-orbit-core {
  position: absolute;
  inset: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #fff;
  border: 2px solid var(--step-color);
  transition:
    transform 0.4s cubic-bezier(0.34, 1.4, 0.64, 1),
    box-shadow 0.4s ease;
}

.pm-orbit-node.is-lit .pm-orbit-core {
  transform: scale(1.06);
  box-shadow: 0 0 0 6px color-mix(in srgb, var(--step-color) 12%, transparent);
}

.pm-orbit-node.is-passed .pm-orbit-core {
  background: var(--step-bg);
}

.pm-orbit-icon {
  font-size: 28px;
  transition: transform 0.4s ease;
}

.pm-orbit-node.is-lit .pm-orbit-icon {
  transform: scale(1.06);
}

.pm-orbit-no {
  position: absolute;
  top: 0;
  right: 0;
  z-index: 2;
  min-width: 24px;
  height: 24px;
  padding: 0 5px;
  border: 2px solid #fff;
  border-radius: 50%;
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  line-height: 20px;
  letter-spacing: 0.02em;
}

.pm-orbit-label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  width: 100%;
}

.pm-orbit-title {
  font-size: 15px;
  font-weight: 650;
  color: var(--color-text-1);
  line-height: 1.3;
}

.pm-orbit-node.is-lit .pm-orbit-title {
  color: var(--step-color);
}

.pm-orbit-phase {
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-3);
}

.pm-orbit-desc {
  font-size: 11px;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
  line-height: 1.35;
  max-width: 100%;
}

.pm-orbit-bridge {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  flex: 1 1 0;
  align-self: flex-start;
  min-width: 48px;
  margin-top: 43px;
  padding: 0 6px;
  color: var(--color-border-3);
}

.pm-orbit-bridge.is-after-project {
  color: rgb(var(--primary-6));
}

.pm-orbit-bridge.is-after-delivery {
  color: #0d9488;
}

.pm-bridge-track {
  position: relative;
  width: 100%;
  height: 2px;
  border-radius: 1px;
  background: var(--color-border-2);
  overflow: visible;
}

.pm-bridge-fill {
  position: absolute;
  left: 0;
  top: 0;
  width: 0;
  height: 100%;
  border-radius: inherit;
  background: currentColor;
  opacity: 0.85;
  transition: width 0.45s ease;
}

.pm-orbit-bridge.is-flowing .pm-bridge-fill {
  animation: pm-bridge-fill 2.4s ease-in-out infinite;
}

.pm-orbit-bridge.is-done .pm-bridge-fill {
  width: 100%;
  opacity: 1;
}

.pm-bridge-packet {
  position: absolute;
  left: 0;
  top: 50%;
  width: 6px;
  height: 6px;
  margin-top: -3px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0;
  box-shadow: 0 0 0 3px color-mix(in srgb, currentColor 15%, transparent);
}

.pm-orbit-bridge.is-flowing .pm-bridge-packet {
  opacity: 1;
  animation: pm-bridge-packet 2.4s ease-in-out infinite;
}

@keyframes pm-bridge-fill {
  0% {
    width: 0;
  }
  55%,
  100% {
    width: 100%;
  }
}

@keyframes pm-bridge-packet {
  0% {
    left: 0;
    opacity: 0.2;
    transform: scale(0.8);
  }
  20% {
    opacity: 1;
    transform: scale(1);
  }
  80% {
    opacity: 1;
    transform: scale(1);
  }
  100% {
    left: calc(100% - 6px);
    opacity: 0.2;
    transform: scale(0.8);
  }
}

@keyframes pm-bridge-fill-v {
  0% {
    height: 0;
  }
  55%,
  100% {
    height: 100%;
  }
}

@keyframes pm-bridge-packet-v {
  0% {
    top: 0;
    left: 50%;
    margin-left: -4px;
    opacity: 0.25;
    transform: scale(0.75);
  }
  15% {
    opacity: 1;
    transform: scale(1);
  }
  85% {
    opacity: 1;
    transform: scale(1);
  }
  100% {
    top: calc(100% - 8px);
    opacity: 0.25;
    transform: scale(0.75);
  }
}

@media (prefers-reduced-motion: reduce) {
  .pm-orbit-orbit,
  .pm-bridge-fill,
  .pm-bridge-packet,
  .pm-orbit-node.is-lit .pm-orbit-orbit {
    animation: none !important;
  }

  .pm-orbit-bridge.is-flowing .pm-bridge-fill,
  .pm-orbit-bridge.is-done .pm-bridge-fill {
    width: 100%;
  }
}

@keyframes pm-orbit-spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

@keyframes pm-orbit-pulse {
  0%,
  100% {
    transform: scale(1);
    opacity: 0.75;
  }
  50% {
    transform: scale(1.04);
    opacity: 1;
  }
}

.pm-stages {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  align-items: stretch;
}

.pm-stage {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 16px 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  transition: border-color 0.25s ease, transform 0.25s ease, background 0.25s ease;
}

.pm-stage.is-active {
  border-color: rgb(var(--primary-4));
  transform: translateY(-2px);
  background: var(--color-fill-1);
}

.pm-stage.is-project.is-active {
  border-color: rgb(var(--primary-4));
}

.pm-stage.is-delivery.is-active {
  border-color: rgba(13, 148, 136, 0.45);
}

.pm-stage.is-ops.is-active {
  border-color: rgba(234, 88, 12, 0.45);
}

.pm-stage-index {
  position: absolute;
  top: 12px;
  right: 14px;
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  color: var(--color-fill-3);
  pointer-events: none;
  user-select: none;
}

.pm-stage-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

.pm-stage-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  font-size: 20px;
  flex-shrink: 0;
}

.pm-stage-title {
  margin: 0;
  font-size: 17px;
  font-weight: 650;
  color: var(--color-text-1);
}

.pm-stage-tagline {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.pm-stage-summary {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-2);
  min-height: 38px;
}

.pm-modules {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1;
}

.pm-module {
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}

.pm-module-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.pm-module-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.pm-module-desc {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.pm-module-items {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.pm-item-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
}

.pm-item-btn:hover {
  border-color: rgb(var(--primary-3));
  background: #fff;
}

.pm-item-icon {
  font-size: 16px;
  color: rgb(var(--primary-6));
  flex-shrink: 0;
}

.pm-stage.is-delivery .pm-item-icon {
  color: #0d9488;
}

.pm-stage.is-ops .pm-item-icon {
  color: #ea580c;
}

.pm-item-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
}

.pm-item-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.pm-item-hint {
  font-size: 11px;
  color: var(--color-text-3);
}

.pm-item-arrow {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-4);
}

.pm-stage-arrow {
  display: none;
}

.pm-foot {
  margin-top: 18px;
}

.pm-foot-card {
  padding: 14px 16px;
  border: 1px dashed var(--color-border-2);
  background: var(--color-fill-1);
}

.pm-foot-label {
  display: inline-block;
  margin-bottom: 6px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: rgb(var(--primary-6));
}

.pm-foot-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
}

@media (max-width: 1100px) {
  .pm-flow-orbit {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    padding: 20px 16px 16px;
  }

  .pm-orbit-node {
    flex-direction: row;
    align-items: center;
    gap: 16px;
    width: 100%;
    min-width: 0;
    max-width: none;
    text-align: left;
  }

  .pm-orbit-label {
    align-items: flex-start;
  }

  .pm-orbit-bridge {
    flex: none;
    width: 100%;
    height: 40px;
    margin: 0;
    padding: 0 0 0 44px;
  }

  .pm-bridge-track {
    width: 2px;
    height: 100%;
    flex: none;
  }

  .pm-bridge-fill {
    width: 100%;
    height: 0;
    transition: height 0.45s ease;
  }

  .pm-orbit-bridge.is-flowing .pm-bridge-fill {
    animation: pm-bridge-fill-v 2.4s ease-in-out infinite;
  }

  .pm-orbit-bridge.is-done .pm-bridge-fill {
    height: 100%;
    width: 100%;
  }

  .pm-orbit-bridge.is-flowing .pm-bridge-packet {
    animation: pm-bridge-packet-v 2.4s ease-in-out infinite;
  }

  .pm-stages {
    grid-template-columns: 1fr;
  }

  .pm-stage-arrow {
    display: none;
  }

  .pm-head {
    flex-direction: column;
  }
}

@media (max-width: 640px) {
  .product-model {
    padding: 20px 16px;
  }
}
</style>
