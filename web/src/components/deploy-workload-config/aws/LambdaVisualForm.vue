<template>
  <a-form :model="model" layout="vertical" class="aws-visual-form">
    <div class="form-section-head">
      <div class="form-section-title">函数配置</div>
      <p class="form-section-desc">Lambda 函数标识与运行时入口。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="函数名称">
        <a-input v-model="model.function_name" placeholder="my-service-prod" allow-clear />
      </a-form-item>
      <a-form-item label="运行时">
        <a-input v-model="model.runtime" placeholder="provided.al2023" allow-clear />
      </a-form-item>
      <a-form-item label="Handler" class="is-full">
        <a-input v-model="model.handler" placeholder="bootstrap" allow-clear />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">运行规格</div>
      <p class="form-section-desc">内存与超时直接影响计费与并发能力。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="内存 (MB)">
        <a-input-number v-model="model.memory_size" :min="128" :max="10240" :step="64" style="width: 100%" />
      </a-form-item>
      <a-form-item label="超时 (秒)">
        <a-input-number v-model="model.timeout" :min="1" :max="900" style="width: 100%" />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">部署包</div>
      <p class="form-section-desc">函数代码包引用；实际上传在快速部署时完成。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="制品引用">
        <a-input v-model="model.artifact_ref" placeholder="s3://bucket/key or artifact id" allow-clear />
      </a-form-item>
      <a-form-item label="版本标签">
        <a-input v-model="model.artifact_tag" placeholder="v1.0.0" allow-clear />
      </a-form-item>
    </div>
  </a-form>
</template>

<script setup>
const model = defineModel({ type: Object, required: true })
</script>

<style scoped>
.aws-visual-form .form-section-head {
  margin: 20px 0 8px;
}

.aws-visual-form .form-section-head:first-child {
  margin-top: 0;
}

.aws-visual-form .form-section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.aws-visual-form .form-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.aws-visual-form .form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.aws-visual-form .form-grid .is-full {
  grid-column: 1 / -1;
}
</style>
