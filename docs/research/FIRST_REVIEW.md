# A first look at Adrenochain

I would rather have someone find a flaw in the protocol than accept a claim about it without examining the evidence. If you are interested in the project, you do not need to read every development report before deciding whether there is something worth investigating.

Adrenochain is an experimental proof-of-work blockchain written in Go. Its native ledger uses unspent transaction outputs (UTXOs), cumulative-work fork selection and local validation. The separate Native V2 profile adds classical, ML-DSA-65 and hybrid AND authorization, stable transaction intent identifiers and document commitment carriers. The broader application packages are separate research.

## Where to begin

| Read | What to look for |
| --- | --- |
| [Research overview](OVERVIEW.md) | The questions behind the work and what is currently known. |
| [Native V1 rules](../protocol/CONSENSUS_RULES.md) and [Native V2 specification](../hardening/NATIVE_V2_SPEC.md) | What makes a transaction or history valid, and what changes between the profiles. |
| [RC II release record](../hardening/release-candidate-ii/README.md) | The exact executable identity, verification evidence and limits. |
| [Researcher guide](ADRENOCHAIN_RESEARCHER_GUIDE.md) | How to reproduce the compact public verification and check authorization independently. |

The [source map](../DEVELOPER_GUIDE.md#source-map) is useful once you have a particular subsystem in mind.

## Three possible starting questions

- Can a second implementation reconstruct the same authorization digest, distinguish two valid witnesses for one transaction intent, and reject a hybrid spend if either signature is invalid?
- Can independent replay reconstruct the same monetary and UTXO state after a competing branch becomes canonical?
- Which parts of block validation, synchronization and mempool recovery become expensive as the state grows?

These are invitations to investigate. The results need not agree with the existing implementation or its reports.

## Reproduce one result

The published experimental RC II candidate is commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854`, with tree `dfc3a5fa33880fe49232a7873569bb7f4e0489d8`. The expected Linux amd64 executable SHA-256 is `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`.

If you already have an authorized Git checkout containing that history, use `git cat-file -t 6b366a9f7ca9ea1438dcd199a9c56f040392d854` to check that the candidate commit is available. Work in a disposable checkout; the [build procedure](../hardening/release-candidate-ii/README.md#build-and-verify) identifies the exact source and toolchain. The [C verifier instructions](../hardening/release-candidate-ii/VERIFIER.md) explain the separate ML-DSA check. The [review assignments](../hardening/release-candidate-ii/REVIEW.md) give more detailed experiments.

The recorded compact gate covers a small localhost fixture. A retained 1,000-block experiment is a separate record. RC II endurance and external reviews remain NOT RUN; independent three-host operation remains BLOCKED. This is not a public testnet, a production release or an invitation to use real funds.

## Discuss the work

For a non-sensitive finding, record the source revision, commands, assumptions, expected result and observed behavior. A failed reproduction is useful information. For sensitive findings, agree a private route first using the [security reporting guide](../../SECURITY.md).

Repository access and any private-network participation must be arranged with the maintainer. If an original hosting link is unavailable but you have an authorized copy of the Git history, use the relative paths in this guide and the pinned revisions in the records. Do not treat a new source mirror as a new qualified candidate.

[Experimental modules](EXPERIMENTAL_MODULES.md) · [Distribution checklist](DISTRIBUTION_CHECKLIST.md) · [Documentation map](../README.md)
