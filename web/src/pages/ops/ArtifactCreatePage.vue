<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">登记可用版本</h1>
            <a-tag color="arcoblue" size="medium">手工登记</a-tag>
          </div>
          <p class="detail-hero-desc">
            把当前环境可上线的构建产物登记进来。容器镜像建议填写内容指纹（Digest），登记后即可用于快速部署。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.artifact:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                登记
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">归属</div>
            <p class="form-section-desc">指定这个版本属于哪个服务，以及产物类型。</p>
            <div class="form-grid">
              <a-form-item label="应用服务" required>
                <a-select
                  v-model="form.service_id"
                  placeholder="选择服务"
                  allow-search
                  :loading="servicesLoading"
                  @change="onServiceChange"
                >
                  <a-option
                    v-for="s in serviceOptions"
                    :key="s.id"
                    :value="s.id"
                    :label="`${s.app_name} / ${s.name}`"
                  />
                </a-select>
                <template #extra>快速部署会按服务筛选可上线版本。</template>
              </a-form-item>
              <a-form-item label="类型" required>
                <a-select v-model="form.type">
                  <a-option value="image" label="容器镜像" />
                  <a-option value="package" label="软件包" />
                  <a-option value="binary" label="二进制" />
                  <a-option value="chart" label="Helm Chart" />
                  <a-option value="other" label="其他" />
                </a-select>
                <template #extra>大多数 K8s / 容器场景选「容器镜像」。</template>
              </a-form-item>
            </div>

            <div class="form-section-title">发布属性</div>
            <p class="form-section-desc">用于区分正式包、调试包和覆盖率包，以及目标运行架构。</p>
            <div class="form-grid">
              <a-form-item label="变体">
                <a-select v-model="form.variant">
                  <a-option value="release" label="正式版（release）" />
                  <a-option value="debug" label="调试版（debug）" />
                  <a-option value="coverage" label="覆盖率版（coverage）" />
                </a-select>
                <template #extra>快速部署默认只拉正式版（release）。</template>
              </a-form-item>
              <a-form-item label="架构">
                <a-select v-model="form.platform">
                  <a-option value="linux/amd64" label="linux/amd64" />
                  <a-option value="linux/arm64" label="linux/arm64" />
                  <a-option value="multi" label="多架构（multi）" />
                </a-select>
                <template #extra>需与部署单元目标架构匹配，否则筛选不到。</template>
              </a-form-item>
              <a-form-item label="产物槽">
                <a-input v-model="form.slot" placeholder="默认 main" allow-clear />
                <template #extra>同一服务有多路产物时区分用途，一般填 main。</template>
              </a-form-item>
              <a-form-item label="可部署">
                <a-switch v-model="form.deployable" />
                <template #extra>关闭后不会出现在快速部署候选列表。</template>
              </a-form-item>
            </div>

            <div class="form-section-title">版本坐标</div>
            <p class="form-section-desc">告诉平台去哪里取这个版本。镜像建议同时填写 Tag 与 Digest。</p>
            <div class="form-grid">
              <a-form-item label="仓库路径" required>
                <a-input
                  v-model="form.repository"
                  placeholder="如 registry.example.com/ns/app"
                  allow-clear
                />
                <template #extra>
                  镜像仓库完整路径（不含 tag / digest）。示例：
                  <code>harbor.company.com/prod/my-svc</code>
                </template>
              </a-form-item>
              <a-form-item label="Tag">
                <a-input v-model="form.tag" placeholder="如 v1.2.3" allow-clear />
                <template #extra>
                  人类可读版本号。Tag 可能被覆盖，部署时更推荐用 Digest 锁定内容。
                </template>
              </a-form-item>
              <a-form-item
                label="Digest（内容指纹）"
                :required="form.type === 'image'"
                class="form-grid-span-2"
              >
                <a-input
                  v-model="form.digest"
                  placeholder="sha256:abcd..."
                  allow-clear
                  class="mono-input"
                />
                <template #extra>
                  镜像必填后才能标记为「可用」。格式通常是
                  <code>sha256:</code> 开头的 64 位十六进制。
                </template>
              </a-form-item>

              <div class="digest-help form-grid-span-2">
                <button
                  type="button"
                  class="digest-help-toggle"
                  :aria-expanded="digestHelpOpen"
                  @click="digestHelpOpen = !digestHelpOpen"
                >
                  <icon-down :class="['digest-help-chevron', { open: digestHelpOpen }]" />
                  <span class="digest-help-title">Digest 怎么算？</span>
                  <span class="digest-help-hint">{{ digestHelpOpen ? '收起' : '查看样例命令' }}</span>
                </button>
                <div v-show="digestHelpOpen" class="digest-help-body">
                  <p class="digest-help-text">
                    Digest 不是自己随便编的哈希，而是镜像仓库返回的内容指纹。本地构建/推送后，用下面任一命令查询即可。
                  </p>
                  <div class="digest-help-block">
                    <div class="digest-help-cmd-head">
                      <span>推荐：crane（最直接）</span>
                      <a-button type="text" @click="copyText(craneCmd)">复制</a-button>
                    </div>
                    <pre class="digest-help-code">{{ craneCmd }}</pre>
                  </div>
                  <div class="digest-help-block">
                    <div class="digest-help-cmd-head">
                      <span>Docker：查看已拉取镜像的 RepoDigest</span>
                      <a-button type="text" @click="copyText(dockerCmd)">复制</a-button>
                    </div>
                    <pre class="digest-help-code">{{ dockerCmd }}</pre>
                  </div>
                  <div class="digest-help-block">
                    <div class="digest-help-cmd-head">
                      <span>buildx imagetools（适合多架构）</span>
                      <a-button type="text" @click="copyText(buildxCmd)">复制</a-button>
                    </div>
                    <pre class="digest-help-code">{{ buildxCmd }}</pre>
                  </div>
                  <div v-if="form.type !== 'image'" class="digest-help-block">
                    <div class="digest-help-cmd-head">
                      <span>软件包 / 二进制：对文件做 sha256</span>
                      <a-button type="text" @click="copyText(fileHashCmd)">复制</a-button>
                    </div>
                    <pre class="digest-help-code">{{ fileHashCmd }}</pre>
                  </div>
                  <p class="digest-help-note">
                    填入时请带上前缀，例如
                    <code>sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855</code>。
                    只填 Tag、不填 Digest 时，镜像会登记为「待就绪」，不能直接用于快速部署。
                  </p>
                </div>
              </div>

              <a-form-item label="展示名">
                <a-input v-model="form.name" placeholder="可选，列表里更好认" allow-clear />
              </a-form-item>
              <a-form-item label="备注" class="form-grid-span-2">
                <a-textarea
                  v-model="form.remark"
                  placeholder="可选，如构建来源、变更说明"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { IconDown, IconLeft } from '@arco-design/web-vue/es/icon'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const envId = String(route.params.envId || '')
const loading = ref(false)
const submitting = ref(false)
const servicesLoading = ref(false)
const serviceOptions = ref([])
const digestHelpOpen = ref(false)

const form = reactive({
  service_id: '',
  application_id: '',
  type: 'image',
  variant: 'release',
  platform: 'linux/amd64',
  slot: 'main',
  deployable: true,
  repository: '',
  tag: '',
  digest: '',
  name: '',
  remark: '',
})

const { goBack } = useFootprintBack({
  name: 'EnvDetail',
  params: { id: envId },
  query: { tab: 'artifacts' },
})

const sampleRef = computed(() => {
  const repo = String(form.repository || '').trim() || 'registry.example.com/ns/app'
  const tag = String(form.tag || '').trim() || 'v1.2.3'
  return `${repo}:${tag}`
})

const craneCmd = computed(
  () => `# 安装：https://github.com/google/go-containerregistry/blob/main/cmd/crane/README.md
crane digest ${sampleRef.value}
# 输出示例：sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`,
)

const dockerCmd = computed(
  () => `docker pull ${sampleRef.value}
docker inspect --format='{{index .RepoDigests 0}}' ${sampleRef.value}
# 输出类似：registry.example.com/ns/app@sha256:...
# 把 @ 后面的 sha256:... 填到 Digest 即可`,
)

const buildxCmd = computed(
  () => `docker buildx imagetools inspect ${sampleRef.value}
# 查看输出里的 Digest: sha256:...`,
)

const fileHashCmd = computed(
  () => `# macOS / Linux
shasum -a 256 ./my-package.tgz
# 或
sha256sum ./my-package.tgz
# 把结果写成：sha256:<上面算出的哈希>`,
)

watch(
  () => form.variant,
  (v) => {
    if (v === 'coverage') form.deployable = false
  },
)

function onServiceChange(id) {
  const s = serviceOptions.value.find((x) => x.id === id)
  form.application_id = s?.application_id || ''
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(String(text || ''))
    Message.success('已复制命令')
  } catch {
    Message.warning('复制失败，请手动选择命令文本')
  }
}

async function loadServices() {
  servicesLoading.value = true
  try {
    const apps = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    const list = []
    for (const app of apps?.items || []) {
      const svcs = await API.flow.AppServiceList(app.id, { page_size: 100, page_number: 1 })
      for (const s of svcs?.items || []) {
        list.push({
          id: s.id,
          name: s.name,
          application_id: s.application_id || app.id,
          app_name: app.name || app.display_name || app.id,
        })
      }
    }
    serviceOptions.value = list
  } catch (e) {
    Message.error(e?.message || '加载服务列表失败')
  } finally {
    servicesLoading.value = false
  }
}

async function handleSubmit() {
  if (!form.service_id) {
    Message.warning('请选择服务')
    return
  }
  if (!form.repository?.trim()) {
    Message.warning('请填写仓库路径')
    return
  }
  if (form.type === 'image' && !form.digest?.trim() && !form.tag?.trim()) {
    Message.warning('镜像请至少填写 Tag 或 Digest')
    return
  }
  submitting.value = true
  try {
    const payload = {
      environment_id: envId,
      service_id: form.service_id,
      application_id: form.application_id || undefined,
      type: form.type,
      variant: form.variant || 'release',
      platform: form.platform || undefined,
      slot: form.slot || 'main',
      deployable: form.deployable,
      repository: form.repository.trim(),
      tag: form.tag.trim() || undefined,
      digest: form.digest.trim() || undefined,
      name: form.name.trim() || undefined,
      remark: form.remark.trim() || undefined,
      labels: { source: 'manual' },
    }
    const created = await API.flow.CreateArtifact(payload)
    Message.success(
      created?.status === 'available' ? '已登记为可用版本' : `已登记（状态 ${created?.status || 'pending'}）`,
    )
    goBack()
  } catch (e) {
    Message.error(e?.message || '登记失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  loading.value = true
  await loadServices()
  const presetService = String(route.query.service_id || '')
  if (presetService && serviceOptions.value.some((s) => s.id === presetService)) {
    form.service_id = presetService
    onServiceChange(presetService)
  }
  loading.value = false
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.form-section-title {
  margin: 8px 0 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:first-child {
  margin-top: 0;
}

.form-section-desc {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid :deep(.arco-form-item) {
  width: 100%;
}

.form-grid-span-2 {
  grid-column: 1 / -1;
}

.mono-input :deep(.arco-input) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
}

.digest-help {
  margin: 0 0 16px;
  padding: 10px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.digest-help-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  margin: 0;
  padding: 4px 0;
  border: none;
  background: transparent;
  cursor: pointer;
  text-align: left;
  color: inherit;
}

.digest-help-chevron {
  flex-shrink: 0;
  color: var(--color-text-3);
  font-size: 12px;
  transition: transform 0.15s ease;
  transform: rotate(-90deg);
}

.digest-help-chevron.open {
  transform: rotate(0deg);
}

.digest-help-title {
  flex: 1;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.digest-help-hint {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.digest-help-body {
  padding: 4px 0 4px;
}

.digest-help-text {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.digest-help-block + .digest-help-block {
  margin-top: 10px;
}

.digest-help-cmd-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-2);
}

.digest-help-code {
  margin: 0;
  padding: 10px 12px;
  overflow: auto;
  border: 1px solid var(--color-border-2);
  background: #fff;
  color: var(--color-text-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}

.digest-help-note {
  margin: 12px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.digest-help-note code,
.form-grid :deep(code) {
  padding: 0 4px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
