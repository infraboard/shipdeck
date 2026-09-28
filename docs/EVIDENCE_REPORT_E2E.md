# 证据报告 & 增量覆盖 — 铺路契约与验收

跨语言 CI 模板（`docs/templates/{go,java,node,python}/ci-image.pipeline.json`）统一满足下列契约后，制品页抽屉与门禁才可认为「业务就绪」。

## 模板契约（R1）

| 项 | 要求 |
|----|------|
| `clone.depth` | `"0"`（全历史；浅克隆会导致 `diff_status=git_error`） |
| `environment_id` | 所有证据 Job + register（否则无法上传 OSF 报告） |
| `dry_run` | 运行参默认 `false`；本地调试可改 `true` |
| `base_ref` / `compare_ref` | 参数保留；触发器优先注入 |
| `repo_url` | 源码类证据注入 `${git_url}`，供抽屉跳转仓库 |
| Agent `env_name` | 导入后改成实际 `label.env` |

## 增量可信（R3）

覆盖率证据 metrics 含：

- `diff_status`: `ok` \| `no_base` \| `git_error` \| `no_overlap`
- `diff_message`: 人类可读原因
- `diff_rate` / `diff_instrumented` / …

门禁 `min_diff_rate` **仅在** `diff_status=ok`（或旧数据：有 `base_ref` 且 `diff_instrumented>0`）时考核。抽屉顶栏对非 `ok` 显示警告，避免把 0% 当成已达标。

## 产品报告锚点（R2）

| Kind | HTML 锚点 | 说明 |
|------|-----------|------|
| unit_test | `#unit-test-data` | 失败列表优先 |
| coverage | `#diff-coverage-data` | 增量 IDE 报告 |
| code_quality | `#code-quality-data` | 异味 / score |
| sast | `#sast-findings-data` | findings + rule_fixes |
| sca | `#sca-findings-data` | 组件漏洞 |
| image_scan / sbom | 已有专用锚点 | — |

Go 已有完整明细；Java SpotBugs / Node Semgrep·ESLint / Python Bandit 已解析 file:line；
Node ESLint / Python Ruff 代码质量含 issues；Node npm audit / Python pip-audit SCA 含组件级 findings。

## 手工验收清单

1. 导入对应语言模板 → 配环境 object_storage + Agent env  
2. `dry_run=false`，制造 1 处可测代码改动，触发 CI（`base_ref` 有值）  
3. 制品证据 Tab：unit / coverage / cq / sast / sca / image_scan / sbom 均可打开报告  
4. 增量抽屉：`diff_status=ok` 时有红/绿行；人为 `depth=1` 时应见「增量不可用」而非伪装 0%  
5. 质量档案开启 `min_diff_rate`：仅 `ok` 时不达标才拦部署  

签名：状态文案即可，无需产品抽屉。
