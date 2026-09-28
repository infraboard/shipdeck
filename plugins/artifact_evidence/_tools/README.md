# 本地预置工具（gitignored）
#
# 构建策略：**先下载到本目录，Dockerfile 只 COPY**。不要在 Dockerfile 里
# `curl` / `apk add 大包` / `COPY --from=composer` / `trivy --download-db-only`
# 依赖外网——网络不稳时优先在本机跑 ensure-tools，再打镜像。
#
# ```bash
# ./scripts/ensure-tools.sh          # 缺啥补啥
# SEED_TRIVY_DB=0 ./scripts/ensure-tools.sh   # 跳过 DB（可稍后 make seed-trivy-db）
# make -C .. ensure-tools            # 同上
# ```
#
# | 路径 | 用途 |
# |------|------|
# | `trivy` | 扫描 / SBOM / SCA |
# | `trivy-db/` | 预置漏洞库（COPY 进 base/trivy） |
# | `cosign` | 签名校验 |
# | `golangci-lint` / `gosec` / `govulncheck` | Go 质量 |
# | `jdk/` | Temurin 17（需 javac；勿从 Debian openjdk 镜像 COPY——`java.security` 会链到宿主机 `/etc/java-*-openjdk`） |
# | `jre/` | 可选运行时（无 javac） |
# | `maven/` | Maven |
# | `node/` | Node 工具链 |
# | `get-pip.py` + `pywheels/` | Python 离线 pip |
# | `composer` | composer.phar |
# | `phpunit.phar` | PHPUnit 10 |
#
# 交叉构建：`TARGET_ARCH=amd64 ./scripts/ensure-tools.sh`
