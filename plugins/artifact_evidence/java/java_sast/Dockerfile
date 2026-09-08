FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_sast/ /src/java/java_sast/
WORKDIR /src/java/java_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_sast .

FROM golang:1.25-bookworm
ENV JAVA_HOME=/opt/jre PATH="/opt/jre/bin:${PATH}"
COPY _tools/jre /opt/jre
WORKDIR /workspace
COPY --from=builder /out/java_sast /usr/local/bin/java_sast
ENTRYPOINT ["/usr/local/bin/java_sast"]
