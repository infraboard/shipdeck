FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY python/python_sca/ /src/python/python_sca/
WORKDIR /src/python/python_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM golang:1.25-bookworm
COPY _tools/get-pip.py /tmp/get-pip.py
COPY _tools/pywheels /tmp/pywheels
RUN python3 /tmp/get-pip.py --break-system-packages --no-index --find-links=/tmp/pywheels \
 && python3 -m pip install --break-system-packages --no-index --find-links=/tmp/pywheels pip-audit \
 && rm -rf /tmp/get-pip.py /tmp/pywheels /root/.cache
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/python_sca
ENTRYPOINT ["/usr/local/bin/python_sca"]
