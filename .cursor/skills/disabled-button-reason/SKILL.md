---
name: disabled-button-reason
description: >-
  DevOps 全局交互规约：主操作按钮 disabled 时必须告知原因（文案或 Tooltip）。
  Use when disabling buttons, modal OK, form submit, deploy actions, or when the
  user mentions disabled 原因、按钮不可用、为啥点不了、submit block、禁用提示.
---

# 禁用按钮必须说明原因

用户看到灰色不可点的主按钮时，**必须立刻知道下一步该做什么**。禁止「静默 disabled」。

## 强制规则

1. **任何 `disabled` 的主操作**（Modal 确定、表单提交、部署/发布/删除等）都要附带 **可读中文原因**。
2. **原因来源单一**：用 `submitBlockReason`（或同名 computed）返回 `''` 表示可提交，非空字符串即原因文案。
3. **展示位置（至少一处，推荐两处）**：
   - **Modal 底部**：确定按钮左侧或上方一行提示（`ModalSubmitFooter`）
   - **禁用按钮 Tooltip**：鼠标悬停仍能看到原因（disabled 按钮外包 `<span>`）
4. **禁止**仅用 `Message.warning('请完善…')` 在用户点击后才解释；应在 disabled 态就可见。
5. **文案要 actionable**：说明缺什么、去哪补，例如「请开启紧急上线并填写原因」，不要「请完善信息」。

## 实现模式

### 1. 计算阻断原因

```js
const submitBlockReason = computed(() => {
  if (!form.artifact_id) return '请选择上线版本'
  if (needsBreakglass.value) return '当前环境禁止直发，请开启「紧急上线」后再部署'
  return ''
})

const canSubmit = computed(() => !submitBlockReason.value)
```

### 2. Modal 自定义 Footer

```vue
<a-modal :footer="false" ...>
  <template #footer>
    <ModalSubmitFooter
      ok-text="开始部署"
      :disabled="!canSubmit"
      :block-reason="submitBlockReason"
      :loading="submitting"
      @cancel="visible = false"
      @ok="handleSubmit"
    />
  </template>
</a-modal>
```

组件：`web/src/components/ModalSubmitFooter.vue`

### 3. 子面板向父级同步

```js
watch(submitBlockReason, (reason) => {
  emit('submit-ready-change', { ready: !reason, reason: reason || '' })
}, { immediate: true })
```

### 4. 页内主按钮（非 Modal）

```vue
<div class="form-actions">
  <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
  <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
    <span class="disabled-btn-wrap">
      <a-button type="primary" :disabled="true">保存</a-button>
    </span>
  </a-tooltip>
  <a-button v-else type="primary" @click="submit">保存</a-button>
</div>
```

## 文案示例

| 场景 | ✅ 好的原因 | ❌ 差的原因 |
|------|------------|------------|
| 未选版本 | 请选择上线版本 | 请完善部署信息 |
| 需破窗 | 请开启「紧急上线」并填写原因 | 不可提交 |
| 门禁阻断 | 质量门禁已阻断，请更换版本或处理证据 | 校验失败 |
| 未选单元 | 请选择部署单元 | 表单未完成 |

## 自检清单

- [ ] 主按钮 disabled 时，Footer/旁有可见原因文案
- [ ] Tooltip 在 disabled 按钮上可用（外包 span）
- [ ] `submitBlockReason` 与 `canSubmit` 逻辑一致
- [ ] 原因随表单变更实时更新（watch / computed）
- [ ] 新 Modal 不用裸 `:ok-button-props="{ disabled: true }"` 而无提示

## 参考实现

- `web/src/components/ModalSubmitFooter.vue`
- `web/src/components/QuickDeployRollPanel.vue`（`submitBlockReason` + 面板内 hint）
- `web/src/pages/ops/ReleaseSessionDetailPage.vue`（快速部署 Modal footer）
