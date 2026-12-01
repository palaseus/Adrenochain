# Document commitments

> Earlier command-line tool notes. The blocked `anchor` workflow described below belongs to this tool and its earlier native boundary. The separate Native V2 profile now specifies document commitment carriers; see the [Native V2 specification](hardening/NATIVE_V2_SPEC.md) and [RC II evidence](hardening/release-candidate-ii/README.md) for the current native inclusion checks. Do not infer that the older command creates a Native V2 anchor.

These commands hash a file on this machine and check a proof. They do not upload the file. `anchor` does not write a transaction.

```bash
doccommit commit --file note.pdf
doccommit salt
doccommit commit --file note.pdf --salt <64 hex chars>
doccommit prove --file note.pdf --out note.proof
doccommit verify --file note.pdf --proof note.proof
doccommit anchor
```

`commit` prints the commitment. It does not print the file. `salt` prints 32 random bytes. Pass the same salt and, if used, the same `--metadata-file` to `verify`. Metadata is raw bytes, not a parsed form. A different line ending is a different document.

`prove` writes a bundle. The bundle does not contain the file. Without `--data-dir`, the bundle proves that the file matches the commitment. It does not prove chain inclusion.

`anchor` exits 3 with `ANCHOR_BLOCKED`. The native protocol has no field that can carry this commitment without a permanently unspendable output. The tool does not create one.

To attach a proof to a block that a local node has already validated:

```bash
doccommit prove --file note.pdf --out note.proof \
  --data-dir /path/to/devnet --block-hash <hex> --tx-index <n>
doccommit canon --file note.pdf --proof note.proof \
  --data-dir /path/to/devnet --min-confirmations 1
```

`--data-dir` must already contain a chain tip. The command does not create a genesis block. It refuses `/`, `/tmp`, `/home`, `/var`, `/usr`, and any path that points at the endurance store. Opening the directory replays that chain. Do not point it at the endurance experiment.

`canon` prints one JSON object. `transaction_binding` remains `not_anchored`: the block proof covers a transaction, and the document commitment is not inside that transaction. `finality` is `not_claimed`. A tip has confirmation depth 0. `displaced` means the block is still in the validated tree and is not on the current canonical chain. `unknown` means it is not in that tree. `wrong_network` means the proof was built for a different network. `unavailable` means the local chain could not be opened.

A transaction signature spends an input. It does not prove who wrote the document. A block time is the miner’s header clock. It is not a trusted timestamp. Nothing in this tool is a legal authenticity claim.
