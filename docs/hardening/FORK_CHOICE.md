# Fork choice

## Rule

Canonical chain work at a block is the parent's chain work plus `consensus.BlockWork(difficulty)` which is `2^difficulty`. Genesis work is `2` when genesis difficulty is 1.

`AddBlock` adopts the new block when it extends the tip, or when its branch work is strictly greater than the tip. Otherwise it stores the block and leaves the tip in place.

Equal work keeps the tip that is already canonical. That is arrival order. It is not a hash tie-break. Two nodes can disagree until one side gains work. `TestIndependentNodesConvergeOnHeavierChain` feeds the same blocks in opposite orders and both end on the heavier tip.

`isBetterChain` uses the same comparison. `GetAccumulatedDifficulty` does not.

`MaxReorgDepth` is not an input. The reorg test sets it to 1 and still adopts a reorganization that disconnects a height-4 chain.

## Tests

`TestForkChoiceReorganizesToGreaterWork`, `TestEqualWorkKeepsFirstCanonicalChain`, `TestInvalidBranchDoesNotChangeCanonicalState`, `TestOrphanConnectsWhenParentArrives`, `TestIndependentNodesConvergeOnHeavierChain`.

The independent-node test is two `Chain` objects in one process, with separate storage directories. It is not a multi-process network.
