# Decisions — 2026-11-28

1. Preserve v0.10 as a separate baseline. Deliver v0.11 as a new source/package, without editing any user database.
2. User authorized implementation following design research. Prioritize a coherent dashboard/focus slice over the previous proposed translator-first sequence.
3. Use original lightweight CSS/SVG rather than a framework or 3D engine migration. This is a functional cinematic interface, not a claim to fully recreate film VFX.
4. Add Command while retaining Orbit/Midnight/Studio and existing preferences. Existing users choose Command explicitly in Personalize & settings; new workspaces default to it.
5. Effects is a separate persistent preference; retain unknown appearance fields for forward compatibility.
6. Timers remain authoritative in the existing focus model, with no automatic task completion. Session log remains explicit and idempotent.
7. Remove user-specific seed records from the new distribution defaults. Existing databases/JSON formats remain compatible. Fictional preview data is isolated and labeled; prior releases remain available.
8. Team capabilities, Google OAuth and translator are not upgraded in this slice. No deployment/public sharing was performed.
9. Next visual refinements should follow owner feedback on the runnable release, especially on Windows/Surface; do not equate reference popularity with demonstrated daily usability.
10. Cycle 0 adds observable local diagnostics before more product features. Automated checks may report font/data/storage/backend readiness, but Windows notification delivery remains a separate manual test.
11. A source UI test must be able to target the freshly generated `app.html`; testing only the last compiled executable can hide changes when a Go compiler is unavailable.
12. Separate database schema version from workspace JSON version. Schema 2 is infrastructure-only; the user payload stays version 1 to avoid a gratuitous data rewrite.
13. Recovery is explicit and local. Every restore creates a `before-restore` point and uses optimistic revision checks; recovery points do not replace exported backups.
14. Keep at most 20 recovery points and 30 revision-history entries. This bounds database growth while preserving multiple rollback paths.
