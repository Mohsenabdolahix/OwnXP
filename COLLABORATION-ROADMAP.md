# FocusDesk — Collaboration architecture (proposed, not implemented)

## Decision
Local-first desktop remains usable without any account. Google OAuth for personal Calendar and Drive is a separate integration, not team authentication or synchronization. Do not synchronize live SQLite files via shared drives. Use a hosted HTTPS API and PostgreSQL for team workspaces. Keep an isolated SQLite cache per account/workspace on each authorized device. No network listener beyond loopback in the current release.

## Release order
- 0.8 Connected Workspace: session-scoped Google OAuth, explicit calendar publishing and Drive backups (implemented preview).
- 0.9 Collaboration Foundation: user identity, organization, team/workspace, invitations, membership, project ACL, audit trail; deploy a staging server. Introduce normalized data and migrate snapshots with backups and verification.
- 0.10 Multi-device Sync: incremental pull and idempotent push, offline queue, conflict resolution, permissions-aware cache and device revocation.
- 0.11 Team Execution: shared Kanban, assignment, mentions, comments, notifications, team reporting and shared planner; web client and responsive mobile UI.
- 0.12 Cognitive Engine: advanced prioritization, recurrence, critical path, analytics and optional local AI.
- 1.0: production security, load, migration, accessibility, recovery and usability gates.

## Domain model (proposed)
users(id, identity_provider, subject); organizations(id); organization_members(org_id,user_id,role); workspaces(id,org_id,kind); memberships(workspace_id,user_id,role,status); invitations(id,workspace_id,recipient,role,token_hash,expires_at,accepted_at); projects(id,workspace_id,...); project_grants(project_id,user_id,role); tasks(id,workspace_id,project_id,assignee_id,version,...); milestones; task_dependencies; subtasks; knowledge_pages; knowledge_blocks; comments; attachments; audit_events; sync_changes; devices; notification_preferences. Every shared entity has a workspace identifier. Use composite foreign keys to prevent cross-tenant references, server-side authorization for all reads/writes and row-level policies as defense in depth. Personal notes and focus sessions never automatically enter a team workspace. Guest access explicitly limited to granted projects. No client role claim is trusted. Role changes and membership revocations audited.

## Role matrix (initial design)
| Permission | Owner | Admin | Member | Guest | Viewer |
|---|---|---|---|---|---|
| Read permitted project | Yes | Yes | Yes | Granted only | Granted only |
| Create/edit tasks | Yes | Yes | Allowed projects | Explicit limited grant | No |
| Comment | Yes | Yes | Yes | Explicit grant | No |
| Invite members | Yes | Yes (bounded) | No | No | No |
| Manage permissions | Yes | Yes (not owner) | No | No | No |
| Delete workspace/transfer ownership | Yes | No | No | No | No |

## Sync protocol (proposed)
Each offline mutation has an operation UUID, target workspace/entity, base version, and payload. Server authenticates current membership, validates permissions and constraints, then applies mutation transactionally and appends an ordered change event. Retried operation UUIDs return the recorded result. Pull uses opaque cursors and filters access. Stale base versions return conflicts; user resolves competing edits instead of silent overwrite. Deletes use tombstones. Never merge whole workspace snapshots across users. Permission loss blocks subsequent server operations immediately; local cache purge occurs when next connected, and previously exported/offline data cannot be remotely guaranteed erased. Store sensitive cached data encrypted with platform-protected keys in the production release. Backups must preserve identifiers and be tested for recovery.

## Acceptance gates
Cross-tenant reads/writes fail; guest cannot access another project; viewer cannot mutate; invite token expires and is single-use; offline retries are idempotent; conflicting edits surface; revoked user cannot push; audit events capture membership and destructive changes; reconnect after outage restores queue; personal notes excluded from team sharing; recovery tests preserve prior data. Threat model and security review required before real team deployment.
