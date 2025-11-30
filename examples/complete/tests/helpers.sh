#!/usr/bin/env bash

MONGO_HOST="${MONGO_HOST:-localhost}"
MONGO_PORT="${MONGO_PORT:-27017}"

# ----------------------------------------
# Helper: log messages
# ----------------------------------------
log() {
    local level="${1:-INFO}"
    local msg="${2:-}"
    echo "[$(date '+%Y-%m-%d %H:%M:%S')][$level] $msg"
}

# --------------------------------------------------------------------
# mongo_eval USER PASS DB AUTH_DB JS
# DB      — база, с которой выполняем команду (например myapp)
# AUTH_DB — база для авторизации (например admin)
# JS      — код mongo
# --------------------------------------------------------------------
mongo_eval() {
    local user="$1"
    local pass="$2"
    local db="$3"
    local auth_db="$4"
    local js="$5"

    if [[ -z "$user" || -z "$pass" || -z "$db" || -z "$auth_db" ]]; then
        echo "mongo_eval: missing arguments" >&2
        return 1
    fi

    mongo \
        "mongodb://${user}:${pass}@${MONGO_HOST}:${MONGO_PORT}/${db}?authSource=${auth_db}" \
        --quiet \
        --eval "$js"
}

# --------------------------------------------------------------------
# Pretty error if a test fails
# --------------------------------------------------------------------
bats::on_failure() {
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "❌ BATS FAILURE DETAILS"
    echo "Output:"
    echo "$output"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
}