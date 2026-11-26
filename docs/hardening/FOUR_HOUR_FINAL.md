# Four-hour consolidated qualification — final reconciliation

This record concerns only `/tmp/adreno-tx-endurance.KHfYoV`, started 2026-11-25 13:35:29 America/Chicago. Earlier `Vl4AKH` (native dependency defect) and `o3IYEq` (harness failure) remain separately retained; no partial time was transferred. The primary stdout log is `/tmp/adreno-ix-four-hour-consolidated.log`; the experiment’s own full `run.log` is preserved in `artifacts/hardening/verification/endurance/ix-14400/`.

## Execution, source and cleanup

Actual steady interval: **13:35:31 to 17:35:32 CST**, measured by monotonic uptime as **14,402 seconds**, target 14,400. Wall timestamps are second-granularity; monotonic sampling/truncation can differ by a second. Final drain and analysis finished around 17:36. `exit-status.json` records `exit_status:0, completed:true`. Continuation X checked that recorded harness PID 2973865, nodes 2973948/2983680/3026166 and workload 2974105 were absent. Restarted original node PIDs are separately retained in the run log. A later absence check is evidence of process exit, not a reconstruction of exact shutdown timing. Original cleanup had no separate process-wait result; the strengthened future harness adds one.

Run broad source identity: `135b39bed0d3092a6c05fe5034e4e87ee2eeca8662c6032fee9aff6e6b8331b3`. Native binary SHA-256: `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. Workload SHA-256: `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120`. Both were copied read-only before the experiment. Go 1.26.11, linux/amd64, CGO=1, `-trimpath -buildvcs=false`. The current native/workload dependency closures and clean rebuilds are checked separately; HEAD remains a dirty-tree base rather than an executable identity.

Profile: custom retarget interval 2, factor 4, target 10 seconds; 2-second workload attempts, seed 20261124, amount 1000, fee 546, minimum 2,000 steady confirmations, drain ceiling 600 seconds. NetworkDigest `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`. The long-lived harness continued outside the coding-agent session. Retained contents match the run manifest for native/workload inputs; records cannot independently prove the absence of every operator action or environmental intervention.

## All transaction dispositions

6,001 constructed/submitted/accepted unique workload identifiers, initially rejected 0. Steady snapshot: 5,991 confirmed, 7 pending and 3 absent. Final: 5,998 canonical, zero pending/in node0 mempool, 3 contextual rejections. Lifecycle: 5,994 confirmed + 4 reconfirmed + 3 rejected = 6,001. All 54,038 unique `(node, session, sequence)` event identities were checked; replicated observations are not additional transactions. `transaction-dispositions.json` lists every identifier and its canonical block or exception proof.

| Rejected transaction | Missing input parent/index | Evidence |
| --- | --- | --- |
| `3ef8b7b0bd29fedc319f417a9bb09efca467ae355aa5b94de7bec7bcb7fb760b` | `c657d7912e3ffc1c47d2de437f690f8d7fa90c4e7d37133096e4bee6697aaccf:0` | Exact rejection reason names this input; parent exists in retained losing-branch records and never in final canonical history |
| `57569ff9368f79d68a4516d40296a9609278daa24b98c4edf0024eb7ed339110` | `8e63ea4823534e390dd6963262046b11f59c5cb7a2c3ec7b7e23e57f5709babd:0` | Exact rejection reason names this input; parent exists in retained losing-branch records and never in final canonical history |
| `fd73bac2ae90bfcc34f0f62286d43203388716dc065808fe582a750134aa92fc` | `568bc8e3f4f68a7029fab27cd0cf68be279a46983e2e71268a94e07f055a7d78:1` | Exact rejection reason names this input; parent exists in retained losing-branch records and never in final canonical history |

These are actual missing-input rules: the source output does not exist in the adopted history. A generic rejection label was not enough. The third spend depends on the losing deliberately conflicting transaction; the other two spend losing-branch coinbase outputs. Reconstructing/signing another spend cannot make those parents canonical.

| Reconfirmed transaction | Native node0 event sequence |
| --- | --- |
| `045e49bbda16f4afcb0e9b08fac696a1a11eae8666c40d25b2139d1d1c98c124` | confirmed 2026-11-25T19:35:33.901120144Z → displaced 2026-11-25T19:36:01.165666104Z → recovered 2026-11-25T19:36:01.168288252Z → confirmed 2026-11-25T19:36:13.306436188Z |
| `6fd6240e79d53eb0b8fac1e66cb5fe99988e2be5cf5aeeb7cee3814f5ee442f9` | confirmed 2026-11-25T19:35:40.431838967Z → displaced 2026-11-25T19:36:01.165696217Z → recovered 2026-11-25T19:36:01.168297911Z → confirmed 2026-11-25T19:36:13.30651058Z |
| `b4759b74b90bad2c076678892cd11eaea7eec38fbcbc1d8b26d0cb4d16feb98f` | confirmed 2026-11-25T19:35:58.29919712Z → displaced 2026-11-25T19:36:01.165714897Z → recovered 2026-11-25T19:36:01.168302432Z → confirmed 2026-11-25T19:36:13.306517323Z |
| `37ea1524ff8040e48ab530373b8517579008b32a716811d53c67bb0cafd5c46b` | confirmed 2026-11-25T19:35:58.299143078Z → displaced 2026-11-25T19:36:01.16570865Z → recovered 2026-11-25T19:36:01.168293234Z → confirmed 2026-11-25T19:36:13.306469715Z |

Each has actual former noncanonical block membership plus final canonical block membership, not merely a recovered label. Signed workload bodies and per-node events are retained in the separately archived public raw evidence.

Extra ordinary canonical transaction: `31dcf169875da291d05e857daf77fdc39f6dfcd4df7e11c2b413140f4ca0bf54`, the winning node2 conflict. It spends `1638d6548f46a2e942fbcf24313fab88fcb546dfdad17de9e804d50a362ce196:0`, pays 1001 plus fee 546. Node0 rival `568bc8e3f4f68a7029fab27cd0cf68be279a46983e2e71268a94e07f055a7d78` is not canonical. Thus 5,998 confirmed workloads + 1 winning conflict = 5,999 ordinary canonical transactions.

## Independent monetary and protocol replay

Python independently traversed each node’s own chainstate marker and 539 canonical records, recomputed transaction/block identifiers, Merkle commitments, proof-of-work, cumulative work, every retarget, every input/output and exact UTXO state. It imports only the independent Python reference, no production Go monetary helper. A separate native startup replay on disposable key-free copies of all three stores revalidated native acceptance/signatures and matched the same states. Original stores were not modified.

Authorized subsidies = genesis 5 + 538 × 1,000,000 = **538,000,005**. Fees **3,275,454** move existing value. Coinbase payments **541,275,459** = authorized subsidies + fees. Outstanding value **538,000,005**, UTXOs **6,538**. Every subsidy and fee was claimed in this history; no unclaimed difference remains. General protocol rules allow post-genesis underclaim: unpaid subsidy is not created and unpaid fees are not recreated. The observed full-claim identity must not be substituted for that general ceiling rule.

No nonexistent/double-spent canonical input, duplicate identifier/output, input/output/fee overflow or unauthorized coinbase was found. Python uses unbounded integers with explicit uint64 field/sum checks. Final replayed UTXOs, amounts, scripts, coinbase flags and creation heights exactly match the original native node0 diagnostic and each reconstructed native node state.

## Final distributed state and faults

All independently replayed retained stores agree: height **538**, tip `00000189770f27520023dd65aca7f091f3b283664f4a142d9a961360707808e2`, work **13804852568**, difficulty **23**, diagnostic digest `749f3711d8b21a8e9578fee4cb59cb6c3b484e397a93ee4464894ea0e3032bc2`, and the custom NetworkDigest above. This digest is a local executed-state comparison commitment; block headers do not enforce a state root.

Only node0’s full live final diagnostic was originally retained. Original script captured/compared all live tips and digests but did not save node1/2 snapshots. Their separately retained markers/records now support retrospective native and independent Python equality. This must not be described as original live per-node snapshots or proof of their exact final mempools. Future runs save all three snapshots.

Actual scheduled events: partition node2 at 2s (zero peers), equal-work distinct histories, heal 30s, node1 clean restart 200s, second node2 partition 500s (zero peers), heal 560s, node2 restart 1200s. The first competing tips were `00000893e9db796f729ffa2f0bbd6f847257148dcb58c26a12843252cce8e03b` and `000007392fdd3783a52d7bf3e08cd0f75332eb78a94fe281700d219d9023a91d`, each height 20, difficulty 19, cumulative work 873816. Final work exceeds both. The winning history includes node2’s conflict and displaced node0’s dependent spend. Event timelines prove actual recovery and reconfirmation.

Node1 peer ID `12D3KooWCxfgJQNygf7uPG1qg7XWDHTq3jUAS7DWWX8TFcuQHyfb` and node2 `12D3KooWC6nQBErixzTTDsHdh5qSEcFRFvokQxTiYfMwhF6VTDmX` persist across their restart logs. Tip sampling sees disagreement at 10–40s and 550–570s, and a later transient 13753–13763s. First post-heal matching sampled tips occur within about 10s of each heal; sampling is not an exact bound on every peer’s message latency. The node0 reconfirmations occur approximately 12.14s after the recorded displacement. This is loopback operation, not geographic or independent-operator evidence.

## Preservation

Compact evidence is in `artifacts/hardening/verification/endurance/ix-14400/`, with `SHA256SUMS`. The sanitized raw archive is `artifacts/hardening/archives/ix-14400-public.tar.gz`; `raw-evidence.json` records its hash and every included file. It includes canonical/side histories, public signed transactions and lifecycle/network logs, but excludes all peer/wallet keys and executable binaries. Chain records remain in this separate ignored archive, not ordinary checkpoint files. Back up this archive/package to owner-controlled durable storage before clearing the host. No remote/off-host archival was performed. Original temporary stores and failed experiments remain intact.

Detailed resource and retarget findings are in [RESOURCE_ANALYSIS_X.md](RESOURCE_ANALYSIS_X.md). All acceptance conclusions are bounded to this source/binary and experiment.
