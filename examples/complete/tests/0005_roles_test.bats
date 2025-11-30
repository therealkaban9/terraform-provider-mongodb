#!/usr/bin/env bats

load './helpers.sh'
load 'libs/bats-support/load'
load 'libs/bats-assert/load'

MONGO_ADMIN_USER="app_admin"
MONGO_ADMIN_PASS="AdminPass123!"
MONGO_APP_DB="myapp"
MONGO_AUTH_DB="admin"

# -----------------------
# Role tests
# -----------------------

@test "role analyticsReader has find only" {
    run mongo_eval "$MONGO_ADMIN_USER" "$MONGO_ADMIN_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.getRole('analyticsReader', {showPrivileges:true})"

    [ "$status" -eq 0 ] || fail "getRole failed: $output"

    # Собираем все действия на myapp коллекциях
    actions=$(echo "$output" | jq -r '
        [.privileges[], .inheritedPrivileges[]]
        | map(select(.resource.db=="myapp"))
        | map(.actions[])
        | flatten
        | unique
        | .[]
    ')

    # Должен быть только find
    for act in $actions; do
        [ "$act" = "find" ] || fail "analyticsReader has unexpected action: $act"
    done
}

@test "role jobProcessor has correct privileges" {
    run mongo_eval "$MONGO_ADMIN_USER" "$MONGO_ADMIN_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.getRole('jobProcessor', {showPrivileges:true})"

    [ "$status" -eq 0 ] || fail "getRole failed: $output"

    # actions на jobs коллекции
    jobs_actions=$(echo "$output" | jq -r '
        [.privileges[], .inheritedPrivileges[]]
        | map(select(.resource.db=="myapp" and .resource.collection=="jobs"))
        | map(.actions[])
        | flatten
        | unique
        | .[]
    ')

    # Должны быть find, update, remove
    for act in find update remove; do
        echo "$jobs_actions" | grep -qw "$act" || fail "jobProcessor missing $act on jobs"
    done

    # insert не должен присутствовать
    if echo "$jobs_actions" | grep -qw "insert"; then
        fail "jobProcessor should not have insert on jobs"
    fi

    # Проверка наследуемой роли read
    echo "$output" | jq -e '.roles[] | select(.role=="read" and .db=="myapp")' >/dev/null || fail "read role not inherited"
}

@test "role appServiceRole has correct privileges" {
    # Получаем роль через admin
    run mongo_eval "$MONGO_ADMIN_USER" "$MONGO_ADMIN_PASS" "$MONGO_APP_DB" "$MONGO_AUTH_DB" \
        "db.getRole('appServiceRole', {showPrivileges:true})"

    [ "$status" -eq 0 ] || fail "getRole failed: $output"

    # Извлекаем все actions для коллекции ""
    all_actions=$(echo "$output" | jq -r '
        [.privileges[], .inheritedPrivileges[]]
        | map(select(.resource.db=="myapp" and .resource.collection==""))
        | map(.actions[])
        | flatten
        | unique
        | .[]
    ')

    # Проверяем, что все привилегии присутствуют
    for action in find insert update remove createIndex dropIndex; do
        echo "$all_actions" | grep -qw "$action" || fail "appServiceRole missing $action privilege"
    done
}
