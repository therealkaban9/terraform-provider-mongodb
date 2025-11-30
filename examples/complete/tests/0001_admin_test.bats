#!/usr/bin/env bats

# -----------------------
# Admin user tests
# -----------------------

load './helpers.sh'

# Подключаем стандартные библиотеки Bats
load 'libs/bats-support/load'
load 'libs/bats-assert/load'

MONGO_USER="app_admin"
MONGO_PASS="AdminPass123!"
MONGO_APP_DB="myapp"
MONGO_AUTH_DB="admin"

@test "admin: insert works" {
    run mongo_eval "$MONGO_USER" "$MONGO_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.test_collection.insertOne({test:'admin_data'})"

    [ "$status" -eq 0 ] || fail "Insert failed: $output"
}

@test "admin: find works" {
    run mongo_eval "$MONGO_USER" "$MONGO_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.test_collection.find({test:'admin_data'}).count()"

    [ "$status" -eq 0 ] || fail "Find failed: $output"
    [ "$output" -eq 1 ] || fail "Expected count=1, got $output"
}

@test "admin: createUser works" {
    run mongo_eval "$MONGO_USER" "$MONGO_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.createUser({user:'test', pwd:'test', roles:[]})"

    [ "$status" -eq 0 ] || fail "createUser failed: $output"
}

@test "admin: dropUser works" {
    run mongo_eval "$MONGO_USER" "$MONGO_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.dropUser('test')"

    [ "$status" -eq 0 ] || fail "dropUser failed: $output"
}
