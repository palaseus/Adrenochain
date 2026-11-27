# NetworkDigest discrepancy

**Resolved as a profile difference.** The source Go test and independent Python calculation agree on both full digests. For both profiles the allocation is 5, subsidy 1000000, halving and supply caps are zero, target time is 12 seconds, interval 2016, difficulty bounds 1–256, and adjustment factor 2000000/1000000 in the preimage. The sole divergent field is the monetary policy name.

| Policy | SHA-256 |
| --- | --- |
| adrenochain-devnet-monetary-v1 | `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` |
| native-v2 | `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c` |

The qualified harness explicitly passes `--network native-v2` and a public 20-byte coinbase locking program. Node startup sets nativev2.Policy() and rejects custom consensus overrides for that profile. The selected program enters the genesis coinbase script and changes the exact genesis commitment, while NetworkDigest commits the policy bytes and retarget settings. The retained diagnostics and genesis marker match the native-v2 calculation. The devnet vector cannot be used to identify the qualified binary's V2 network. The corrective tree's test exercises both names and is in the new consensus test run. No identity or encoding rule was changed.

Owner review still applies to the separate possibility of different configured genesis programs sharing a policy digest. Exact local genesis validation remains required.
