# PHP artifact evidence plugins

Go 入口 + **PHP CLI / Composer / PHPUnit**（镜像内预装），在存在 `composer.json` 或 `phpunit.xml` 时运行并上报。

| 插件 | kind | 默认 tool | 行为 |
|------|------|-----------|------|
| `php_unit_test` | unit_test | `phpunit` | `phpunit --log-junit` |
| `php_coverage` | coverage | `phpunit` | PHPUnit Clover / Cobertura |
| `php_code_quality` | code_quality | `php_lint` | 递归 `php -l`，可选 PHPStan |
| `php_sast` | sast | `phpstan` | PHPStan 若存在，否则空 succeeded |
| `php_sca` | sca | `trivy_fs` | `composer audit` 或 `trivy fs` |

构建（在 `plugins/artifact_evidence` 目录）：

```bash
docker build --pull=false -f php/php_unit_test/Dockerfile -t plugin_php_unit_test:latest .
docker build --pull=false -f php/php_coverage/Dockerfile -t plugin_php_coverage:latest .
# php_sca 需 _tools/trivy（与 java_sca 相同）
```
