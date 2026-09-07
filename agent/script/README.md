# 脚本执行器

首先实现一个自己版本的 脚本执行器

核心功能:
+ 支持workspace, 固定工作目录
+ 制定脚本路径，可以直接执行, 脚本存放的路径是可以配置, 默认是 shells 目录
+ 脚本输入是 环境变量(环境变量有比较好的隔离性, 脚本的编写逻辑要清晰)
+ 输出到制定 文件(环境变量文件)
+ 执行过程中的日志
+ debug.sh, 生产调试脚本, 基于改脚本，可以重复执行(记录执行中的参数，方便回放)
+ assets 资源目录, 支持把资源目录copy到workspace供 脚本使用
+ SharedDir：Pipeline=`shared/<pipeline_task_id>`；独立 Job=`shared/job/<task_id>`；终态可由控制面下发 WorkspaceGC 删除（见 `server/flow/pipeline/WORKSPACE_AFFINITY_DESIGN.md`）
+ CacheDir：默认 `cache/ns/<namespace>/`（`cache_dir_prefix`）；BuildKit 与语言包缓存，**不**随 WorkspaceGC；可用 `MSG_TYPE_CACHE_PRUNE` / `POST …/cache/prune` 清理；见 `plugins/container/image_build/BUILD_CACHE_DESIGN.md`
+ ...
