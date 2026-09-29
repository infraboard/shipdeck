/**
 * 内置 CI 流水线模板（源文件：docs/templates 下各语言 ci-image.pipeline.json）
 * 导入链路与本地文件导入相同：parse → session draft → 新建编辑器。
 */
import sharedCi from '@pipeline-templates/_shared/ci-image.pipeline.json'
import artifactPromote from '@pipeline-templates/_shared/artifact-promote.pipeline.json'
import goCi from '@pipeline-templates/go/ci-image.pipeline.json'
import javaCi from '@pipeline-templates/java/ci-image.pipeline.json'
import nodeCi from '@pipeline-templates/node/ci-image.pipeline.json'
import pythonCi from '@pipeline-templates/python/ci-image.pipeline.json'
import webCi from '@pipeline-templates/web/ci-image.pipeline.json'
import { parsePipelineImportText } from '@/utils/pipelineImportExport'

/**
 * @typedef {{
 *   id: string,
 *   title: string,
 *   hint: string,
 *   catalog: string,
 *   catalogLabel: string,
 *   badge: string,
 *   accent: string,
 *   raw: object,
 * }} BuiltinPipelineTemplate
 */

/** @type {BuiltinPipelineTemplate[]} */
export const PIPELINE_BUILTIN_TEMPLATES = [
  {
    id: 'artifact-promote',
    title: '制品晋升',
    hint: '同一 digest 推仓库再登记到目标环境；一次最多 8 个服务',
    catalog: '*',
    catalogLabel: '通用',
    badge: '晋',
    accent: '#722ED1',
    raw: artifactPromote,
  },
  {
    id: 'shared-ci-image',
    title: '仅镜像 CI（跨语言）',
    hint: 'clone → build → push → register → 镜像证据；无语言源码证据',
    catalog: '*',
    catalogLabel: '通用',
    badge: '任',
    accent: '#86909c',
    raw: sharedCi,
  },
  {
    id: 'web-ci-image',
    title: 'Web / SPA（Nginx→Registry）',
    hint: '前端 dist 封进 Nginx 镜像，Registry 当制品仓；适合控制台 demo',
    catalog: 'web',
    catalogLabel: 'Web / SPA',
    badge: 'W',
    accent: '#722ED1',
    raw: webCi,
  },
  {
    id: 'go-ci-image',
    title: 'Go 完整 CI',
    hint: '含 go_* 源码证据并行 + 镜像链路',
    catalog: 'golang',
    catalogLabel: 'Go',
    badge: 'Go',
    accent: '#00ADD8',
    raw: goCi,
  },
  {
    id: 'java-ci-image',
    title: 'Java 完整 CI',
    hint: '含 java_* 源码证据并行 + 镜像链路',
    catalog: 'java',
    catalogLabel: 'Java',
    badge: 'J',
    accent: '#E76F00',
    raw: javaCi,
  },
  {
    id: 'node-ci-image',
    title: 'Node.js 完整 CI',
    hint: '含 node_* 源码证据并行 + 镜像链路',
    catalog: 'nodejs',
    catalogLabel: 'Node.js',
    badge: 'N',
    accent: '#539E43',
    raw: nodeCi,
  },
  {
    id: 'python-ci-image',
    title: 'Python 完整 CI',
    hint: '含 python_* 源码证据并行 + 镜像链路',
    catalog: 'python',
    catalogLabel: 'Python',
    badge: 'Py',
    accent: '#3776AB',
    raw: pythonCi,
  },
]

export function builtinTemplateStepCount(item) {
  const tasks = item?.raw?.tasks
  return Array.isArray(tasks) ? tasks.length : 0
}

/**
 * @param {string} id
 * @returns {ReturnType<typeof parsePipelineImportText>}
 */
export function loadBuiltinPipelineTemplate(id) {
  const item = PIPELINE_BUILTIN_TEMPLATES.find((t) => t.id === id)
  if (!item) {
    throw new Error(`未知内置模板：${id}`)
  }
  const text = JSON.stringify(item.raw)
  return parsePipelineImportText(text, `${item.id}.pipeline.json`)
}
