# How it is tested

Every test runs against a real PostgreSQL server, never a mock: the guarantees of Kaamdar are
guarantees of the SQL it sends. Each test gets an empty schema of its own.

```
go test -p 2 ./...           # everything, a few minutes
go test -short ./...         # without the long failure tests
```

## Failures on purpose

| Test | What goes wrong | What must hold |
|---|---|---|
| `TestAKilledWorkerLosesNothing` | a worker process is killed in the middle of a job | another worker finishes the job |
| `TestNothingIsLostWhileWorkersKeepDying` | workers are stopped without warning every 50 to 200 ms, handlers fail at random | every job done, every step saved once |
| `TestWorkflowsSurviveDyingWorkers` | the same, with fan-out and join workflows | no join starts early, every join sees all results |
| `TestNothingIsLostWhenTheDatabaseDropsConnections` | every connection of a busy worker is cut every few hundred ms | every job done, every step saved once |
| `TestAHandlerIsStoppedWhenItsJobIsTakenAway` | a worker stalls past its lease and the job moves on | the old worker stops and cannot overwrite the result |
| `TestApplyFromManyProcessesAtOnce` | several processes migrate at the same moment | each migration runs once |
| `TestUpgradeFromVersionOne` | a database filled by 1.0 is migrated | old jobs, steps, keys, limits and schedules keep working |

## Races between workers

`TestWorkersNeverClaimTheSameJob`, `TestAQueueLimitHoldsForAllWorkers`,
`TestTheGroupLimitHoldsUnderConcurrentClaims`, `TestADueScheduleFiresOnce` and
`TestAUniqueKeyAddsOneJob` start many claims or inserts at once and count the outcome.

## Speed that must not come back

`TestClaimUsesTheIndexOrder` and `TestClaimLooksUpFullGroupsOnce` read the query plan of a claim
and fail if it starts sorting the backlog or counting groups once per job.

## Continuous integration

Every push runs gofmt, `go vet`, all tests with the race detector, and builds the container image.
