#!/bin/sh
# 用于取消路径单测：sleep N 秒，收到 SIGTERM 后以 143 退出。
n="${1:-5}"
trap 'exit 143' TERM
sleep "$n"
