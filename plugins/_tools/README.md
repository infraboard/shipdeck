# 不要把工具下到这里

本目录若出现 `crane` / `node/` / `jre/` / `maven/` / `pywheels/` / `buildkit/`，都是本机 `ensure-tools` 产物，**已 gitignore，勿提交**。

请下到对应子包（Dockerfile 只 COPY 那里）：

```bash
make -C plugins/artifact_evidence ensure-tools
./plugins/container/scripts/ensure-tools.sh
```
