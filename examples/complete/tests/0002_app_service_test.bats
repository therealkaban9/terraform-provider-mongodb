#!/usr/bin/env bats

load './helpers.sh'

# Подключаем стандартные библиотеки Bats
load 'libs/bats-support/load'
load 'libs/bats-assert/load'

# -----------------------
# app_service tests
# -----------------------
MONGO_APP_SERVICE_USER="app_service"
MONGO_APP_SERVICE_PASS="ServicePass123!"
MONGO_APP_SERVICE_DB="myapp"
MONGO_APP_SERVICE_AUTH_DB="myapp"

@test "app_service: insert works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.insertOne({name:'John', email:'john@example.com'})"

    [ "$status" -eq 0 ] || fail "Insert failed: $output"
}

@test "app_service: update works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.updateOne({name:'John'}, {\$set:{email:'new@example.com'}})"

    [ "$status" -eq 0 ] || fail "Update failed: $output"
}

@test "app_service: find works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.find({name:'John'}).count()"

    [ "$status" -eq 0 ] || fail "Find failed: $output"
    [ "$output" -eq 1 ] || fail "Expected 1 document, got $output"
}

@test "app_service: delete works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.deleteOne({name:'John'})"

    [ "$status" -eq 0 ] || fail "Delete failed: $output"
}

@test "app_service: createIndex works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.createIndex({email:1})"

    [ "$status" -eq 0 ] || fail "createIndex failed: $output"
}

@test "app_service: dropIndex works" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.users.dropIndex('email_1')"

    [ "$status" -eq 0 ] || fail "dropIndex failed: $output"
}

@test "app_service: cannot create user" {
    run mongo_eval "$MONGO_APP_SERVICE_USER" "$MONGO_APP_SERVICE_PASS" \
        "$MONGO_APP_SERVICE_DB" "$MONGO_APP_SERVICE_AUTH_DB" \
        "db.createUser({user:'test', pwd:'test', roles:[]})"

    [ "$status" -ne 0 ] || fail "Expected failure, but createUser succeeded!"
}
