# stateful_demo: 有状态步骤示范（exit 42 工单轮询 / 分批；exit 44 门禁）
# 构建: docker build -t stateful_demo:latest .
# 试跑: docker run --rm -e mode=ticket -e OUTPUT_ENV_FILE=/tmp/out.env stateful_demo:latest; echo $?

FROM busybox:1.38

WORKDIR /workspace

COPY entrypoint.sh /usr/local/bin/stateful_demo
RUN chmod +x /usr/local/bin/stateful_demo

ENV mode=ticket \
    max_polls=3 \
    wake_after_sec=30 \
    batch_size=100 \
    total=1000

ENTRYPOINT ["/usr/local/bin/stateful_demo"]
