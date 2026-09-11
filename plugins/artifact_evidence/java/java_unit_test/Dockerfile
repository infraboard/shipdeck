FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_unit_test/ /src/java/java_unit_test/
WORKDIR /src/java/java_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_unit_test .

# 需要 javac：原 _tools/jre 无编译器。apt 装 OpenJDK 17，Maven 用仓库内缓存。
FROM golang:1.25-bookworm
ENV MAVEN_HOME=/opt/maven PATH="/opt/maven/bin:${PATH}"
RUN apt-get update && apt-get install -y --no-install-recommends openjdk-17-jdk-headless \
	&& rm -rf /var/lib/apt/lists/* \
	&& JAVA_DIR="$(dirname "$(dirname "$(readlink -f "$(which javac)")")")" \
	&& ln -sfn "$JAVA_DIR" /opt/jdk \
	&& echo "JAVA_HOME=/opt/jdk" >> /etc/environment
ENV JAVA_HOME=/opt/jdk
ENV PATH="/opt/jdk/bin:/opt/maven/bin:${PATH}"
COPY _tools/maven /opt/maven
WORKDIR /workspace
COPY --from=builder /out/java_unit_test /usr/local/bin/java_unit_test
ENTRYPOINT ["/usr/local/bin/java_unit_test"]
