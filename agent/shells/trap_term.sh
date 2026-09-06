#!/bin/sh
# 用于 SIGKILL 单测：忽略 SIGTERM，必须等到宽限后 SIGKILL。
n="${1:-20}"
trap '' TERM
sleep "$n"
