<template>
  <a-form :model="model" layout="vertical" class="aws-visual-form">
    <div class="form-section-head">
      <div class="form-section-title">栈标识</div>
      <p class="form-section-desc">CloudFormation 栈名称与模板来源。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="栈名称">
        <a-input v-model="model.stack_name" placeholder="my-service-prod" allow-clear />
      </a-form-item>
      <a-form-item label="模板 URL" class="is-full">
        <a-input
          v-model="model.template_url"
          placeholder="https://s3.amazonaws.com/bucket/template.yaml"
          allow-clear
        />
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">栈参数</div>
      <p class="form-section-desc">以 JSON 对象填写 CloudFormation Parameters。</p>
    </div>
    <a-form-item label="Parameters (JSON)">
      <a-textarea
        v-model="model.parameters_json"
        :auto-size="{ minRows: 6, maxRows: 12 }"
        placeholder='{ "ServiceName": "api" }'
      />
    </a-form-item>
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
