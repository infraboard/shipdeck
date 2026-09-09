FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_coverage/ /src/java/java_coverage/
WORKDIR /src/java/java_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_coverage .

FROM golang:1.25-bookworm
ENV JAVA_HOME=/opt/jre MAVEN_HOME=/opt/maven PATH="/opt/jre/bin:/opt/maven/bin:${PATH}"
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
COPY _tools/jre /opt/jre
COPY _tools/maven /opt/maven
WORKDIR /workspace
COPY --from=builder /out/java_coverage /usr/local/bin/java_coverage
ENTRYPOINT ["/usr/local/bin/java_coverage"]
