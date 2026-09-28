<template>
  <div class="product-page">
    <section class="hero">
      <span class="eyebrow">
        <icon-thunderbolt aria-hidden="true" />
        AI 软件研发交付平台
      </span>
      <h1 class="hero-title">
        让软件交付，进入 AI 时代
        <span class="hero-highlight">先进，强大，始终可控</span>
      </h1>
      <p class="hero-desc">
        从开发到上线，AI 在你熟悉的工作方式里推进。<br />
        关键决策仍由人确认。能力很强，节奏由你掌握。
      </p>
      <div class="hero-actions">
        <a-button type="primary" size="large" @click="goLogin">开始使用</a-button>
        <a-button size="large" @click="goDocs">了解更多</a-button>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="eyebrow">变革</span>
        <h2 class="section-title">软件交付，正在换一种工作方式</h2>
        <p class="section-desc">优秀的团队已经用 AI 写代码。下一步，是让交付本身同样先进、同样可控。</p>
      </div>
      <div class="card-grid cols-3">
        <article v-for="(shift, index) in shifts" :key="shift.title" class="surface">
          <span class="index">{{ String(index + 1).padStart(2, '0') }}</span>
          <h3>{{ shift.title }}</h3>
          <p>{{ shift.body }}</p>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="eyebrow">为什么是它</span>
        <h2 class="section-title">先进，强大，始终可控</h2>
        <p class="section-desc">真正拉开差距的不是更多页面，而是 AI 能推进交付，并且始终在团队掌控之中。</p>
      </div>
      <div class="card-grid cols-3">
        <article v-for="feature in features" :key="feature.title" class="surface">
          <h3>{{ feature.title }}</h3>
          <p>{{ feature.description }}</p>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="eyebrow">真实场景</span>
        <h2 class="section-title">一次迭代，不必离开正在写代码的地方</h2>
        <p class="section-desc">研发、测试、运维要的是把版本推下去。下面是他们真正会遇到的一天。</p>
      </div>
      <div class="card-grid cols-3">
        <article v-for="story in stories" :key="story.role" class="surface story">
          <span class="story-role">{{ story.role }}</span>
          <h3>{{ story.title }}</h3>
          <p class="story-scene">{{ story.scene }}</p>
          <div class="story-block">
            <span class="story-label">这一天里</span>
            <ul>
              <li v-for="item in story.inIde" :key="item">{{ item }}</li>
            </ul>
          </div>
          <p class="story-web">才打开控制台：{{ story.goWeb }}</p>
        </article>
      </div>
      <p class="section-note">授权、审批、值班仍在控制台完成。人把关键点守住，AI 才能进入真实交付。</p>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="eyebrow">两种用法</span>
        <h2 class="section-title">日常与 AI 协作，关键时刻由人确认</h2>
        <p class="section-desc">先进的交付，不靠人整天守着页面；可控的交付，也不把决策交给模型。</p>
      </div>
      <div class="card-grid cols-2">
        <article
          v-for="path in paths"
          :key="path.title"
          class="surface path"
          :class="{ 'is-highlight': path.highlight }"
        >
          <div class="path-top">
            <span class="path-icon">
              <component :is="path.icon" :size="20" aria-hidden="true" />
            </span>
            <span class="eyebrow">{{ path.badge }}</span>
          </div>
          <h3>{{ path.title }}</h3>
          <p>{{ path.description }}</p>
          <ul>
            <li v-for="point in path.points" :key="point">{{ point }}</li>
          </ul>
        </article>
      </div>
    </section>

    <section class="cta surface">
      <h2>开始为团队启用</h2>
      <p>
        先以稳妥的方式接入，再按需要放开能力。<br />
        日常在开发环境里推进，需要人负责时再回到这里。
      </p>
      <div class="hero-actions">
        <a-button type="primary" size="large" @click="goLogin">开始使用</a-button>
        <a-button size="large" @click="goDocs">了解更多</a-button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { useRouter } from 'vue-router'
import { IconSafe, IconThunderbolt } from '@arco-design/web-vue/es/icon'

const router = useRouter()
const goLogin = () => {
  router.push({ name: 'LoginPage' })
}
const goDocs = () => {
  router.push({ name: 'DocsPage' })
}

interface PathItem {
  icon: Component
  badge: string
  highlight?: boolean
  title: string
  description: string
  points: string[]
}

interface FeatureItem {
  title: string
  description: string
}

interface ShiftItem {
  title: string
  body: string
}

interface StoryItem {
  role: string
  title: string
  scene: string
  inIde: string[]
  goWeb: string
}

const shifts: ShiftItem[] = [
  {
    title: '过去',
    body: '交付靠人一步步往前推。盯进度、切页面、等确认，占去了本该花在产品上的时间。',
  },
  {
    title: '现在',
    body: 'AI 已经能写出很好的代码。但一进入交付，团队仍要来回切换、到处确认，先进停在了编辑器里。',
  },
  {
    title: '下一跳',
    body: 'AI 推进日常交付，人把握关键决策。工作方式更先进，节奏和边界始终由团队掌握。',
  },
]

const features: FeatureItem[] = [
  {
    title: '先进',
    description: '交付的主路径，转到你已经在用的工作方式。研发、测试、运维不必为了推进版本，再学一套后台。',
  },
  {
    title: '强大',
    description: '从开发、验证到上线，能力是完整的。AI 看得见全局，一次迭代才能真正被推下去。',
  },
  {
    title: '可控',
    description: '强大不等于失控。能做的事由你授权，上线和回退必须人确认，做过的事可以回头看。',
  },
]

const stories: StoryItem[] = [
  {
    role: '研发',
    title: '构建挂了，人还在写代码',
    scene: '不必切到网页翻日志。在 Cursor 里问一句「这次为什么挂」，对着结论改完再跑，一次迭代跟到可发布。',
    inIde: ['看到失败步骤和门禁差在哪', '改完代码，授权后重新跑起来', '提交后一直跟到可发布，不用盯着页面'],
    goWeb: '发生产需要审批，或要给 AI 加上跑构建的权限',
  },
  {
    role: '测试',
    title: '这个版本能不能往下走',
    scene: '关心的不是整份报告，而是这次改了哪些行没覆盖到、失败用例拦不拦得住。',
    inIde: ['在 IDE 里问哪些用例挂了、覆盖差在哪', '对照这次改动看差异覆盖', '授权后重跑，确认版本可以往下'],
    goWeb: '质量卡点要人确认，或要放宽标准',
  },
  {
    role: '运维',
    title: '灰度要不要继续加',
    scene: '发到哪个环境、现在是 10% 还是 50%，在 IDE 里问清楚。真正切流量，你确认一次就够。',
    inIde: ['问当前发到哪了、灰度比例是多少', '让 AI 给出是否继续推进的建议', '回滚路径事先看清，而不是出事再翻记录'],
    goWeb: '切流量、回滚，或给 AI 放开发布权限',
  },
]

const paths: PathItem[] = [
  {
    icon: IconThunderbolt,
    badge: '日常',
    highlight: true,
    title: '与 AI 协作',
    description: '在你熟悉的开发环境里提问、推进、看进展。这是每天使用的方式。',
    points: ['问进展、看结果、继续下一步', '一次迭代尽量不打断', '模型和对话留在你自己的工具里'],
  },
  {
    icon: IconSafe,
    badge: '关键时刻',
    title: '由人确认',
    description: '授权、审批、值班。需要人对结果负责时，再打开控制台。',
    points: ['上线与回退由人确认', '按需要为 AI 放开能力', '值班时对账、回头查看'],
  },
]
</script>

<style scoped>
.product-page {
  max-width: 1120px;
  margin: 0 auto;
}

.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.hero {
  padding: 64px 48px 56px;
  text-align: center;
  background: #fff;
  border: 1px solid var(--color-border-2);
  margin-bottom: 72px;
}

.hero .eyebrow {
  margin-bottom: 20px;
}

.hero-title {
  font-size: 36px;
  font-weight: 700;
  line-height: 1.35;
  color: var(--color-text-1);
  margin: 0 0 16px;
  text-wrap: balance;
}

.hero-highlight {
  display: block;
  color: rgb(var(--primary-6));
}

.hero-desc {
  max-width: 560px;
  margin: 0 auto 28px;
  font-size: 15px;
  line-height: 1.75;
  color: var(--color-text-2);
  text-wrap: pretty;
}

.hero-actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
}

.section {
  margin-bottom: 72px;
}

.section-header {
  text-align: center;
  margin-bottom: 28px;
}

.section-header .eyebrow {
  margin-bottom: 12px;
}

.section-title {
  font-size: 24px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--color-text-1);
  margin: 0 0 8px;
  text-wrap: balance;
}

.section-desc {
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-3);
  margin: 0 auto;
  max-width: 520px;
  text-wrap: pretty;
}

.card-grid {
  display: grid;
  gap: 16px;
}

.card-grid.cols-3 {
  grid-template-columns: repeat(3, 1fr);
}

.card-grid.cols-2 {
  grid-template-columns: repeat(2, 1fr);
}

.surface {
  background: #fff;
  border: 1px solid var(--color-border-2);
  padding: 24px;
  min-width: 0;
}

.surface h3 {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.surface p {
  margin: 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.index {
  display: block;
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  font-variant-numeric: tabular-nums;
}

.story {
  display: flex;
  flex-direction: column;
}

.story-role {
  display: block;
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
}

.story-scene {
  margin-bottom: 16px;
}

.story-block {
  flex: 1;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.story-label {
  display: block;
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.surface ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

.surface li {
  position: relative;
  padding-left: 14px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--color-text-2);
}

.surface li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0.7em;
  width: 5px;
  height: 5px;
  background: rgb(var(--primary-6));
}

.story-web {
  margin: 16px 0 0;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.section-note {
  margin: 16px 0 0;
  text-align: center;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-3);
}

.path-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.path-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.path h3 {
  margin-bottom: 8px;
}

.path p {
  margin-bottom: 16px;
}

.path.is-highlight {
  border-color: rgb(var(--primary-6));
}

.cta {
  text-align: center;
  padding: 48px 32px;
  margin-bottom: 8px;
}

.cta h2 {
  margin: 0 0 8px;
  font-size: 22px;
  font-weight: 600;
  color: var(--color-text-1);
}

.cta p {
  max-width: 480px;
  margin: 0 auto 24px;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .hero {
    padding: 40px 20px 36px;
    margin-bottom: 48px;
  }

  .hero-title {
    font-size: 28px;
  }

  .section {
    margin-bottom: 48px;
  }

  .section-title {
    font-size: 22px;
  }

  .card-grid.cols-3,
  .card-grid.cols-2 {
    grid-template-columns: 1fr;
  }

  .cta {
    padding: 36px 20px;
  }
}
</style>
