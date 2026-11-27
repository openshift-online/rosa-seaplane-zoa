# Boundary (sessions)

Ephemeral **ECS Fargate** shell in the target VPC — entry point for all operator work. No laptop `kubectl`.

| Document                                            | Audience                       |
| --------------------------------------------------- | ------------------------------ |
| [Operator workflow](../guides/operator-workflow.md) | SRE end-to-end                 |
| [Architecture](architecture.md)                     | Control plane, SSM, lifecycle  |
| [Execution](execution.md)                           | Access Lambda session APIs     |
| [Identity bridge](../platform/identity-bridge.md)   | Task id → operator (API plane) |
| [Session logging](session-logging.md)               | CloudWatch Exec forensics      |
| [Session reaper](session-reaper.md)                 | Deadline, idle, stale creating |
| [Container image](container-image.md)               | `zoa-boundary` image           |

Inside the boundary: [Trusted Actions](../trusted-actions/README.md), [Break-glass](../break-glass/README.md).
