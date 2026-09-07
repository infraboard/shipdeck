# git_clone — 基于 Git 拉代码

将仓库检出到 Agent **共享目录**（默认 `/workspace/shared/<repo_name>`），供后续 `image_build` / 扫描等步骤使用。

> 说明：`docker_runner` 的 `git_url` 也可在跑 Job 前宿主机 clone；本插件把 clone **放进流水线步骤**，参数更完整（Token/SSH、clean、submodules、output.env）。

## 构建

```bash
cd plugins/git
docker build --pull=false -f git_clone/Dockerfile -t git_clone:latest .
```

## 导入

导入 `git_clone.json`。Runner 默认挂载 shared（Agent `mount_shared=true`）。

## 入参

| 参数 | 说明 |
|------|------|
| `git_url` | 必填，HTTPS 或 `git@host:org/repo.git` |
| `git_ref` | 分支 / Tag / Commit（也可用 `git_branch`） |
| `repo_name` | shared 下目录名；空则从 URL 推导 |
| `depth` | 浅克隆深度，`0` = 完整历史 |
| `clean` | `true` 时删目录重克隆 |
| `git_username` + `git_token` | HTTPS 认证 |
| `ssh_private_key` | SSH 私钥 PEM |

## 示例

```text
git_url=https://github.com/infraboard/examples.git
git_ref=main
repo_name=examples
git_username=oauth2
git_token=ghp_xxx
```

后续 `image_build` 的 `context_path` 可填 `examples/demo-order`（相对 shared）。

## 输出

`/tmp/output.env`：`status` / `checkout_path` / `commit_sha` / `git_ref` / `repo_name`
