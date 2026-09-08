/**
 * 内置 Job 插件包（源文件：仓库 plugins/ 下各 *.json）
 * 批量导入走 CreateJob API；同名已存在则跳过。
 */
import git_cloneJson from '@job-plugins/git/git_clone/git_clone.json'
import image_buildJson from '@job-plugins/container/image_build/image_build.json'
import image_pushJson from '@job-plugins/container/image_push/image_push.json'
import register_artifactJson from '@job-plugins/artifact_evidence/register/register_artifact.json'
import image_scanJson from '@job-plugins/artifact_evidence/image_scan/image_scan.json'
import sbomJson from '@job-plugins/artifact_evidence/sbom/sbom.json'
import signatureJson from '@job-plugins/artifact_evidence/signature/signature.json'
import go_unit_testJson from '@job-plugins/artifact_evidence/go/go_unit_test/go_unit_test.json'
import go_coverageJson from '@job-plugins/artifact_evidence/go/go_coverage/go_coverage.json'
import go_code_qualityJson from '@job-plugins/artifact_evidence/go/go_code_quality/go_code_quality.json'
import go_sastJson from '@job-plugins/artifact_evidence/go/go_sast/go_sast.json'
import go_scaJson from '@job-plugins/artifact_evidence/go/go_sca/go_sca.json'
import java_unit_testJson from '@job-plugins/artifact_evidence/java/java_unit_test/java_unit_test.json'
import java_coverageJson from '@job-plugins/artifact_evidence/java/java_coverage/java_coverage.json'
import java_code_qualityJson from '@job-plugins/artifact_evidence/java/java_code_quality/java_code_quality.json'
import java_sastJson from '@job-plugins/artifact_evidence/java/java_sast/java_sast.json'
import java_scaJson from '@job-plugins/artifact_evidence/java/java_sca/java_sca.json'
import node_unit_testJson from '@job-plugins/artifact_evidence/node/node_unit_test/node_unit_test.json'
import node_coverageJson from '@job-plugins/artifact_evidence/node/node_coverage/node_coverage.json'
import node_code_qualityJson from '@job-plugins/artifact_evidence/node/node_code_quality/node_code_quality.json'
import node_sastJson from '@job-plugins/artifact_evidence/node/node_sast/node_sast.json'
import node_scaJson from '@job-plugins/artifact_evidence/node/node_sca/node_sca.json'
import python_unit_testJson from '@job-plugins/artifact_evidence/python/python_unit_test/python_unit_test.json'
import python_coverageJson from '@job-plugins/artifact_evidence/python/python_coverage/python_coverage.json'
import python_code_qualityJson from '@job-plugins/artifact_evidence/python/python_code_quality/python_code_quality.json'
import python_sastJson from '@job-plugins/artifact_evidence/python/python_sast/python_sast.json'
import python_scaJson from '@job-plugins/artifact_evidence/python/python_sca/python_sca.json'
import { parseJobImportJson } from '@/utils/jobImportExport'

const JOB_RAW = {
  git_clone: git_cloneJson,
  image_build: image_buildJson,
  image_push: image_pushJson,
  register_artifact: register_artifactJson,
  image_scan: image_scanJson,
  sbom: sbomJson,
  signature: signatureJson,
  go_unit_test: go_unit_testJson,
  go_coverage: go_coverageJson,
  go_code_quality: go_code_qualityJson,
  go_sast: go_sastJson,
  go_sca: go_scaJson,
  java_unit_test: java_unit_testJson,
  java_coverage: java_coverageJson,
  java_code_quality: java_code_qualityJson,
  java_sast: java_sastJson,
  java_sca: java_scaJson,
  node_unit_test: node_unit_testJson,
  node_coverage: node_coverageJson,
  node_code_quality: node_code_qualityJson,
  node_sast: node_sastJson,
  node_sca: node_scaJson,
  python_unit_test: python_unit_testJson,
  python_coverage: python_coverageJson,
  python_code_quality: python_code_qualityJson,
  python_sast: python_sastJson,
  python_sca: python_scaJson,
}

/**
 * @typedef {{
 *   id: string,
 *   title: string,
 *   hint: string,
 *   catalog: string,
 *   catalogLabel: string,
 *   badge: string,
 *   accent: string,
 *   jobNames: string[],
 * }} BuiltinJobPack
 */

/** @type {BuiltinJobPack[]} */
export const JOB_BUILTIN_PACKS = [
  {
    id: 'ci-image-common',
    title: '镜像 CI 通用',
    hint: 'git_clone / image_build / image_push / register + 镜像证据',
    catalog: 'common',
    catalogLabel: '通用',
    badge: 'CI',
    accent: '#86909c',
    jobNames: [
      'git_clone',
      'image_build',
      'image_push',
      'register_artifact',
      'image_scan',
      'sbom',
      'signature',
    ],
  },
  {
    id: 'go-evidence',
    title: 'Go 源码证据',
    hint: 'go_unit_test 至 go_sca 五项',
    catalog: 'golang',
    catalogLabel: 'Go',
    badge: 'Go',
    accent: '#00ADD8',
    jobNames: ['go_unit_test', 'go_coverage', 'go_code_quality', 'go_sast', 'go_sca'],
  },
  {
    id: 'java-evidence',
    title: 'Java 源码证据',
    hint: 'java_* 五项',
    catalog: 'java',
    catalogLabel: 'Java',
    badge: 'J',
    accent: '#E76F00',
    jobNames: ['java_unit_test', 'java_coverage', 'java_code_quality', 'java_sast', 'java_sca'],
  },
  {
    id: 'node-evidence',
    title: 'Node 源码证据',
    hint: 'node_* 五项',
    catalog: 'nodejs',
    catalogLabel: 'Node.js',
    badge: 'N',
    accent: '#539E43',
    jobNames: ['node_unit_test', 'node_coverage', 'node_code_quality', 'node_sast', 'node_sca'],
  },
  {
    id: 'python-evidence',
    title: 'Python 源码证据',
    hint: 'python_* 五项',
    catalog: 'python',
    catalogLabel: 'Python',
    badge: 'Py',
    accent: '#3776AB',
    jobNames: [
      'python_unit_test',
      'python_coverage',
      'python_code_quality',
      'python_sast',
      'python_sca',
    ],
  },
]

export function builtinJobPackCount(pack) {
  return Array.isArray(pack?.jobNames) ? pack.jobNames.length : 0
}

/**
 * @param {string} packId
 * @returns {ReturnType<typeof parseJobImportJson>[]}
 */
export function loadBuiltinJobPack(packId) {
  const pack = JOB_BUILTIN_PACKS.find((p) => p.id === packId)
  if (!pack) {
    throw new Error(`未知内置 Job 包：${packId}`)
  }
  return pack.jobNames.map((name) => {
    const raw = JOB_RAW[name]
    if (!raw) {
      throw new Error(`内置 Job 缺失：${name}`)
    }
    return parseJobImportJson(JSON.stringify(raw))
  })
}
