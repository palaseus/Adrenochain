# Proposed transactional persistence contract

**Decision requested.** This proposal authorizes no implementation, activation, or migration. The Stage 2 file store and the isolated XIII sync executable remain separate from XIV.

## P02. Validator-owned, generation-bound transitions

### Contract

The native validator is the sole transition producer. It evaluates a block against an immutable, generation-pinned parent view and the active profile. It verifies canonical serialization, exact genesis identity where applicable, branch ancestry, difficulty, proof of work, cumulative work, typed authorization, transaction order, outpoint uniqueness, issuance, and conservation before returning a transition. The ledger API takes an immutable validator capability rather than caller-provided state totals. Construction and issuance are package-private to the validator integration boundary. Serialized copies can be used for recovery only after their content and complete bindings are validated against the committed journal or independently reconstructed.

The transition commits the network/profile, schema version, validation-rule revision, expected active generation, expected parent block and state commitment, exact block hash and canonical bytes, derived height and cumulative work, the set of created and removed UTXOs, prior values for all removals, post-transition monetary counters, and resulting state commitment. The exact canonical commitment format requires a versioned encoding specification and vectors before storage implementation. The V2 state key is the IntentID and output index. The original witness-bearing envelope and signed transaction identifier are retained with the historical transaction. Nonspendable carrier outputs keep their historical index and never enter UTXO state.

A writer compares generations and preconditions inside its serialization boundary before writing anything visible. A stale token returns an explicit stale-generation result and leaves the active view unchanged. Applying identical data to an already published target is an idempotent success only when generation, block and resulting commitment all match the recorded terminal transition. Conflicting duplicate data fails. Readers acquire a generation-pinned snapshot and cannot combine a tip from one generation with UTXOs from another.

A single durable database batch publishes the new generation, commitment and canonical pointer alongside the corresponding state and undo metadata, or switches a pointer to fully durable shadow state. If durability is uncertain, mark the handle reopen-required and stop authoritative mutation until the generation is reconciled against durable metadata. Never retry an uncertain write solely from its returned error. A corrupt or incomplete body, delta or undo record fails closed. Independent reconstruction compares complete state including outpoint identities, amounts, locks and metadata. Comparing only supply is insufficient.

### Alternatives

- Continue with caller-owned deltas and validate shape and totals. Lowest code churn, but it leaves storage relying on caller correctness and cannot justify authoritative integration.
- Put the full consensus validator inside the storage package. Strong coupling and duplicate verification dependencies. Keeping the validation interface narrow preserves independent storage tests and permits multiple storage implementations without divergent consensus.
- Reconstruct every transition from genesis at commit time. Useful as a reference oracle, but operationally unsuitable for sustained admission. Retain it for differential verification and recovery evidence.

## P03. Immutable reorganization plans and durable bounded cursor

### Contract

A reorganization plan is a content-addressed immutable record. Its ID commits the network/profile, schema, expected active generation and tip, fork point, new tip, ordered disconnect and connect block identities, body/undo/transition commitments, and expected final chainwork and state commitment. Native fork choice must establish strictly greater validated work before plan admission. Equal work keeps the incumbent. Plan entries are stored before the active-plan descriptor becomes durable.

A single writer owns an in-progress plan. Its small mutable descriptor includes plan ID, phase, cursor index and current shadow commitment. Phases are prepared, applying disconnects, applying connects, ready to publish, published and cleanup. One bounded atomic step writes a bounded set of shadow mutations and the matching cursor together. Units of work are bounded by measured bytes and operations. If a single block requires finer units, their ordering, checksums and visibility boundaries must be specified before approval. Storage limits stop admission with an explicit operational error; they do not create a consensus rejection. A competing plan requires explicit cancellation or serialization against the current generation. Stale plans cannot take ownership.

Until publish, readers see only the old generation. Publish atomically switches the generation pointer after final commitment and expected-work checks. The plan's shadow view must reproduce exact validator results and remove/reinstate the exact outpoints. Repeated recovery resumes from the durable cursor, or discards unreachable shadow state when no publication occurred. Replaying an already applied step is a no-op only with matching plan ID, cursor and resulting shadow commitment. The old active generation and necessary records remain available until publication and safe cleanup. Cleanup is resumable, bounded and never deletes active data. Corruption, mismatch, an impossible cursor or an ambiguous write fence the handle for explicit recovery. Publication after irreversible durable pointer change is resolved by reopening and reading that pointer, never by silently undoing it.

### Alternatives

- Retain XIV's rewritten-plan journal. Delays format change but repeats work and remains component-only.
- Publish an entire reorganization in one unbounded batch. Simpler visibility, but can exceed normal memory/disk budgets.
- Roll back and then roll forward visibly. Exposes intermediate generations and complicates restart, making it incompatible with the reader invariant.

## Compatibility and verification

P02 and P03 require a new explicitly identified storage schema/profile contract for V2. Existing Schema 1 ledger and canonical file stores remain unchanged. No in-place conversion, new consensus rule, network descriptor, or activation is implied. A separate migration proposal must specify pinned source and target identities, deterministic replay into a fresh destination, equality checks, recovery, rollback and operator approval before switching authority.

Verification must cover exact and independently computed encoding vectors, alternate witness/IntentID cases, intra-block dependencies, monetary caps, and native fork choice. Race tests must cover competing writers, snapshot readers, stale generations, aborted plans, concurrent close and repeated recovery. Fault injection must interrupt before and after every durable stage, including body/undo writes, cursor updates, final publication and cleanup. Verify the final durable generation and every UTXO against a genesis replay, with deliberate corruption fixtures. Measure write bytes, memory, wall time and recovery cost across deep reorgs. Process-kill evidence is not physical power-loss qualification. Test resource exhaustion, verification under independent tooling, and compatibility with retained V1 and V2 evidence on their original identities.

**Requested selection:** approve or revise the API and persisted-state invariants independently of accepting code or migrating data. These decisions govern XIV integration only. They do not block isolated XIII, Stage 2 file-store or V2 operational qualification.

## Proposed representation and API details

Adopt the existing Schema 2 key namespace and native block and transaction encodings. Add separate transition, plan, cursor and active-generation record kinds. They must never share a Schema 1 prefix. For new record hashing use separate fixed ASCII domains, a record-format version, fixed-size network and block hashes, u32 big-endian counts and byte lengths, and u64 big-endian heights, generations, outpoint values and counters. Encode cumulative work as a minimal nonnegative big-endian byte string. An outpoint is a fixed 32-byte IntentID followed by a u32 output index. Encode a UTXO value with amount, typed lock, origin height and coinbase bit. Reject duplicate keys, noncanonical sort order, trailing bytes and overflow before allocating decoded sequences. A transition's created and removed records are sorted lexicographically by outpoint after the validator computes the net delta. The plan's entries preserve ancestry order. The plan hash commits all immutable entry commitments in that order. The cursor retains a phase, plan index and substep together with the shadow-state commitment. Terminal records bind both formerly active and resulting generations to the plan hash.

The intended call boundary has the validator return a validated transition from a parent snapshot and canonical block. Apply takes that transition and the expected generation. Its stable outcomes are Published, AlreadyPublished, Stale, OperationalLimit, InvalidRecord and ReopenRequired. Store instances accept no arbitrary implementation of a transition capability. Recovering a serialized transition checks the namespace, expected generation, replay outcome and all embedded commitments. Branch preparation uses validated transitions on an isolated parent view without authority over the active pointer. Reorganization admission recomputes the plan commitments and expected work without using advertised peer totals. Recovery first determines the durable active generation. The API must expose outcome discovery by plan ID and generation.

Limits are operational. Expose separate per-step operation and byte ceilings, number of live plans, shadow disk ceiling and retained recovery metadata ceiling. Select defaults from measurements. A configured ceiling too low for one valid block returns an explicit operational capability error. Exact vector bytes, record kind assignments, and measured defaults are implementation acceptance criteria. None changes current network behavior.
