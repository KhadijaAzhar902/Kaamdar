# Upgrading from 1.0 to 2.0

2.0 adds to 1.0 and removes nothing. Programs that use the Go package, the HTTP API or the command
line keep working without changes.

## Steps

1. Back up the database.
2. Run `kaamdar migrate` with the 2.0 binary. It applies migrations 11 to 19 and can run while 1.0
   workers keep working.
3. Restart the servers and workers with 2.0, one at a time.

A 2.0 process refuses to start on a database that has not been migrated, and says so. A 1.0
worker keeps working on a migrated database while you restart the others: a 1.0 binary was run
against a 2.0 database and finished jobs added by both versions. `TestUpgradeFromVersionOne`
checks that jobs, steps, unique keys, limits and schedules written by 1.0 work after the
migration.

## What the migration does to a busy database

Most migrations add tables or columns without reading the jobs. Two read the whole `jobs` table
while holding a lock:

| Migration | What it does | Lock | On 2 million jobs |
|---|---|---|---|
| 0012 | allows the new `waiting` state | reads and writes wait | 1.5 s |
| 0017 | indexes running jobs by group | writes wait | 0.6 s |

Measured on the laptop of [performance.md](performance.md) with the table in memory. Requests
and workers wait for the lock and then carry on; nothing fails. With tens of millions of jobs,
migrate at a quiet time, or lower `--keep` first so that fewer finished jobs are kept.

## While old and new workers run side by side

- Jobs that wait for other jobs, sleeping jobs and signals need 2.0 workers. Start using them once
  every worker runs 2.0.
- 1.0 workers do not know limits per group and would ignore them. Set `max_per_group` after the
  upgrade.
- 1.0 workers do not appear on the Workers page.

## Things that look different

- A job can be in the new state `waiting`. Code that lists every state should know it.
- `kaamdar stats` has a SETTINGS column. Scripts that read its output by position need a look.
- Unknown paths under `/api/` answer with JSON 404 instead of a web page.
- Changes are written to the audit log, a new table that grows with every change made by hand.
- `kaamdar worker` opens `--concurrency` plus 4 database connections instead of one per processor.
  Check that the sum over all workers fits the server's `max_connections`.

## Going back

The migrations only add, so a 1.0 binary still runs on a 2.0 database, as long as no job uses
the new features. Jobs in the `waiting` state would never start under 1.0. There is no migration
back; restore the backup if you need the old schema.
