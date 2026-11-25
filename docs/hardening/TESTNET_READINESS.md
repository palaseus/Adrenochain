# Testnet readiness

Local private-testnet candidate. No public testnet process was configured or started. `mainnet` and `testnet` profile names still fail closed.

The devnet coinbase cap, `NetworkDigest`, sighash version 1, network profiles, mempool reconciliation, and the recorded multi-process runs are implemented. They are not a production schedule. M12 (GO-2024-3218) is closed for the supported node: `go-libp2p-kad-dht` is not in the module graph, and symbol and binary govulncheck both exited 0. M9 (local clock) remains open. The full race suite exited 0 after the sidechain snapshot and the PDF generator lock. A mining-only 600-second run and a separate transactional 600-second run are recorded. `devnet` and `custom` select the parameters that feed `NetworkDigest`. `mainnet` and `testnet` are not configured. Separate data directories are required. A store whose genesis does not commit the current digest does not load and is not deleted. Shipped `config/config.yaml` listens on `127.0.0.1`. The supported node dials explicit peers. It does not construct a Kademlia DHT.

No public listener was opened.
