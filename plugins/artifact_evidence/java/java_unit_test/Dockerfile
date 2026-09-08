FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_unit_test/ /src/java/java_unit_test/
WORKDIR /src/java/java_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_unit_test .

FROM golang:1.25-bookworm
ENV JAVA_HOME=/opt/jre MAVEN_HOME=/opt/maven PATH="/opt/jre/bin:/opt/maven/bin:${PATH}"
COPY _tools/jre /opt/jre
COPY _tools/maven /opt/maven
WORKDIR /workspace
COPY --from=builder /out/java_unit_test /usr/local/bin/java_unit_test
ENTRYPOINT ["/usr/local/bin/java_unit_test"]
