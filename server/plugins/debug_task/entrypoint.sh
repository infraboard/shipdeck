#!/bin/sh
set -eu

# Job input_params 通过 docker_runner 注入为环境变量
SLEEP_SEC="${sleep_time_second:-${SLEEP_TIME_SECOND:-5}}"

# 仅允许非负整数，避免异常入参
case "${SLEEP_SEC}" in
  ''|*[!0-9]*)
    echo "invalid sleep_time_second: ${SLEEP_SEC}, fallback to 5"
    SLEEP_SEC=5
    ;;
esac

STARTED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "[debug_task] start at ${STARTED_AT}, sleep ${SLEEP_SEC}s"

sleep "${SLEEP_SEC}"

FINISHED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "[debug_task] done at ${FINISHED_AT}"

# 若挂载了 output.env，写出结果供 Job 校验
OUTPUT_FILE="${OUTPUT_ENV_FILE:-/tmp/output.env}"
if touch "${OUTPUT_FILE}" 2>/dev/null; then
  {
    echo "sleep_time_second=${SLEEP_SEC}"
    echo "started_at=${STARTED_AT}"
    echo "finished_at=${FINISHED_AT}"
    echo "status=ok"
  } > "${OUTPUT_FILE}"
  echo "[debug_task] wrote ${OUTPUT_FILE}"
fi

exit 0
