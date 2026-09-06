# 任务执行模块

负责任务的具体执行


## 内建(Agent内置)

任务的逻辑 是 我们在task模块下开发的，用户是没办法自定义的。

+ debug_task

## 外链(Agent之外执行): 任务的执行器-runner

允许用户自定义的任务

+ docker_runner: 使用docker 来运行 用户定义的任务, 用户需要定义镜像
+ k8s_runner: 使用k8s job来运行 用户的定义的任务(Job)
+ jenkins_runner: 使用Jenkins 的job来执行, 用户需要定义Jenkins Job
+ ...

