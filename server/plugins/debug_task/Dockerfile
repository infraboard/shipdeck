# debug_task: 用于验证 docker_runner Job 调度
# 构建: docker build -t debug_task:latest .
# 本地试跑: docker run --rm -e sleep_time_second=3 debug_task:latest

FROM busybox:1.38

WORKDIR /workspace

COPY entrypoint.sh /usr/local/bin/debug_task
RUN chmod +x /usr/local/bin/debug_task

# Job 入参 sleep_time_second（秒），默认 5
ENV sleep_time_second=5

ENTRYPOINT ["/usr/local/bin/debug_task"]
