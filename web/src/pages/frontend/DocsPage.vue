<template>
  <div class="docs-page">
    <section class="hero">
      <a-tag color="arcoblue" size="large" class="hero-badge">文档</a-tag>
      <h1 class="hero-title">先进，强大，始终可控</h1>
      <p class="hero-desc">
        日常与 AI 协作，关键时刻由人确认。<br />
        下面用真实场景说明一天怎么过，以及如何开始。
      </p>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="section-tag">两种用法</span>
        <h2 class="section-title">日常与 AI 协作，关键时刻由人确认</h2>
      </div>
      <div class="path-grid">
        <article v-for="path in paths" :key="path.title" class="path-card" :class="{ 'is-highlight': path.highlight }">
          <a-tag :color="path.highlight ? 'arcoblue' : 'gray'" size="small">{{ path.badge }}</a-tag>
          <h3>{{ path.title }}</h3>
          <p>{{ path.body }}</p>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="section-tag">用户故事</span>
        <h2 class="section-title">一天怎么过，不用天天开网页</h2>
        <p class="section-desc">作为研发、测试、运维，我想在 IDE 把迭代做完；只有必须人点头，才去控制台</p>
      </div>
      <div class="story-grid">
        <article v-for="story in stories" :key="story.role" class="story-card">
          <div class="story-role">{{ story.role }}</div>
          <p class="story-want">{{ story.want }}</p>
          <div class="story-block">
            <span class="story-label">在 IDE 跟 AI</span>
            <ul>
              <li v-for="item in story.inIde" :key="item">{{ item }}</li>
            </ul>
          </div>
          <p class="story-web">才去控制台：{{ story.goWeb }}</p>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="section-tag">怎么开始</span>
        <h2 class="section-title">控制台开一次钥匙，然后回到 IDE</h2>
        <p class="section-desc">先只能看。要改流水线或发版，再单独授权。</p>
      </div>
      <ol class="step-list">
        <li v-for="(step, index) in steps" :key="step.title" class="step-card">
          <span class="step-no">{{ String(index + 1).padStart(2, '0') }}</span>
          <div>
            <h3>{{ step.title }}</h3>
            <p>{{ step.body }}</p>
          </div>
        </li>
      </ol>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="section-tag">怎么理解</span>
        <h2 class="section-title">先分清三件事</h2>
      </div>
      <div class="layer-grid">
        <article v-for="layer in layers" :key="layer.title" class="layer-card">
          <h3>{{ layer.title }}</h3>
          <p>{{ layer.body }}</p>
          <span class="layer-role">{{ layer.role }}</span>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section-header">
        <span class="section-tag">设计文档</span>
        <h2 class="section-title">需要对齐实现时再往下看</h2>
        <p class="section-desc">这些是仓库里的设计说明，给平台同学准备。</p>
      </div>
      <div class="doc-list">
        <a
          v-for="doc in docs"
          :key="doc.href"
          class="doc-link"
          :href="doc.href"
          target="_blank"
          rel="noopener noreferrer"
        >
          <strong>{{ doc.title }}</strong>
          <span>{{ doc.desc }}</span>
        </a>
      </div>
    </section>

    <section class="cta">
      <h2>开始为团队启用</h2>
      <p>先以稳妥的方式接入，再按需要放开能力。日常在开发环境里推进，需要人负责时再回来。</p>
      <a-button type="primary" size="large" @click="goLogin">开始使用</a-button>
    </section>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()
const goLogin = () => {
  router.push({ name: 'LoginPage' })
}

const REPO = 'https://github.com/infraboard/shipdeck/blob/main'

const paths = [
  {
    badge: '日常',
    highlight: true,
    title: '与 AI 协作',
    body: '在你熟悉的开发环境里提问、推进、看进展。这是每天使用的方式。',
  },
  {
    badge: '关键时刻',
    highlight: false,
    title: '由人确认',
    body: '授权、审批、值班。需要人对结果负责时，再打开控制台。',
  },
]

const stories = [
  {
    role: '研发',
    want: '构建挂了，不必切到网页翻日志。在 Cursor 里问「这次为什么挂」，改完再跑，一次迭代跟到可发布。',
    inIde: ['看到失败步骤和门禁差在哪', '改完代码，授权后重新跑起来', '提交后一直跟到可发布'],
    goWeb: '发生产需要审批，或要给 AI 加上跑构建的权限',
  },
  {
    role: '测试',
    want: '关心的不是整份报告，而是这次改了哪些行没覆盖到、失败用例拦不拦得住。',
    inIde: ['问哪些用例挂了、覆盖差在哪', '对照这次改动看差异覆盖', '授权后重跑，确认版本可以往下'],
    goWeb: '质量卡点要人确认，或要放宽标准',
  },
  {
    role: '运维',
    want: '发到哪个环境、现在是 10% 还是 50%，在 IDE 里问清楚。真正切流量，你确认一次就够。',
    inIde: ['问当前发到哪了、灰度比例是多少', '让 AI 给出是否继续推进的建议', '回滚路径事先看清'],
    goWeb: '切流量、回滚，或给 AI 放开发布权限',
  },
]

const steps = [
  {
    title: '控制台开一次钥匙',
    body: '登录后打开项目里的「AI / 助手」。每个项目单独开权限，默认只能看，不拿个人令牌去接 AI。',
  },
  {
    title: '日常回到 Cursor',
    body: '用中文问这次失败原因、门禁为什么挂、灰度到哪了。研发、测试、运维都在 IDE 把迭代做完。',
  },
  {
    title: '要人点头再回来',
    body: '发生产、切流量、回滚、放宽卡点。要重跑或发版，再单独授权。平台不替你拍板。',
  },
]

const layers = [
  {
    title: '平台规则',
    body: '谁能看、谁能改、改了怎么查。人和 AI 走同一套。',
    role: '真正的产品力',
  },
  {
    title: '控制台',
    body: '开钥匙、审批、值班。固定入口，方便交接。',
    role: '给人介入',
  },
  {
    title: 'IDE 里按问题出结果',
    body: '你问什么，就整理成表、图或修复清单。问什么给什么，规则不变。',
    role: '日常主路径',
  },
]

const docs = [
  {
    title: '产品说明',
    desc: '两种交互、用户故事，以及和「旧平台 + 聊天框」的差别',
    href: `${REPO}/docs/产品说明.md`,
  },
  {
    title: '架构说明',
    desc: '构建和发布为什么要分开，执行机器如何出站接入',
    href: `${REPO}/docs/ARCHITECTURE.md`,
  },
  {
    title: 'AI 集成设计',
    desc: '人用登录会话，AI 用项目钥匙；先只能看，授权后才能改',
    href: `${REPO}/docs/AI_INTEGRATION_DESIGN.md`,
  },
  {
    title: 'MCP 接入',
    desc: '把 Cursor / Claude 接到项目钥匙上',
    href: `${REPO}/server/ai/mcp/MCP.md`,
  },
]
</script>

<style scoped>
.docs-page {
  max-width: 1120px;
  margin: 0 auto;
}

.hero {
  padding: 48px 32px 40px;
  text-align: center;
  background: #fff;
  border: 1px solid var(--color-border-2);
  margin-bottom: 48px;
}

.hero-badge {
  margin-bottom: 16px;
}

.hero-title {
  font-size: 32px;
  font-weight: 700;
  line-height: 1.3;
  color: var(--color-text-1);
  margin: 0 0 16px;
}

.hero-desc {
  max-width: 560px;
  margin: 0 auto;
  font-size: 16px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.section {
  margin-bottom: 56px;
}

.section-header {
  text-align: center;
  margin-bottom: 32px;
}

.section-tag {
  display: inline-block;
  padding: 4px 12px;
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 500;
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.section-title {
  font-size: 24px;
  font-weight: 600;
  color: var(--color-text-1);
  margin: 0 0 8px;
}

.section-desc {
  font-size: 15px;
  color: var(--color-text-3);
  margin: 0;
}

.path-grid,
.story-grid,
.layer-grid {
  display: grid;
  gap: 16px;
}

.path-grid {
  grid-template-columns: repeat(2, 1fr);
}

.story-grid,
.layer-grid {
  grid-template-columns: repeat(3, 1fr);
}

.path-card,
.story-card,
.layer-card {
  padding: 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.path-card.is-highlight {
  border-color: rgb(var(--primary-6));
}

.path-card h3,
.layer-card h3 {
  margin: 8px 0 8px;
  font-size: 16px;
  color: var(--color-text-1);
}

.path-card p,
.layer-card p {
  margin: 0;
  font-size: 14px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.story-card {
  display: flex;
  flex-direction: column;
}

.story-role {
  font-size: 13px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  margin-bottom: 8px;
}

.story-want {
  font-size: 14px;
  line-height: 1.65;
  color: var(--color-text-1);
  margin: 0 0 16px;
}

.story-block {
  flex: 1;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.story-label {
  display: block;
  font-size: 12px;
  color: var(--color-text-3);
  margin-bottom: 6px;
}

.story-block ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

.story-block li {
  position: relative;
  padding-left: 14px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--color-text-2);
}

.story-block li::before {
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

.layer-role {
  display: inline-block;
  margin-top: 16px;
  font-size: 12px;
  color: rgb(var(--primary-6));
}

.step-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 12px;
}

.step-card {
  display: flex;
  gap: 16px;
  padding: 20px 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.step-no {
  flex-shrink: 0;
  font-size: 22px;
  font-weight: 700;
  color: var(--color-fill-3);
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}

.step-card h3 {
  margin: 0 0 6px;
  font-size: 16px;
  color: var(--color-text-1);
}

.step-card p {
  margin: 0;
  font-size: 14px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.doc-list {
  display: grid;
  gap: 12px;
}

.doc-link {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 16px 20px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  color: inherit;
  text-decoration: none;
}

.doc-link:hover {
  border-color: rgb(var(--primary-6));
}

.doc-link:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}

.doc-link strong {
  font-size: 15px;
  color: var(--color-text-1);
}

.doc-link span {
  font-size: 13px;
  color: var(--color-text-3);
}

.cta {
  text-align: center;
  padding: 40px 24px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  margin-bottom: 16px;
}

.cta h2 {
  margin: 0 0 8px;
  font-size: 22px;
  color: var(--color-text-1);
}

.cta p {
  margin: 0 0 20px;
  font-size: 15px;
  color: var(--color-text-2);
}

@media (max-width: 768px) {
  .hero {
    padding: 32px 20px;
  }

  .hero-title {
    font-size: 24px;
  }

  .path-grid,
  .story-grid,
  .layer-grid {
    grid-template-columns: 1fr;
  }
}
</style>
