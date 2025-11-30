#!/usr/bin/env bats

# -----------------------
# Admin user tests
# -----------------------

load './helpers.sh'

# Подключаем стандартные библиотеки Bats
load 'libs/bats-support/load'
load 'libs/bats-assert/load'

# -----------------------
# job_processor tests (write access on jobs, read-only on others)
# -----------------------
MONGO_JOB_USER="job_processor"
MONGO_JOB_PASS="JobPass123!"
MONGO_JOB_DB="myapp"
MONGO_JOB_AUTH_DB="myapp"

@test "job_processor: find on jobs works" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.jobs.find().count()"

    [ "$status" -eq 0 ] || fail "Find on jobs failed: $output"
}

@test "job_processor: insert on jobs fails (no permission)" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.jobs.insertOne({status:'new'})"

    [ "$status" -ne 0 ] || fail "Insert on jobs should fail for job_processor, but it succeeded!"
}

@test "job_processor: update on jobs works" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.jobs.updateOne({status:'pending'}, {\$set:{status:'processing'}})"

    [ "$status" -eq 0 ] || fail "Update on jobs failed: $output"
}

@test "job_processor: delete on jobs works" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.jobs.deleteOne({status:'done'})"

    [ "$status" -eq 0 ] || fail "Delete on jobs failed: $output"
}

@test "job_processor: read-only on users collection (find works)" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.users.find().count()"

    [ "$status" -eq 0 ] || fail "Read (find) on users failed: $output"
}

@test "job_processor: cannot insert into users" {
    run mongo_eval "$MONGO_JOB_USER" "$MONGO_JOB_PASS" \
        "$MONGO_JOB_DB" "$MONGO_JOB_AUTH_DB" \
        "db.users.insertOne({name:'Test'})"

    [ "$status" -ne 0 ] || fail "Insert into users should fail for read-only role!"
}
