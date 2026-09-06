<template>
  <div class="product-page">
    <!-- Hero -->
    <section class="hero">
      <div class="hero-content">
        <a-tag color="arcoblue" size="large" class="hero-badge">
          <template #icon><icon-thunderbolt /></template>
          企业级 DevOps 解决方案
        </a-tag>
        <h1 class="hero-title">
          让研发交付
          <span class="hero-highlight">更快、更稳、更可控</span>
        </h1>
        <p class="hero-desc">
          研发交付平台覆盖 CI/CD 全流程，帮助团队缩短发布周期、降低变更风险，
          在保障质量的前提下持续加速业务迭代。
        </p>
        <a-space :size="16" wrap class="hero-actions">
          <a-button type="primary" size="large">
            <template #icon><icon-launch /></template>
            免费试用
          </a-button>
          <a-button size="large">
            <template #icon><icon-play-circle /></template>
            观看演示
          </a-button>
        </a-space>
      </div>

      <div class="hero-stats">
        <div v-for="stat in stats" :key="stat.label" class="stat-item">
          <div class="stat-value">{{ stat.value }}</div>
          <div class="stat-label">{{ stat.label }}</div>
        </div>
      </div>
    </section>

    <!-- Core Values -->
    <section class="section">
      <div class="section-header">
        <span class="section-tag">核心价值</span>
        <h2 class="section-title">覆盖研发交付全链路</h2>
        <p class="section-desc">从代码提交到生产发布，每个环节都有自动化与质量保障</p>
      </div>

      <a-row :gutter="[24, 24]" class="value-cards">
        <a-col :xs="24" :sm="12" :md="8" v-for="(value, index) in values" :key="index">
          <div class="value-card">
            <div class="value-card-icon" :style="{ background: value.bg }">
              <component :is="value.icon" :size="28" />
            </div>
            <h3 class="value-card-title">{{ value.title }}</h3>
            <p class="value-card-desc">{{ value.description }}</p>
            <ul class="value-card-points">
              <li v-for="point in value.points" :key="point">{{ point }}</li>
            </ul>
          </div>
        </a-col>
      </a-row>
    </section>

    <!-- Features -->
    <section class="section section-alt">
      <div class="section-header">
        <span class="section-tag">功能特性</span>
        <h2 class="section-title">开箱即用的交付能力</h2>
        <p class="section-desc">灵活配置流水线，适配多种技术栈与部署场景</p>
      </div>

      <a-row :gutter="[20, 20]">
        <a-col :xs="24" :sm="12" v-for="(feature, index) in features" :key="index">
          <div class="feature-card">
            <div class="feature-index">{{ String(index + 1).padStart(2, '0') }}</div>
            <div class="feature-body">
              <h3 class="feature-title">{{ feature.title }}</h3>
              <p class="feature-desc">{{ feature.description }}</p>
              <div class="feature-tags">
                <a-tag v-for="tag in feature.tags" :key="tag" size="small" color="gray">{{ tag }}</a-tag>
              </div>
            </div>
          </div>
        </a-col>
      </a-row>
    </section>

    <!-- Customer Cases -->
    <section class="section">
      <div class="section-header">
        <span class="section-tag">客户案例</span>
        <h2 class="section-title">已被众多团队验证</h2>
        <p class="section-desc">不同规模的企业都在用平台提升交付效率</p>
      </div>

      <a-row :gutter="[24, 24]">
        <a-col :xs="24" :md="8" v-for="caseItem in cases" :key="caseItem.id">
          <div class="case-card">
            <div class="case-header">
              <a-avatar :size="40" :style="{ backgroundColor: caseItem.color }">
                {{ caseItem.company.charAt(0) }}
              </a-avatar>
              <div>
                <div class="case-company">{{ caseItem.company }}</div>
                <div class="case-industry">{{ caseItem.industry }}</div>
              </div>
            </div>
            <p class="case-content">"{{ caseItem.content }}"</p>
            <div class="case-metric">
              <span class="case-metric-value">{{ caseItem.metric }}</span>
              <span class="case-metric-label">{{ caseItem.metricLabel }}</span>
            </div>
          </div>
        </a-col>
      </a-row>
    </section>

    <!-- CTA -->
    <section class="cta-section">
      <div class="cta-inner">
        <h2 class="cta-title">准备好提升研发效能了吗？</h2>
        <p class="cta-desc">
          14 天免费试用，无需信用卡。专属顾问将在 1 个工作日内与您联系。
        </p>
        <a-space :size="16" wrap>
          <a-button type="primary" size="large">立即开始免费试用</a-button>
          <a-button size="large" type="outline">联系销售</a-button>
        </a-space>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import {
  IconSync,
  IconBranch,
  IconUserGroup,
  IconThunderbolt,
  IconLaunch,
  IconPlayCircle,
} from '@arco-design/web-vue/es/icon'

interface ValueItem {
  icon: Component
  title: string
  description: string
  points: string[]
  bg: string
}

interface FeatureItem {
  title: string
  description: string
  tags: string[]
}

interface CaseItem {
  id: number
  company: string
  industry: string
  content: string
  metric: string
  metricLabel: string
  color: string
}

const stats = [
  { value: '300%', label: '部署频率提升' },
  { value: '60%', label: '故障率降低' },
  { value: '2 天', label: '平均发布周期' },
  { value: '99.9%', label: '流水线可用性' },
]

const values: ValueItem[] = [
  {
    icon: IconSync,
    title: '持续集成',
    description: '代码提交即触发构建与测试，问题早发现、早修复',
    points: ['多语言构建支持', '并行测试加速', '实时质量反馈'],
    bg: 'linear-gradient(135deg, #e8f3ff 0%, #bedaff 100%)',
  },
  {
    icon: IconBranch,
    title: '持续交付',
    description: '标准化发布流程，让软件随时处于可发布状态',
    points: ['多环境一键部署', '灰度与回滚', '发布审批流'],
    bg: 'linear-gradient(135deg, #e8ffea 0%, #aff0b5 100%)',
  },
  {
    icon: IconUserGroup,
    title: '高效协作',
    description: '跨角色、跨团队透明协作，交付过程可追溯',
    points: ['可视化流水线', '变更关联追踪', '统一通知中心'],
    bg: 'linear-gradient(135deg, #fff7e8 0%, #ffcf8b 100%)',
  },
]

const features: FeatureItem[] = [
  {
    title: '自动化构建与测试',
    description: '支持 Java、Go、Node.js 等主流技术栈，集成单元测试、集成测试与代码扫描',
    tags: ['Maven', 'Docker', 'SonarQube'],
  },
  {
    title: '多环境部署',
    description: '开发、测试、预发、生产环境隔离管理，配置模板复用，降低运维成本',
    tags: ['K8s', 'Helm', '配置中心'],
  },
  {
    title: '可视化流水线',
    description: '拖拽式编排构建阶段，实时展示各环节状态，异常节点一键定位',
    tags: ['DAG 编排', '实时日志', '告警通知'],
  },
  {
    title: '质量门禁',
    description: '代码规范、测试覆盖率、安全漏洞等多维度卡点，不达标自动阻断发布',
    tags: ['代码审查', '覆盖率', '安全扫描'],
  },
]

const cases: CaseItem[] = [
  {
    id: 1,
    company: '某大型互联网公司',
    industry: '互联网 · 5000+ 研发',
    content: '使用平台后，部署频率提升了 300%，故障率降低了 60%，研发团队可以更专注于业务创新。',
    metric: '3×',
    metricLabel: '部署频率',
    color: '#165DFF',
  },
  {
    id: 2,
    company: '某金融机构',
    industry: '金融 · 合规要求高',
    content: '多环境管理和质量门禁功能帮助我们实现了合规要求，同时大幅提升了交付效率。',
    metric: '100%',
    metricLabel: '合规通过率',
    color: '#0FC6C2',
  },
  {
    id: 3,
    company: '某电商企业',
    industry: '电商 · 高频迭代',
    content: '可视化流水线和团队协作功能让跨部门协作更加顺畅，版本发布时间从 2 周缩短到 2 天。',
    metric: '85%',
    metricLabel: '周期缩短',
    color: '#F77234',
  },
]
</script>

<style scoped>
.product-page {
  max-width: 1120px;
  margin: 0 auto;
}

/* Hero */
.hero {
  padding: 48px 32px 40px;
  text-align: center;
  background: linear-gradient(180deg, #fff 0%, rgba(232, 243, 255, 0.4) 100%);
  border-radius: 16px;
  border: 1px solid var(--color-border-2);
  margin-bottom: 64px;
}

.hero-badge {
  margin-bottom: 20px;
}

.hero-title {
  font-size: 40px;
  font-weight: 700;
  line-height: 1.3;
  color: var(--color-text-1);
  margin: 0 0 16px;
  letter-spacing: -0.5px;
}

.hero-highlight {
  display: block;
  background: linear-gradient(90deg, rgb(var(--primary-6)) 0%, rgb(var(--primary-4)) 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.hero-desc {
  max-width: 560px;
  margin: 0 auto 28px;
  font-size: 16px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.hero-actions {
  justify-content: center;
  margin-bottom: 40px;
}

.hero-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 1px;
  background: var(--color-border-2);
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid var(--color-border-2);
}

.stat-item {
  background: #fff;
  padding: 20px 16px;
  text-align: center;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: rgb(var(--primary-6));
  line-height: 1.2;
}

.stat-label {
  margin-top: 6px;
  font-size: 13px;
  color: var(--color-text-3);
}

/* Section common */
.section {
  margin-bottom: 64px;
}

.section-alt {
  background: var(--color-fill-1);
  margin-left: -24px;
  margin-right: -24px;
  padding: 48px 24px;
  border-radius: 16px;
}

.section-header {
  text-align: center;
  margin-bottom: 40px;
}

.section-tag {
  display: inline-block;
  padding: 4px 12px;
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 500;
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  border-radius: 20px;
}

.section-title {
  font-size: 28px;
  font-weight: 600;
  color: var(--color-text-1);
  margin: 0 0 8px;
}

.section-desc {
  font-size: 15px;
  color: var(--color-text-3);
  margin: 0;
}

/* Value cards */
.value-card {
  height: 100%;
  padding: 28px 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 12px;
  transition: box-shadow 0.25s, transform 0.25s;
}

.value-card:hover {
  box-shadow: 0 8px 24px rgba(var(--primary-6), 0.1);
  transform: translateY(-4px);
}

.value-card-icon {
  width: 52px;
  height: 52px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgb(var(--primary-6));
  margin-bottom: 16px;
}

.value-card-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--color-text-1);
  margin: 0 0 8px;
}

.value-card-desc {
  font-size: 14px;
  color: var(--color-text-2);
  line-height: 1.6;
  margin: 0 0 16px;
}

.value-card-points {
  margin: 0;
  padding: 0;
  list-style: none;
}

.value-card-points li {
  position: relative;
  padding-left: 16px;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 2;
}

.value-card-points li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: rgb(var(--primary-6));
}

/* Feature cards */
.feature-card {
  display: flex;
  gap: 16px;
  height: 100%;
  padding: 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 12px;
  transition: border-color 0.2s;
}

.feature-card:hover {
  border-color: rgb(var(--primary-6));
}

.feature-index {
  flex-shrink: 0;
  font-size: 32px;
  font-weight: 700;
  color: var(--color-fill-3);
  line-height: 1;
}

.feature-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
  margin: 0 0 8px;
}

.feature-desc {
  font-size: 14px;
  color: var(--color-text-2);
  line-height: 1.6;
  margin: 0 0 12px;
}

.feature-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

/* Case cards */
.case-card {
  height: 100%;
  padding: 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  transition: box-shadow 0.25s;
}

.case-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
}

.case-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.case-company {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.case-industry {
  font-size: 12px;
  color: var(--color-text-3);
  margin-top: 2px;
}

.case-content {
  flex: 1;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-2);
  margin: 0 0 20px;
}

.case-metric {
  padding-top: 16px;
  border-top: 1px solid var(--color-border-2);
}

.case-metric-value {
  font-size: 24px;
  font-weight: 700;
  color: rgb(var(--primary-6));
}

.case-metric-label {
  margin-left: 8px;
  font-size: 13px;
  color: var(--color-text-3);
}

/* CTA */
.cta-section {
  margin-bottom: 16px;
}

.cta-inner {
  text-align: center;
  padding: 56px 32px;
  background: linear-gradient(135deg, rgb(var(--primary-6)) 0%, rgb(var(--primary-4)) 100%);
  border-radius: 16px;
  color: #fff;
}

.cta-title {
  font-size: 28px;
  font-weight: 600;
  margin: 0 0 12px;
}

.cta-desc {
  font-size: 15px;
  opacity: 0.9;
  margin: 0 0 28px;
  max-width: 480px;
  margin-left: auto;
  margin-right: auto;
}

.cta-inner :deep(.arco-btn-outline) {
  color: #fff;
  border-color: rgba(255, 255, 255, 0.6);
}

.cta-inner :deep(.arco-btn-outline:hover) {
  background: rgba(255, 255, 255, 0.1);
  border-color: #fff;
  color: #fff;
}

/* Responsive */
@media (max-width: 768px) {
  .hero {
    padding: 32px 20px 28px;
    margin-bottom: 48px;
  }

  .hero-title {
    font-size: 28px;
  }

  .hero-stats {
    grid-template-columns: repeat(2, 1fr);
  }

  .stat-value {
    font-size: 22px;
  }

  .section-alt {
    padding: 32px 16px;
  }

  .section-title {
    font-size: 22px;
  }

  .cta-inner {
    padding: 40px 20px;
  }

  .cta-title {
    font-size: 22px;
  }
}
</style>
