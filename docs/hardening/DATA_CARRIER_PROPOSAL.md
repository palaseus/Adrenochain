# Data-carrier output proposal

Status: not implemented and not activated. No consensus file was changed to add this rule. `doccommit anchor` returns `ANCHOR_BLOCKED` and does not create a transaction.

## Why the current protocol cannot anchor a document

A document commitment is authenticated by the native chain only when its bytes are inside a transaction’s canonical preimage or a header’s canonical preimage. Those bytes determine the transaction identifier, the signature preimage, the Merkle leaf, the Merkle root, the block hash, and the proof of work.

The version-1 document commitment is not one of those fields. Storing it in `pkg/pdf`, in a JSON object, or in a tool’s own file does not put it under proof of work.

`ScriptPubKey` is inside the transaction preimage. A spendable output must be exactly the 20-byte hash of the recipient public key. Any other script fails authorization. A non-coinbase output of value 0 is rejected. A non-address script with value at least the dust amount, 546, is inserted into the UTXO set and cannot be spent. That burns funds and grows the UTXO set. This proposal does not use that pattern. `ScriptSig` is fixed at 129 bytes by authorization and is not a carrier. Numeric fields are not wide enough for a 32-byte commitment. A coinbase script can be arbitrary, but it still creates a UTXO, it is available only to the miner of that block, and a script that is not the 20-byte pubkey hash is unspendable.

## Proposed rule, not activated

One new output form:

- `ScriptPubKey` is the 34 bytes `0xDC || 0x01 || payload[32]`.
- `Value` is 0.
- The output is encoded in the transaction canonical bytes, so it changes the transaction identifier, the sighash, the Merkle root, the block hash, and the proof of work.
- The output is not inserted into the UTXO set and is not spendable.
- The fee remains input value minus spendable output value. A zero-value carrier does not change that sum. Excluding it from the UTXO set is still a consensus change.

The rule would have to change the zero-value rejection in amount validation and the code that inserts every output into the UTXO set. Old nodes reject a zero-value non-coinbase output, so they would reject a block that contains this output. That is a hard fork. There is no activation bit. A network that ran both rules would split. This document does not change the network digest, the monetary schedule, or validation.

Shipping the rule would still not make a transaction signature into document authorship, and it would still not make the header time a trusted timestamp. The payload would be the commitment, not the document.
