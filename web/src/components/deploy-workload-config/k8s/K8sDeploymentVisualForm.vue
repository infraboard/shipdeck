<template>
  <a-form :model="model" layout="vertical" class="k8s-visual-form">
    <div class="form-section-head">
      <div class="form-section-title">运行规模</div>
      <p class="form-section-desc">同时运行几台机器来承载这个服务。</p>
    </div>
    <a-form-item label="实例数量" field="replicas">
      <a-input-number v-model="model.replicas" :min="0" :max="999" style="width: 160px" />
    </a-form-item>

    <div class="form-section-head">
      <div class="form-section-title">运行包</div>
      <p class="form-section-desc">要运行的软件镜像版本。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="镜像仓库" field="artifact_ref">
        <a-input v-model="model.artifact_ref" placeholder="registry.example.com/app" allow-clear />
      </a-form-item>
      <a-form-item label="版本标签" field="artifact_tag">
        <a-input v-model="model.artifact_tag" placeholder="latest" allow-clear />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">机器配置</div>
      <p class="form-section-desc">每台实例占用的 CPU 与内存。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="CPU 请求">
        <a-input v-model="model.resources.cpu_request" placeholder="100m" />
      </a-form-item>
      <a-form-item label="CPU 上限">
        <a-input v-model="model.resources.cpu_limit" placeholder="1" />
      </a-form-item>
      <a-form-item label="内存请求">
        <a-input v-model="model.resources.memory_request" placeholder="128Mi" />
      </a-form-item>
      <a-form-item label="内存上限">
        <a-input v-model="model.resources.memory_limit" placeholder="512Mi" />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">对外访问</div>
      <p class="form-section-desc">是否通过 Service 对外或集群内提供服务。</p>
    </div>
    <a-form-item label="开启访问">
      <a-switch v-model="model.exposure.enabled" />
    </a-form-item>
    <template v-if="model.exposure.enabled">
      <div class="form-grid">
        <a-form-item label="访问方式">
          <a-select v-model="model.exposure.type">
            <a-option value="cluster_ip">集群内访问</a-option>
            <a-option value="node_port">节点端口</a-option>
            <a-option value="load_balancer">负载均衡</a-option>
            <a-option value="ingress">域名入口</a-option>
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
        <template v-if="model.exposure.type === 'ingress'">
          <a-form-item label="访问域名" class="is-full">
            <a-input
              v-model="model.exposure.hosts"
              placeholder="api.example.com，多个用逗号分隔"
              allow-clear
            />
          </a-form-item>
          <a-form-item label="路径前缀">
            <a-input v-model="model.exposure.path_prefix" placeholder="/api" allow-clear />
          </a-form-item>
          <a-form-item label="对外地址（展示用）">
            <a-input v-model="model.exposure.external_url" placeholder="https://..." allow-clear />
          </a-form-item>
        </template>
      </div>
    </template>

    <div class="form-section-head">
      <div class="form-section-title">健康检查</div>
      <p class="form-section-desc">
        路径留空则用服务健康检查，服务也没填则是 /healthz。打开开关后，下次切流会让网关按这条路径检查节点。
      </p>
    </div>
    <a-form-item label="就绪检查">
      <a-switch v-model="model.probes.readiness.enabled" />
    </a-form-item>
    <div v-if="model.probes.readiness.enabled" class="form-grid">
      <a-form-item label="检查路径">
        <a-input v-model="model.probes.readiness.path" placeholder="留空则 /healthz" allow-clear />
      </a-form-item>
      <a-form-item label="检查端口">
        <a-input-number v-model="model.probes.readiness.port" :min="1" :max="65535" style="width: 100%" />
      </a-form-item>
    </div>
    <a-form-item label="存活检查">
      <a-switch v-model="model.probes.liveness.enabled" />
    </a-form-item>
    <div v-if="model.probes.liveness.enabled" class="form-grid">
      <a-form-item label="检查路径">
        <a-input v-model="model.probes.liveness.path" placeholder="留空则 /healthz" allow-clear />
      </a-form-item>
      <a-form-item label="检查端口">
        <a-input-number v-model="model.probes.liveness.port" :min="1" :max="65535" style="width: 100%" />
      </a-form-item>
    </div>
  </a-form>
</template>

<script setup>
import { watch } from 'vue'

const model = defineModel({ type: Object, required: true })

const ensureProbes = () => {
  if (!model.value.probes) {
    model.value.probes = {
      readiness: { enabled: false, path: '', port: 8080 },
      liveness: { enabled: false, path: '', port: 8080 },
    }
  }
}

ensureProbes()
watch(model, ensureProbes, { deep: true, immediate: true })
</script>

<style scoped>
.k8s-visual-form .form-section-head {
  margin: 20px 0 8px;
}

.k8s-visual-form .form-section-head:first-child {
  margin-top: 0;
}

.k8s-visual-form .form-section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.k8s-visual-form .form-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.k8s-visual-form .form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.k8s-visual-form .form-grid .is-full {
  grid-column: 1 / -1;
}
</style>
