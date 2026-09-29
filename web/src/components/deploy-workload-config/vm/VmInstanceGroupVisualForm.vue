<template>
  <a-form :model="model" layout="vertical" class="vm-visual-form">
    <div class="form-section-head">
      <div class="form-section-title">运行规模</div>
      <p class="form-section-desc">实例组内同时运行的机器数量。</p>
    </div>
    <a-form-item label="实例数量" field="replicas">
      <a-input-number v-model="model.replicas" :min="0" :max="999" style="width: 160px" />
    </a-form-item>

    <div class="form-section-head">
      <div class="form-section-title">运行包</div>
      <p class="form-section-desc">要安装或升级的软件包版本。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="制品引用" field="artifact_ref">
        <a-input v-model="model.artifact_ref" placeholder="packages/app" allow-clear />
      </a-form-item>
      <a-form-item label="版本标签" field="artifact_tag">
        <a-input v-model="model.artifact_tag" placeholder="1.0.0" allow-clear />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">机器配置</div>
      <p class="form-section-desc">每台实例建议占用的 CPU 与内存（可选）。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="CPU 请求">
        <a-input v-model="model.resources.cpu_request" placeholder="2" />
      </a-form-item>
      <a-form-item label="内存请求">
        <a-input v-model="model.resources.memory_request" placeholder="4Gi" />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">健康检查</div>
      <p class="form-section-desc">
        HTTP 路径留空则用服务健康检查，服务也没填则是 /healthz。TCP 只测端口，不走这条路径。
      </p>
    </div>
    <div class="form-grid">
      <a-form-item label="检查方式">
        <a-select v-model="model.healthcheck.type">
          <a-option value="tcp">TCP 端口</a-option>
          <a-option value="http">HTTP 路径</a-option>
        </a-select>
      </a-form-item>
      <a-form-item label="检查端口">
        <a-input-number v-model="model.healthcheck.port" :min="1" :max="65535" style="width: 100%" />
      </a-form-item>
      <a-form-item v-if="model.healthcheck.type === 'http'" label="检查路径">
        <a-input v-model="model.healthcheck.path" placeholder="留空则 /healthz" allow-clear />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">对外访问</div>
      <p class="form-section-desc">是否通过主机端口对外提供服务。</p>
    </div>
    <a-form-item label="开启访问">
      <a-switch v-model="model.exposure.enabled" />
    </a-form-item>
    <template v-if="model.exposure.enabled">
      <div class="form-grid">
        <a-form-item label="访问方式">
          <a-select v-model="model.exposure.type">
            <a-option value="host_port">主机端口</a-option>
            <a-option value="load_balancer">负载均衡</a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="服务端口">
          <a-input-number v-model="model.exposure.port" :min="1" :max="65535" style="width: 100%" />
        </a-form-item>
        <a-form-item label="应用端口">
          <a-input-number
            v-model="model.exposure.target_port"
            :min="1"
            :max="65535"
            style="width: 100%"
          />
        </a-form-item>
      </div>
    </template>
  </a-form>
</template>

<script setup>
import { watch } from 'vue'

const model = defineModel({ type: Object, required: true })

const ensureShape = () => {
  if (!model.value.resources) {
    model.value.resources = { cpu_request: '', memory_request: '' }
  }
  if (!model.value.healthcheck) {
    model.value.healthcheck = { type: 'tcp', port: 8080, path: '' }
  }
  if (model.value.healthcheck.path == null) {
    model.value.healthcheck.path = ''
  }
  if (!model.value.exposure) {
    model.value.exposure = { enabled: false, type: 'host_port', port: 80, target_port: 8080 }
  }
}

ensureShape()
watch(model, ensureShape, { deep: true, immediate: true })
</script>

<style scoped>
.vm-visual-form .form-section-head {
  margin: 20px 0 8px;
}

.vm-visual-form .form-section-head:first-child {
  margin-top: 0;
}

.vm-visual-form .form-section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.vm-visual-form .form-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.vm-visual-form .form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}
</style>
