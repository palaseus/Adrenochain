# Network fault harness

The harness is `tools/faultproxy`. It is a userspace TCP relay. It accepts a loopback connection and dials a loopback upstream. It can delay each forwarded chunk, drop chunks with a deterministic per-seed rate, and pause forwarding in both directions until resumed.

`TestProxyDelayLossAndPauseStayOnLoopback` covers a 20 millisecond delay, a 1000-permille drop, and a pause that holds bytes until resume. `TestShouldDropIsDeterministic` checks the loss function. The tool refuses an upstream that is not loopback. It does not change system network settings and it does not need extra privileges.

This is not kernel packet loss, not `netem`, not bandwidth limiting, not an asymmetric route, and not a test on the public internet. Dropped chunks are application reads, not IP packets.

## Scenario matrix

The matrix below was not executed against native node processes in this continuation. A one-hour transactional run was already using the host. Starting more miners beside it would have changed that measurement. The statuses are the harness status, not a claim that Adrenochain survived the fault.

| Scenario | Method available | Executed against native nodes |
| --- | --- | --- |
| A Latency | proxy `--delay` | NOT_RUN |
| B Chunk loss | proxy `--loss-permille` | NOT_RUN |
| C Asymmetric pause | proxy pause is both directions | NOT_RUN |
| D Peer churn | endurance script restart, separate from this harness | See the endurance log when that run finishes |
| E Slow historical sync | not implemented | NOT_RUN |
| F Competing histories | endurance partition, loopback, not the proxy | See the endurance log |
| G Conflicting spends | endurance conflict spend | See the endurance log |
| H Resource pressure | `scripts/devnet-resource-pressure.sh`, earlier passing run | Not repeated this continuation |

Do not describe the proxy unit test as scenario A or B for the blockchain. Those scenarios remain NOT_RUN until a native node is placed behind the proxy and the resulting tips and state digests are recorded.