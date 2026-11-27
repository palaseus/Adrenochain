# Independent verifier corrections

The candidate's reference replay uses preserved canonical dumps, rejects missing or multiple coinbases, and exports PQ material only after ledger and node diagnostic agreement. The new adapter requires at least one row, checks exact key, signature, message and context sizes, and requires the C verifier to report the exact case count and exit 0. It emits results only to a newly created directory. Each actual committed input is paired with altered key, signature, digest and context rejection cases. The reference checks the classical half independently for hybrid spends.

| Preserved profile | Committed PQ inputs | Total C cases | Result |
| --- | ---: | ---: | --- |
| standard-4 | 2 | 10 | PASS |
| adversarial-2 | 2 | 10 | PASS |
| witness | 1 | 5 | PASS |

These histories belong to the retained V2 binary `96d8b1fb…`, and C verifier `74b9208f67d7fa0a7ed5b176750c08152d3edcb350adf5d901989fa460accd29`. Original results were left untouched. The archived `opt/v2ref/corrupt.py` can still treat pending verification as successful and must not be used as an authorization gate. The corrected replay plus explicit C adapter is the stage path. The ghost transaction remains incomplete without its referenced output. Shared subsidy assumptions, unsigned upstream pin and unmeasured cases prevent broader claims. No new stage-binary signature evidence was produced.
