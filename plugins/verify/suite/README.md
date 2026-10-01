# 套件验证

插件市场里的一个测试 Job（`suite_verify`）。发版单按套件位置传入仓库、ref 和目录。命令只读该目录的 `.shipdeck/verify.yaml`，入参里的 `command` 会被拒绝。

账号名字由空间发版策略绑定到已有凭证。运行时以环境变量注入，变量名就是契约里的名字。日志和证据摘要不写明文。

**平台约束数据**：命令退出码。成功或失败只看退出码，不看报告里的表格。

**自主报告**：套件自己留下的文件。契约可以写 `report: 相对路径`；没写时只上传目录里的 `report.html`、`report.md` 或 `report.txt`。文件原样进对象存储。推荐自包含 HTML，Markdown 和纯文本同样可以。没有这份文件时证据只记「这次没有报告」，过程看插件任务终端。本插件不另画一版页面。

构建：`docker build -t suite_verify:latest plugins/verify/suite`
