# Adrenochain licensing decision

Keep the experimental candidate under its existing MIT license. Before distributing a new binary or image, reconcile the bundled notices, linked source obligations and asset provenance. Consider stronger copyleft for future native changes only after establishing who can authorize it and what the operator workflow would require.

## What the repository establishes

The root LICENSE says “Copyright (c) 2024 Adrenochain Contributors.” In the available local history, commit `2f7da0658d7194656892c0020660723da43035b3` first adds MIT under the GoChain Contributors name on August 10, 2025. Commit `61953ba242301102874c8c9a177f8e3c7cd37b38` changes that notice to Adrenochain Contributors on August 17. The earlier initial commit has no root license. The year in the notice does not establish a distribution date. The local inventory found no tags and the connected repository release listing returned no entries. A clone, fork, off-platform archive or earlier distribution is still possible. [Local history and contributor inventory](../../artifacts/hardening/verification/xi/licensing-history.json)

Recipients of MIT-covered copies can commercially use, modify, fork and redistribute those copies subject to preserving the license and copyright notice. Changing future licensing does not strip those permissions from copies recipients already received. Retain the original notices and the history. A change could impose obligations on later covered modifications, subject to the available rights. [MIT text](https://opensource.org/license/mit)

Git metadata records apparent authorship labels. It does not identify copyright holders or separate hand-written code from human-directed agent output. Treat external rights, early imports, generated protobuf and source inputs, screenshots, artwork and PDF provenance as unresolved until corroborated. The static site uses system fonts. Retain dated human-authored designs, selected alternatives, review diffs, acceptance decisions and contributor confirmations. Keep any private working records separate from redistributable evidence.

The US Copyright Office describes protectable human creative contributions even where AI assists. Human selection, arrangement or modification may qualify if sufficiently creative. Prompts alone ordinarily do not establish control over generated expression, and substantially generated portions may lack protection. For registration, describe the human work and disclose and exclude more-than-minimal generated material as applicable. License obligations also depend on the rights actually available. Adrenochain used substantial AI assistance. [Copyright Office report](https://www.copyright.gov/ai/Copyright-and-Artificial-Intelligence-Part-2-Copyrightability-Report.pdf) · [Registration guidance](https://www.copyright.gov/ai/ai_policy_guidance.pdf)

## License choices

Every option below permits commercial use and legitimate forks. Preserve relevant third-party notices under each option.

| License | Disclosure and integration | Patents and administration |
|---|---|---|
| MIT | No source release trigger. Proprietary redistribution and hosting permitted with notices. | No express patent grant. Lowest notice and adoption burden of these options. |
| Apache-2.0 | Permissive. Preserve applicable NOTICE and mark modified files. Compatible with GPLv3 combinations subject to both sets of terms. | Express contributor patent grant and litigation termination. |
| GPL-3.0-only | Conveyance of covered binaries requires Corresponding Source under GPL terms. Private operation and ordinary remote use alone do not trigger source delivery. | Express contributor patent terms and specified termination/reinstatement rules. One GPL version. |
| GPL-3.0-or-later | Same conveyance obligations when GPLv3 is selected. Recipients can elect a later FSF version. | Later-version flexibility shifts some decisions to recipients. |
| AGPL-3.0-only | GPL-style conveyance obligations plus §13 for modified programs supporting remote network interaction. | GPL-family patent terms. Higher operator and downstream combination burden. One AGPL version. |
| AGPL-3.0-or-later | Same §13 obligations when v3 is selected. Recipients can elect a later FSF version. | Future-version flexibility and additional uncertainty. |
| MPL-2.0 | Copyleft for covered files on distribution, with separate files potentially kept under other terms. No general hosted-use source trigger. | Express patent grant and termination provisions. Check secondary-license eligibility before GPL/AGPL combinations. |

[Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0) · [Apache compatibility FAQ](https://www.apache.org/foundation/license-faq.html) · [GPLv3](https://opensource.org/license/gpl-3.0) · [AGPLv3](https://opensource.org/license/agpl-3.0) · [SPDX AGPL variants](https://spdx.org/licenses/AGPL-3.0-only.html) · [MPL 2.0](https://www.mozilla.org/en-US/MPL/2.0/)

## AGPL and protocol boundaries

AGPL §13 calls for a prominent, no-charge network offer of Corresponding Source to users interacting remotely with a modified version, where that version supports such interaction. Conveying even an unmodified binary has separate distribution obligations. Operating an unmodified node does not itself invoke the modification clause. A modified hosted explorer, faucet or RPC service with direct users presents a different inquiry from silent peer synchronization. Counsel should evaluate which P2P counterparties count as remote users, whether the source offer belongs in a protocol message or documented service interface, and which build/configuration materials are Corresponding Source. Publishing a commit ID without complete usable source is insufficient where the obligation applies.

A wallet, monitor or SDK talking through a public protocol is not automatically covered. Source reuse and linked or tightly combined components still need analysis. The CLI and native validation/mining/sync packages are linked together. If the native program moves under copyleft, assess them as a deployed unit. The standalone explorer and Go-independent protocol tools have process boundaries worth documenting. Separate permissive SDKs make sense if audited to be independently distributable. Keep documentation under the current terms pending rights review. Dual licensing requires explicit grants or control from all relevant rightsholders and cannot override incompatible inbound terms.

## Dependencies and provenance

The inventory uses the effective module graph and executable build metadata. Review the detected notices alongside the original text. Yamux v5.1.0 includes MPL and separate BSD-derived material. Examine MPL §3.3 and Exhibit B and arrange covered source availability. Preserve both historical MIT and later dual notices in libp2p pubsub and the separate BSD/MIT notices in buffer-pool. Confirm base36's credited code lineage. Review separately the container OS packages, linked host libc where applicable, generated files and front-end assets. A binary SBOM does not fulfill notice or source distribution obligations. The sealed package stays intact. Prepare a separately identified notice-complete successor after review. [Dependency inventory](../../artifacts/hardening/verification/xi/dependency-licenses.json) · [Draft notice collection](proposals/THIRD_PARTY_NOTICES.review.txt) · [MPL guidance](https://www.mozilla.org/en-US/MPL/2.0/FAQ/)

## Contributor and branding decisions

Recommend inbound equals outbound, with DCO sign-off after the owner approves a contribution policy. DCO documents the contributor's right to submit and adds little process. It grants no general future relicensing option. A CLA can grant narrowly stated patent and relicensing rights but adds review and contributor friction. Copyright assignment centralizes control at substantially greater cost to contributor trust and administration. Revisit broader grants only after deciding whether dual licensing is a real goal. [DCO example and workflow](https://www.kernel.org/doc/html/latest/process/submitting-patches.html)

Allow truthful compatibility claims, independent operator identification, reporting, criticism and ordinary community references. Ask forks and services to identify their own operators and avoid marks, logos or names that imply an official release or endorsement. This is a policy proposal, subject to rights and clearance. Some readers may associate the name with adrenochrome. Test the name with engineers unfamiliar with the project, use a plain blockchain description, and compare renaming costs before filing anything. Preliminary indexed searching is insufficient for clearance. A registrar account controls a domain, while trademark rights and copyright depend on separate facts. [USPTO search entry](https://www.uspto.gov/trademarks/search)

## Decisions and proposed files

1. Confirm MIT for the candidate. If exploring a future AGPL core, decide the prospective scope and only/or-later choice after counsel reviews ownership, previous grants, linked dependencies, P2P duties and the source-offer procedure.
2. Confirm contributors and imports with documentation, including human creative work, government-duty or invention issues, and rights to the brand and site assets.
3. Approve which inbound policy to adopt. Ask counsel what grants and patent provisions would be needed for any future commercial licensing.
4. Review trademark conflicts and budget separately. Decide whether to use the existing name and whether to seek clearance.
5. Proposed file changes after approval are a reviewed root `THIRD_PARTY_NOTICES`, package notice/source references, a DCO section in `CONTRIBUTING.md`, and a root `TRADEMARKS.md`. A later license transition would require approved `LICENSE`, SPDX/package metadata and per-component scope files. No proposal alters historical notices.
