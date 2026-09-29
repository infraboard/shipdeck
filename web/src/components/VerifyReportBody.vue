<template>
  <div class="verify-report-body">
    <div v-if="report.cases?.length" class="verify-report-result">
      <a-tag color="green">通过 {{ report.passed }}</a-tag>
      <a-tag :color="report.failed ? 'red' : 'gray'">失败 {{ report.failed }}</a-tag>
    </div>
    <table v-if="report.cases?.length" class="verify-case-table">
      <thead>
        <tr>
          <th>检查</th>
          <th>请求</th>
          <th>期望</th>
          <th>实际</th>
          <th>耗时</th>
          <th>结果</th>
        </tr>
      </thead>
      <tbody>
        <template v-for="(item, index) in report.cases" :key="`${item.url}-${index}`">
          <tr :class="{ 'is-failed': !item.passed }">
            <td>{{ item.name || '请求' }}</td>
            <td class="verify-case-req">{{ item.method }} {{ item.displayUrl || item.url }}</td>
            <td>{{ item.expect || '-' }}</td>
            <td class="verify-case-num">{{ item.actual || '-' }}</td>
            <td class="verify-case-num">{{ item.elapsedMs }} ms</td>
            <td>
              <a-tag :color="item.passed ? 'green' : 'red'" size="small">
                {{ item.passed ? '通过' : '失败' }}
              </a-tag>
            </td>
          </tr>
          <tr v-if="item.detail" :class="{ 'is-failed': !item.passed }">
            <td colspan="6" class="verify-case-detail">{{ item.detail }}</td>
          </tr>
        </template>
      </tbody>
    </table>
    <pre v-else class="verify-report">{{ report.text || '这条证据没有留下报告正文' }}</pre>
    <p class="verify-log-link">
      <router-link
        v-if="report.pipelineTaskId"
        :to="{ name: 'TaskDetail', params: { id: report.pipelineTaskId }, query: { tab: 'logs' } }"
      >
        查看插件日志
      </router-link>
      <span v-else>这次证据没有关联插件任务。重新运行后，命令和响应在插件运行日志里。</span>
    </p>
  </div>
</template>

<script setup>
defineProps({
  report: { type: Object, required: true },
})
</script>

<style scoped>
.verify-report-result {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.verify-case-table {
  width: 100%;
  margin: 0 0 16px;
  border-collapse: collapse;
  font-size: 12px;
}

.verify-case-table th,
.verify-case-table td {
  padding: 8px;
  border-bottom: 1px solid var(--color-border-2);
  text-align: left;
  vertical-align: top;
}

.verify-case-table th {
  color: var(--color-text-3);
  font-weight: 500;
}

.verify-case-table tr.is-failed td {
  background: var(--color-danger-light-1);
}

.verify-case-req {
  overflow-wrap: break-word;
}

.verify-case-num {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.verify-case-detail {
  color: var(--color-text-2);
  font-size: 12px;
}

.verify-log-link {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.verify-log-link a {
  color: rgb(var(--link-6));
  text-decoration: none;
}

.verify-log-link a:hover {
  text-decoration: underline;
}

.verify-report {
  margin: 0 0 16px;
  padding: 12px;
  max-height: 280px;
  overflow: auto;
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-1);
  background: var(--color-fill-1);
}
</style>
