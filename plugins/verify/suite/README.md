# 套件验证

插件市场里的一个测试 Job（`suite_verify`）。发版单按套件位置传入仓库、ref 和目录。命令只读该目录的 `.shipdeck/verify.yaml`，入参里的 `command` 会被拒绝。

账号名字由空间发版策略绑定到已有凭证。运行时以环境变量注入，变量名就是契约里的名字。日志和证据摘要不写明文。

构建：`docker build -t suite_verify:latest plugins/verify/suite`
