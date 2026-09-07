# Git 插件

| 插件 | 说明 |
|------|------|
| [git_clone](./git_clone/) | 基于 git 拉代码到 Agent shared 目录 |

## 构建

```bash
cd plugins/git
docker build --pull=false -f git_clone/Dockerfile -t git_clone:latest .
```

## 流水线位置

```text
git_clone → image_build → image_push → …
```

Job 默认 `extension.uses_workspace=true`，与构建/推送步骤组成 sticky workspace（须同 Agent）。详见 `server/flow/pipeline/WORKSPACE_AFFINITY_DESIGN.md`。