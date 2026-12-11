# E0 Source Evidence Matrix and Transcription Standard

**Status:** Template and working standard; source transcription remains in progress.

## 1. Required source register fields

| Field | Meaning |
|---|---|
| Source ID | Immutable source family identifier (H1, H2, etc.) |
| Source filename | Exact supplied filename, including suffix/spacing |
| Content hash | SHA-256 used to identify byte-identical copies |
| Page | PDF page number |
| Diagram title/version | Exact title/version printed on the diagram, if present |
| StockFlow working name | Project-aligned alias; never replaces Source ID |
| Review status | Not reviewed / text extracted / visual checked / reconciled |
| Reviewer/date | Audit metadata |

## 2. Entity transcription template

| Source ID | File | Page | Source entity name | Source attribute name | Marker | Evidence | Confidence | Notes |
|---|---|---:|---|---|---|---|---|---|
| H1 | exact-file.pdf | 1 | Exact label | Exact label | PK/FK/none/unclear | S/I/U | High/Medium/Low | Add observation |

Rules:
- Preserve spelling, capitalization and singular/plural exactly as shown.
- Record PK only when the PK marker or legend is visible.
- Record FK only when the FK marker or legend is visible.
- `Id` or `ID` prefixes alone do not prove primary/foreign keys.
- Do not infer SQL type, nullability, uniqueness, default, index or cascade behavior.
- If text is illegible, use `[unreadable]` and create an issue; do not guess.

## 3. Relationship transcription template

| Source ID | File/page | From entity/attribute | To entity/attribute | Connector evidence | Cardinality | Optionality | Confidence |
|---|---|---|---|---|---|---|---|
| H1 | exact-file.pdf:1 | Exact endpoint | Exact endpoint | Crow-foot / arrow / line / unclear | 1:1 / 1:N / M:N / unknown | Optional/mandatory/unknown | High/Medium/Low |

Connector lines without readable endpoints or endpoint notation are recorded as **relationship candidate — unverified**, not as confirmed cardinality.

## 4. Variant delta template

| Family | Variant A | Variant B | Delta type | Exact observed change | Source evidence | Impact |
|---|---|---|---|---|---|---|
| H1 | file-A.pdf | file-B.pdf | Entity/attribute/key/connector/lifecycle | Describe only visible difference | Page and region | Open question / decision |

Compare:
1. Added, removed and renamed entities.
2. Added, removed and renamed attributes.
3. PK/FK marker changes.
4. Relationship endpoint and cardinality changes.
5. Status, effective-date and lifecycle changes.
6. Diagram scope, title and version.
7. Apparent extraction differences caused by diagram layout.

Hash-identical PDFs need only one semantic transcription, but every duplicate filename remains in the inventory. Different hashes do not automatically mean different semantics; they require visual comparison.

## 5. Canonical mapping and adoption decision

| Source ID/entity | Source definition | Canonical concept | Target bounded context | Decision | Rationale | Open question |
|---|---|---|---|---|---|---|
| H1/Party | Source-supported definition | Party | Party Management | ADOPT/ADAPT/DEFER/REJECT | Business reason | Question |

Decision meanings:
- **ADOPT:** concept and semantics fit StockFlow with no material change.
- **ADAPT:** transferable concept, but semantics/attributes/lifecycle must change.
- **DEFER:** potentially useful but outside current validated scope or dependency order.
- **REJECT:** automotive-specific, redundant, unsupported or conflicting with StockFlow's domain model.

## 6. Evidence labels

- **[S] Source-explicit:** directly legible in the diagram or repository artifact.
- **[I] Interpretation:** reasoned interpretation of source evidence; must state rationale.
- **[P] Proposed:** StockFlow design addition, not established by source.
- **[U] Unknown:** evidence insufficient or conflicting.

## 7. E0 acceptance criteria

- All supplied PDFs have source IDs, filenames and hashes.
- Every distinct-content variant is visually compared.
- Every entity and attribute is transcribed with file/page.
- PK/FK markers and relationships are evidenced or explicitly unknown.
- Source aliases and canonical names are both preserved.
- Every relevant concept has an adoption decision and target context.
- Repository code, API, migrations, ADRs and docs are mapped to source/target concepts.
- Open questions, defects and confidence levels are recorded.
- Independent review can reproduce the findings from cited source pages.

E0 is not complete until all criteria above are satisfied.
