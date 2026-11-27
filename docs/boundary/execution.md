# Boundary — Execution (Access plane)

Technical flow for **session start**, **join**, **terminate**, and **exec-attached** on the **Access Lambda** (`HANDLER_MODE=access`). Operator narrative: [Operator workflow §4](../guides/operator-workflow.md#4-start-session-join-exec-and-ownership). Control-plane split: [architecture.md](architecture.md).

## Session start

1. Laptop calls Access with **invoker** SigV4; **`operator`** = invoker session name.
2. Access **`Put`** row in **`boundary-sessions`**: `sessionId`, `operator`, `signer_arn`, `reason`, `target_cluster`, `deadline`, …
3. Access **`ecs:RunTask`** in target VPC (boundary task definition).
4. Access **`Update`** row with **`task_id`** / **`task_arn`** when task is running.

The **`task_id`** becomes the identity-bridge lookup key for API calls from that task. See [identity bridge](../platform/identity-bridge.md).

## Session join

1. Ownership check: invoker **`operator`** must match row.
2. Vend **Exec-scoped** STS credentials (single task ARN).
3. CLI runs **session-manager-plugin**; optional **`exec-attached`** registers SSM exec id on session row.

## Session terminate

Laptop-only; stops ECS task when running. **Exec `exit`** does not terminate the task.

## APIs (summary)

| Route family                         | Handler                   |
| ------------------------------------ | ------------------------- |
| `POST …/sessions/start`              | Create row + RunTask      |
| `POST …/sessions/join/{id}`          | Ownership + Exec creds    |
| `POST …/sessions/terminate/{id}`     | Stop task                 |
| `POST …/sessions/exec-attached/{id}` | Append `exec_session_ids` |

Contract detail: [API reference — sessions](../reference/api-reference.md#get-apiv0sessions).

## Worker (session hygiene)

Deadline, stale **`creating`**, idle reaper — [session reaper](session-reaper.md) (`HANDLER_MODE=worker`, same image).

## Related

- [Session logging](session-logging.md)
- [Storage — boundary sessions](../platform/storage.md#boundary-sessions)
