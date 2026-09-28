# L1 Node 20（_tools/node 预置）
ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM ${BASE_REGISTRY}/runtime-bookworm:latest
ENV PATH="/opt/node/bin:${PATH}"
COPY _tools/node /opt/node
WORKDIR /workspace
