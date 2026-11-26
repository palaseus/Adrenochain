# Independent protocol reference

`tools/protocolref/adreno_ref.py` reimplements the encodings and digests below without importing the Go packages. `pkg/chain/protocol_vectors_test.go` loads `testdata/protocol/vectors-v1.json` and `testdata/protocol/retarget-sim-v1.json` and compares them with the production functions. Regenerating the JSON is done by running the Python tool. The tool exits before writing if a frozen digest does not match.

This is an internal check written in the same program. It is not an external audit.

## Frozen and observed values

Do not replace these because a new implementation prints something else.

- Sighash `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a`
- Diagnostic state digest `64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203`
- Observed devnet NetworkDigest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`
- Observed custom endurance NetworkDigest `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`

The custom digest is an observation of one configuration, not a second devnet constant.

## Properties the reference covers

- Canonical transaction bytes, including a nil input, which is structurally invalid.
- Signature preimage and transaction identifier.
- Block header bytes and block identifier.
- Merkle nodes as SHA-256 of the transaction identifier, then SHA-256 of left concatenated with right. A single hash, not a double hash. An odd level duplicates the last identifier only when the adjacent pair is not already identical.
- Proof-of-work target `2^(256-D)` and an exclusive comparison. Equality fails.
- Work `2^D`.
- Retarget integer shift, including the factor encoded as a rational with denominator 1_000_000.
- Monetary policy bytes and NetworkDigest.
- State digest bytes.
- Subsidy arithmetic for the devnet schedule.

Vectors include accepted and rejected cases. Expected rejection is a category string where the Python tool has one. Disposable fixtures are not production keys.

Transaction version other than 1 is rejected by `Transaction.IsValid`. Header version other than 1 was already rejected. Duplicate inputs in one transaction are rejected before signature checks. `CalculateFee` by itself can count a duplicated input twice; block acceptance still rejects that transaction later. That split is recorded, not treated as an authorization to spend twice.