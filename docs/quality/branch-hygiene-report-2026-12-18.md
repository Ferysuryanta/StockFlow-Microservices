# Remote Branch Hygiene Report — 2026-12-18

- **Status:** Proposal. **No branch has been deleted.** Deletion is a destructive Git operation and needs the project owner's explicit approval (Architecture Audit v2, M0, TD-11).
- **Baseline:** `origin/main` at `867dd03`. Data from `git fetch --prune`, `git rev-list`, `git cherry` and the GitHub pulls API.

## Inventory

"Unmerged patches" counts commits whose patch is not in `main` (`git cherry`). A squash merge makes every commit look unmerged, so squash-merged branches were also compared tree-to-tree.

| Branch | Behind / ahead of `main` | Unmerged patches | PR | Content already in `main`? | Proposal |
|---|---|---|---|---|---|
| `docs/e0-commercial-variant-review` | 14 / 0 | 0 | #9 merged | Yes (ancestor of `main`) | Delete |
| `docs/e0-enterprise-foundation-visual-review` | 20 / 5 | 0 | #8 merged | Yes (all 5 patches in `main`) | Delete |
| `docs/e0-h1-h2-visual-evidence` | 34 / 0 | 0 | #5 merged | Yes | Delete |
| `docs/e0-source-register-deduplication` | 32 / 0 | 0 | #6 merged | Yes | Delete |
| `docs/fix-readme-enterprise-section` | 30 / 0 | 0 | #7 merged | Yes | Delete |
| `feature/enterprise-enhancement-continuation` | 39 / 0 | 0 | #4 merged | Yes | Delete |
| `feature/stockflow-enterprise-single-pr` | 6 / 0 | 0 | #10 merged | Yes | Delete |
| `feature/enterprise-audit-continuation` | 49 / 40 | 40 | #3 merged (squash) | **Yes.** Branch tip tree is **identical** to squash commit `cac9032` (`git diff` empty) | Delete |
| `feature/enterprise-reverse-engineering` | 51 / 6 | 6 | #1, #2 merged | **Partly.** See below | **Archive tag, then delete** |
| `claude/gracious-feynman-76eist` | 0 / ahead (current work) | — | #11 merged | Active working branch | Keep |
| `main` | — | — | — | — | Keep |

## `feature/enterprise-reverse-engineering`: why tag before deleting

Six commits after PR #2 never reached `main` (`4511673`, `f45c76f`, `1fe8439`, `20f7e3d`, `e16a333`, `e854692`; all `docs:`). Compared with `main`:

- `second-pass-audit.md` and `repository-schema-relationship-matrix.md`: no unique lines; the content is already in `main`.
- `e0-worklog.md`: 24 unique lines; `README.md`: 4 unique lines. These are historical notes about the Inventory `000002` conflict, which was later resolved (PR #3) and then superseded by ADR-008.

**Risk if merged:** its tree predates PR #3 and would bring back the failing Inventory `000002` and the corrupted Order seed. It must never be merged.

**Proposal:** create the annotated tag `archive/feature-enterprise-reverse-engineering` at `e854692`, then delete the branch. The commits stay reachable through the tag, so nothing is lost.

## Commands (to run only after approval)

```bash
git tag -a archive/feature-enterprise-reverse-engineering e854692 -m "Archive of unmerged historical docs commits before branch deletion"
git push origin archive/feature-enterprise-reverse-engineering
git push origin --delete docs/e0-commercial-variant-review docs/e0-enterprise-foundation-visual-review docs/e0-h1-h2-visual-evidence docs/e0-source-register-deduplication docs/fix-readme-enterprise-section feature/enterprise-enhancement-continuation feature/stockflow-enterprise-single-pr feature/enterprise-audit-continuation feature/enterprise-reverse-engineering
```

GitHub can restore a deleted branch from a merged PR page ("Restore branch"), which offers a further safety net for the eight branches with merged PRs.
