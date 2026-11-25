# Engineering ledger

Updated for the continuation VI checkpoint on 2026-11-25. The parent revision is `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd` on `main`. The owner authorized the commit and the push to `origin/main`. `verification_commit` is the revision that contains this file. A commit cannot store its own hash, so the hash is not written here.

Readiness: PRIVATE TESTNET CANDIDATE. Production readiness: NOT_ESTABLISHED. This is not a public testnet candidate. The network in the evidence is one host and operator-configured peers.

Toolchain in this working tree: `go 1.26.6`, `toolchain go1.26.11`. The rows below that cite go1.23.12, twelve affecting vulnerabilities, or a four-second endurance run are continuation IV evidence. Current dependency, bind, and endurance facts are in `DEPENDENCY_SECURITY.md`, `RESOURCE_SAFETY.md`, and `ENDURANCE_VALIDATION.md`.

## Status

| Item | Status | Evidence |
| --- | --- | --- |
| M1 Monetary issuance | Closed for devnet policy | `applyBlock` cap. Dist A–H outstanding and coinbase totals matched inside each experiment |
| M2 Canonical identifiers | Closed | Frozen tx and PDF vectors were not changed |
| M3 Transaction authorization | Closed | Frozen sighash `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a` |
| M4 Authoritative validation | Closed for the recorded negatives | Work-sync stream negatives in `TestAdversarialWorkSync`. Header version 1 only. `applyBlock` remains the financial boundary. `ValidateBlock` still does not check signatures |
| M5 Mempool reconciliation | Closed | In-process reconcile tests. Experiment E relayed the recovered spend and a later block confirmed it on both nodes |
| M6 Persistent side branches | In-process passed | Restart indexes a valid side branch and does not adopt it. Experiment F restarts a canonical tip, not a side branch |
| M13 Multi-process validation | Recorded runs passed | Isolated non-race A–J plus adversary and network profile. Race-built children passed A–I, adversary, and profile. J's race proof is `/tmp/adreno-iv/dist-race3-j.log` |
| M10 Network profile | Closed for flag semantics | `TestNetworkProfile`. `devnet` rejects overrides. `custom` changes the digest. Unknown names fail closed. The store is not deleted |
| M11 Finality vs work | Closed | `IsBlockFinal` is confirmation depth. `GetAccumulatedDifficulty` remains the raw exponent sum and is not fork choice |
| M14 Tx relay | Closed | `/adrenochain/tx/1.0.0`. Experiment E |
| Legacy cumulative work | Fork choice is `ChainWork` | Sum of `2^D`. The raw exponent sum is not fork choice |
| Default retarget | Factor 2 evidenced | Synthetic multi-epoch tests and one mined chain with interval 4. A 2016-block mined retarget was not run |
| Miner lifecycle | Passed | `StopMining` joins the worker. Race repeat of `pkg/miner` exited 0 |
| Diagnostic state digest | Frozen | `64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203`. Not a header state root |
| Process-crash recovery | Extension, startup, and reorg SIGKILL passed | `/tmp/adreno-iv/protocol-crash.log` exit 0. Not power-loss durability |
| CleanupMemory | Disabled | Returns an error and deletes nothing |
| Repository verification | Post-fix vet and full race exited 0 | First script: `EXIT mod_verify 0`, `EXIT build 0`, `EXIT vet 1`, `EXIT test 0`, `EXIT race 1`, three fuzz exits 0, `SCRIPT_EXIT 1`. After the router, sidechain, and PDF fixes: `go vet ./...` exited 0 and `go test ./... -race` exited 0. Coverage from the pre-fix non-race stage was 72.3%. Remote CI not run. Docker image not built |

## Active residual

M9 remains: the future window is the local wall clock, not a peer median. M7, M8, and M15 remain and are not on the native `AddBlock` path. M12 is closed: Kademlia was removed and both govulncheck modes exited 0. M16 and the PDF generator race are closed by the full race exit 0. A transactional 600-second custom-profile run passed (`STEADY_ELAPSED 600s`, 136 confirmed ordinary transactions, final height 40). The mining-only devnet run to height 2892 is still on record and is not that measurement. The work-sync client still applies frames when the server's advertised work is not greater. Peer work claims are not proof. The 128-tip memory cap does not bound cumulative disk. One file is stored per block hash. Distinct side blocks are not under a cumulative quota.

## Last commands

```text
go test ./pkg/chain/ -count=1 -timeout 8m -run 'TestSameUnixSecondChildAcceptedWhenParentNanosAreLater|TestEarlierUnixSecondIsRejected|TestEarlierSiblingIsIndexedAndHeavierChildWins|TestForkChoiceReorganizesToGreaterWork|TestValidateBlockTimestampOrder|TestOrphanConnectsWhenParentArrives'
```

Exit 0 in 1.344s.

```text
go test ./tests/dist/ -count=3 -timeout 15m -run 'TestDistributedNativeNodes$/C-partition'
```

Exit 0 in 20.604s.

```text
go test ./tests/dist/ -count=1 -timeout 15m -run 'TestDistributedNativeNodes$'
```

Exit 0 in 20.277s.

```text
go test ./tests/dist/ -race -count=1 -timeout 15m -run 'TestDistributedNativeNodes$'
```

Exit 0 in 27.380s. Tips and digests are in `artifacts/hardening/verification/distributed-results-race-ah.json`.

```text
go test ./pkg/chain/ ./pkg/consensus/ ./pkg/miner/ ./pkg/sync/ -count=1 -timeout 12m
```

Exit 0. chain 23.561s, consensus 0.213s, miner 5.478s, sync 5.004s.

## Race-run canonical results

Compatible network `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`.

| Experiment | Processes | Height | Work | Tip | State digest | Outstanding |
| --- | --- | --- | --- | --- | --- | --- |
| A | 3 | 2 | 6 | `3c5151e3158014d15be4c54b60533b948610f8e166ab66d81ec43ce1fc8c7bfe` | `4b2a1f8c29591d0574fc50e2a48bd962a90cc3fbc9f85ca06af1f356e65a6a84` | 2000005 |
| B | 2 | 4 | 10 | `7099e002606c16be4ceba2e7b257c6b64d2c288eed5038a7f3848a18a7bfbdbe` | `1df4b929582c2a23d65077f71762eb9914c163c10f3a387dd1b154adc62c0601` | 4000005 |
| C | 3 | 3 | 8 | `0d999f2d38a23ba6f8e2734e1baf6a80042dc2133ecf12f85f25bb4bf1a0cad0` | `71b3112fd151aec45ec41e6bbf8418a2edd98a2afe679ca63f43ce46049e994c` | 3000005 |
| D | 2 | 3 | 8 | `4266e1aa72e33a98aebd72e64f9166bd437a03a61e47d298cc0dbe643bb545be` | `5172e718627db3a2ca6d06dd258ec0f42d9b53fabaca5c6f30c5fa9bcd6c72f3` | 3000005, coinbase paid 3001005 |
| E | 2 | 3 | 8 | `487597e69590920d80473fc33cd00108db92140dcbb6a8ede8b803a842461367` | `ebf4b56fa40ae9281c8cc2f3dda61e46d7fc482d37f69c7e370c99c966380679` | 3000005 |
| F | 2 | 3 | 8 | `6130a3d154bd70d1eccd8cbde2529e8a7d7f7ca9973f8ae0d96144748403ea9d` | `72a98f40a8978a88d26dadd4f05f506ee2f236b04c5672c5ee0cb3b1a6b3641e` | 3000005 |
| G | 1 | 2 | 6 | `3751c459eef9c0f8f800f9919013cfe657ad3941b79bcf3c7fd299a3aaa4cf3a` | `c353099a5e6e08e0f89d680fa879d735c71921f86444774d5e27a8a04e62a69d` | 2000005 |
| H local | 1 of 2 | 1 | 4 | `4ab3c8a6de6eb4c522797e94eb4c9365d568dddc4068e28b623acad629180d44` | `18ce437101b30c5a10b4fa0a56d03cae3490b3581afd529fa4c4de520a36c43c` | 1000005 |
| H foreign | 1 of 2 | 0 | 2 | `6abde709798334fc1d1fc1906970ac9b97c196d4f54d814e7c4387c93c0c833d` | `9ba769fa9e6104e796741178d26d2b4b908deccdc4b4f064b30b792116519982` | 5 |

Within A–G every node reported the same tip, work, digest, and outstanding total. H is the incompatible network and must not match.

## Continuation IV commands

`/tmp/adreno-iv/protocol-crash.log` exit 0. `/tmp/adreno-iv/dist-iv.log` exit 0, child race instrumentation false. `/tmp/adreno-iv/dist-race2.log` exit 1 on J's miner overshoot; A–I, adversary, and profile passed. `/tmp/adreno-iv/dist-race3-j.log` exit 0, J 8.89s. `/tmp/adreno-iv/dist-race3-full.log` exit 1: C-partition peer count returned within 2s; J 9.58s and the other subtests in that log passed. `/tmp/adreno-iv/dist-race-c3.log` exit 0 after `Pull` stopped dialing: C 7.56s, 7.74s, 8.09s. `/tmp/adreno-iv/dist-race4-full.log` exit 0, 80.754s, child race instrumentation true, no `DATA RACE` line. Adversary 23.17s, A 4.47s, B 3.98s, C 7.88s, D 4.35s, E 4.91s, F 4.88s, G 1.97s, H 5.82s, I 2.81s, J 9.44s, profile 3.44s. govulncheck v1.10.0 JSON exit status 3. Inventory written. `go.mod` not modified.

## Next action

Do not bump dependencies to paint the vulnerability scan green. Do not treat the 4-second endurance run or the passing dist suite as a private testnet. The next code change, if one is requested, is a classified fix for an affecting vulnerability that builds on Go 1.23.12, or an explicit decision to leave those findings open. Remote CI was not run.
