#!/usr/bin/env bats

# -----------------------
# Admin user tests
# -----------------------

load './helpers.sh'

# Подключаем стандартные библиотеки Bats
load 'libs/bats-support/load'
load 'libs/bats-assert/load'

# -----------------------
# analytics_user tests (read-only)
# -----------------------
MONGO_ANALYTICS_USER="analytics_user"
MONGO_ANALYTICS_PASS="AnalyticsPass123!"
MONGO_ANALYTICS_DB="myapp"
MONGO_ANALYTICS_AUTH_DB="myapp"

@test "analytics_user: find works" {
    run mongo_eval "$MONGO_ANALYTICS_USER" "$MONGO_ANALYTICS_PASS" \
        "$MONGO_ANALYTICS_DB" "$MONGO_ANALYTICS_AUTH_DB" \
        "db.users.find().count()"

    [ "$status" -eq 0 ] || fail "Find failed: $output"
}

@test "analytics_user: insert is forbidden" {
    run mongo_eval "$MONGO_ANALYTICS_USER" "$MONGO_ANALYTICS_PASS" \
        "$MONGO_ANALYTICS_DB" "$MONGO_ANALYTICS_AUTH_DB" \
        "db.users.insertOne({name:'Test'})"

    [ "$status" -ne 0 ] || fail "Insert should fail for read-only user!"
}

@test "analytics_user: update is forbidden" {
    run mongo_eval "$MONGO_ANALYTICS_USER" "$MONGO_ANALYTICS_PASS" \
        "$MONGO_ANALYTICS_DB" "$MONGO_ANALYTICS_AUTH_DB" \
        "db.users.updateOne({name:'Test'}, {\$set:{x:1}})"

    [ "$status" -ne 0 ] || fail "Update should fail for read-only user!"
}

@test "analytics_user: delete is forbidden" {
    run mongo_eval "$MONGO_ANALYTICS_USER" "$MONGO_ANALYTICS_PASS" \
        "$MONGO_ANALYTICS_DB" "$MONGO_ANALYTICS_AUTH_DB" \
        "db.users.deleteOne({name:'Test'})"

    [ "$status" -ne 0 ] || fail "Delete should fail for read-only user!"
}
