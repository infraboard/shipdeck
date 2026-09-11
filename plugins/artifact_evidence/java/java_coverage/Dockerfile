FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_coverage/ /src/java/java_coverage/
WORKDIR /src/java/java_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_coverage .

# 需要 javac + git（增量覆盖）：apt OpenJDK 17 + 仓库内 Maven。
FROM golang:1.25-bookworm
ENV MAVEN_HOME=/opt/maven PATH="/opt/maven/bin:${PATH}"
RUN apt-get update && apt-get install -y --no-install-recommends openjdk-17-jdk-headless git ca-certificates \
	&& rm -rf /var/lib/apt/lists/* \
	&& JAVA_DIR="$(dirname "$(dirname "$(readlink -f "$(which javac)")")")" \
	&& ln -sfn "$JAVA_DIR" /opt/jdk
ENV JAVA_HOME=/opt/jdk
ENV PATH="/opt/jdk/bin:/opt/maven/bin:${PATH}"
COPY _tools/maven /opt/maven
WORKDIR /workspace
COPY --from=builder /out/java_coverage /usr/local/bin/java_coverage
ENTRYPOINT ["/usr/local/bin/java_coverage"]
