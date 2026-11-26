# Protocol upgrade policy

This is an operator-coordinated policy for an experimental network. It is not on-chain governance and it does not create an emergency key that can rewrite balances.

## Classes of change

- A software build that does not change consensus, NetworkDigest, or genesis can replace a binary. Operators restart their own nodes. Old and new binaries that still commit the same digest can exchange history.
- A change to transaction validity, block validity, difficulty, subsidy, or digest calculation is consensus-breaking. It requires a new network or an explicitly scheduled activation that every validating node enforces at the same height. This repository does not yet implement an activation height. Shipping such a change silently is not allowed.
- A different `--network` profile or a different genesis is a different chain. Nodes must fail closed. Stored files from the old chain stay on disk.
- A testnet reset is a new data directory and a published statement of the new digest. Operators who keep the old directory still have the old history. The software must not delete it to make the new one fit.

## What operators are told

- Development builds report `release=unreleased`. A tagged release, if one is ever authorized, has to be a commit the owner asked for. This policy does not create that tag.
- Vulnerability reports go to the maintainer out of band. There is no public bug-bounty program in this tree.
- Rollback of a consensus change is not "restart the old binary" once other nodes have accepted the new history. The old binary will either follow that history, if the change was not consensus, or refuse it. Financial state is not rolled back by an operator command.

## Trust

Whoever publishes the binary, the digest, and the peer list is trusted by operators who use them. That is centralized coordination. Do not describe it as decentralized governance.