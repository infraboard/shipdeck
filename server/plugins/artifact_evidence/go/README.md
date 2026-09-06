# Go 技术栈 · 制品证据上报插件

本目录只放 **与 Go 强相关** 的证据 Job（单测 / 覆盖率 / 代码质量 / SAST / SCA）。

**通用能力**（如镜像扫描）不在这里，见上一级 [`../image_scan`](../image_scan/)。

| 插件 | kind | 状态 | 示例工具 |
|------|------|------|----------|
| [go_unit_test](./go_unit_test/) | `unit_test` | **已实现** | `go test -json` |
| [go_coverage](./go_coverage/) | `coverage` | **已实现** | `go test -coverprofile` |
| [go_code_quality](./go_code_quality/) | `code_quality` | **已实现** | golangci-lint |
| [go_sast](./go_sast/) | `sast` | **已实现** | gosec |
| [go_sca](./go_sca/) | `sca` | **已实现** | govulncheck |

总览与构建约定：[../README.md](../README.md)
