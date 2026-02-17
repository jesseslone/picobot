#!/bin/bash
set -e

PICOBOT_USER="${PICOBOT_USER:-picobot}"
PICOBOT_GROUP="${PICOBOT_GROUP:-picobot}"
PICOBOT_HOME="${PICOBOT_HOME:-/home/picobot/.picobot}"

lookup_gid() {
  awk -F: -v group_name="$1" '$1==group_name {print $3}' /etc/group
}

remap_user() {
  local target_uid="$1"
  local target_gid="$2"

  local current_uid
  current_uid=$(id -u "${PICOBOT_USER}" 2>/dev/null || true)
  local current_user_gid
  current_user_gid=$(id -g "${PICOBOT_USER}" 2>/dev/null || true)
  if [ -n "${current_uid}" ]; then
    if [ "${current_uid}" != "${target_uid}" ] || [ -n "${current_user_gid}" ] && [ "${current_user_gid}" != "${target_gid}" ]; then
      deluser "${PICOBOT_USER}" || true
      current_uid=""
    fi
  fi

  local current_gid
  current_gid=$(lookup_gid "${PICOBOT_GROUP}")
  if [ -n "${current_gid}" ] && [ "${current_gid}" != "${target_gid}" ]; then
    delgroup "${PICOBOT_GROUP}" || true
    current_gid=""
  fi
  if [ -z "${current_gid}" ]; then
    addgroup -g "${target_gid}" -S "${PICOBOT_GROUP}"
  fi

  if [ -z "${current_uid}" ]; then
    adduser -S -u "${target_uid}" -G "${PICOBOT_GROUP}" "${PICOBOT_USER}"
  fi

  chown -R "${PICOBOT_USER}:${PICOBOT_GROUP}" /home/picobot
}

if [ "$(id -u)" = "0" ]; then
  CURRENT_UID=$(id -u "${PICOBOT_USER}" 2>/dev/null || true)
  if [ -z "${CURRENT_UID}" ]; then
    CURRENT_UID=100
  fi
  TARGET_UID="${HOST_UID:-${CURRENT_UID}}"
  TARGET_GID="${HOST_GID:-$(lookup_gid "${PICOBOT_GROUP}")}"
  if [ -z "${TARGET_GID}" ]; then
    TARGET_GID=101
  fi

  remap_user "${TARGET_UID}" "${TARGET_GID}"

  exec su-exec "${PICOBOT_USER}" "$0" "$@"
fi


# Auto-onboard if config doesn't exist yet
if [ ! -f "${PICOBOT_HOME}/config.json" ]; then
  echo "First run detected — running onboard..."
  picobot onboard
  echo "✅ Onboard complete. Config at ${PICOBOT_HOME}/config.json"
  echo ""
  echo "⚠️  You need to configure your API key and model."
  echo "   Mount a config file or set environment variables."
  echo ""
fi

echo "Applying environment overrides (if provided)..."
picobot apply-env || echo "Warning: failed to apply environment overrides"

echo "Starting picobot $@..."
exec picobot "$@"
