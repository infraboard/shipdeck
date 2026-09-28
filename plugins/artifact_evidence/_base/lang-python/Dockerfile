# L1 Python（pytest / coverage / ruff / bandit wheels 预装）
ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM ${BASE_REGISTRY}/runtime-bookworm:latest
COPY _tools/get-pip.py /tmp/get-pip.py
COPY _tools/pywheels /tmp/pywheels
RUN python3 /tmp/get-pip.py --break-system-packages --no-index --find-links=/tmp/pywheels \
	&& python3 -m pip install --break-system-packages --no-index --find-links=/tmp/pywheels \
		pytest coverage ruff bandit pip-audit \
	|| python3 -m pip install --break-system-packages --no-index --find-links=/tmp/pywheels pytest \
	&& rm -rf /tmp/get-pip.py /tmp/pywheels /root/.cache
WORKDIR /workspace
