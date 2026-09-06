#!/bin/sh
# stateful_demo — 有状态步骤示范（exit 42 / 可选 exit 44）
set -eu

MODE="${mode:-ticket}"
OUTPUT_FILE="${OUTPUT_ENV_FILE:-/tmp/output.env}"
WAKE_AFTER="${wake_after_sec:-30}"
CALLBACK="${_callback_token:-}"
ATTEMPT="${_attempt:-0}"
WAKE_REASON="${_wake_reason:-}"

# 从平台注入的 _state（key=value 换行）回填关键业务键
state_get() {
  key="$1"
  printf '%s\n' "${_state:-}" | sed -n "s/^${key}=//p" | head -n 1
}

if [ -z "${ticket_id:-}" ]; then
  ticket_id="$(state_get ticket_id)"
fi
if [ -z "${poll_count:-}" ]; then
  poll_count="$(state_get poll_count)"
fi
if [ -z "${cursor:-}" ]; then
  cursor="$(state_get cursor)"
fi
if [ -z "${batch_size:-}" ]; then
  v="$(state_get batch_size)"
  if [ -n "${v}" ]; then batch_size="${v}"; fi
fi
if [ -z "${total:-}" ]; then
  v="$(state_get total)"
  if [ -n "${v}" ]; then total="${v}"; fi
fi

write_output() {
  {
    for kv in "$@"; do
      echo "${kv}"
    done
    echo "_wake_after_sec=${WAKE_AFTER}"
    echo "_log_mode=rotate_progress"
    if [ -n "${CALLBACK}" ]; then
      echo "_callback_token=${CALLBACK}"
    fi
  } > "${OUTPUT_FILE}"
  echo "[stateful_demo] wrote ${OUTPUT_FILE}"
}

echo "[stateful_demo] mode=${MODE} attempt=${ATTEMPT} wake_reason=${WAKE_REASON}"

case "${MODE}" in
  ticket)
    TICKET="${ticket_id:-}"
    MAX_POLLS="${max_polls:-3}"
    POLL_COUNT="${poll_count:-0}"
    FORCE="${force_status:-}"

    if [ -z "${TICKET}" ]; then
      TICKET="WO-$(date +%s)"
      echo "[stateful_demo] create ticket ${TICKET}"
      write_output \
        "ticket_id=${TICKET}" \
        "poll_count=0" \
        "_phase=poll" \
        "_progress=0/${MAX_POLLS}"
      exit 42
    fi

    POLL_COUNT=$((POLL_COUNT + 1))
    echo "[stateful_demo] poll ticket=${TICKET} count=${POLL_COUNT}/${MAX_POLLS} force=${FORCE}"

    if [ "${FORCE}" = "rejected" ]; then
      write_output "ticket_id=${TICKET}" "poll_count=${POLL_COUNT}" "_phase=done" "_progress=failed"
      echo "[stateful_demo] rejected"
      exit 1
    fi
    if [ "${FORCE}" = "approved" ] || [ "${POLL_COUNT}" -ge "${MAX_POLLS}" ]; then
      write_output "ticket_id=${TICKET}" "poll_count=${POLL_COUNT}" "_phase=done" "_progress=${POLL_COUNT}/${MAX_POLLS}"
      echo "[stateful_demo] approved"
      exit 0
    fi

    write_output \
      "ticket_id=${TICKET}" \
      "poll_count=${POLL_COUNT}" \
      "_phase=poll" \
      "_progress=${POLL_COUNT}/${MAX_POLLS}"
    exit 42
    ;;

  batch)
    CURSOR="${cursor:-0}"
    BATCH="${batch_size:-100}"
    TOTAL="${total:-1000}"
    NEXT=$((CURSOR + BATCH))
    if [ "${NEXT}" -gt "${TOTAL}" ]; then
      NEXT=${TOTAL}
    fi
    echo "[stateful_demo] batch cursor=${CURSOR} -> ${NEXT} / ${TOTAL}"
    if [ "${NEXT}" -ge "${TOTAL}" ]; then
      write_output "cursor=${NEXT}" "batch_size=${BATCH}" "total=${TOTAL}" "_phase=done" "_progress=${NEXT}/${TOTAL}"
      exit 0
    fi
    write_output "cursor=${NEXT}" "batch_size=${BATCH}" "total=${TOTAL}" "_phase=batch" "_progress=${NEXT}/${TOTAL}"
    exit 42
    ;;

  gate)
    echo "[stateful_demo] manual gate (exit 44)"
    write_output "_phase=gate" "_progress=awaiting_approval"
    exit 44
    ;;

  *)
    echo "[stateful_demo] unknown mode: ${MODE}" >&2
    exit 1
    ;;
esac
