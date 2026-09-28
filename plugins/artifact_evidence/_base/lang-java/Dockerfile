# L1 Java 17 + Maven（全部来自 _tools，禁止构建期 apt 拉 openjdk）
# 先：./scripts/ensure-tools.sh  （需 jdk/bin/javac，勿用仅 JRE）
# build: docker build --pull=false -f _base/lang-java/Dockerfile -t registry.cn-hangzhou.aliyuncs.com/godev/lang-java:17 .

ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM ${BASE_REGISTRY}/runtime-bookworm:latest
ENV JAVA_HOME=/opt/jdk
ENV MAVEN_HOME=/opt/maven
ENV PATH="/opt/jdk/bin:/opt/maven/bin:${PATH}"
COPY _tools/jdk /opt/jdk
COPY _tools/maven /opt/maven
WORKDIR /workspace
