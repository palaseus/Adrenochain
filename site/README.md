# Adrenochain local website draft

`index.html` is a buildless, dependency-free static project page. It uses system fonts, semantic HTML, CSS, and a simple text-based protocol schematic. It loads no external fonts, images, scripts, or analytics.

The page is **local only**. No domain has been registered, no DNS configured, no hosting project created, and no deployment workflow enabled. It describes the historical four-hour single-host qualification; its numbers are not live public-network metrics.

From the repository root, preview with:

```bash
python3 -m http.server 8765 --bind 127.0.0.1
```

Open `http://127.0.0.1:8765/site/`. Stop the owned server with Ctrl-C after review. Serving the repository root makes the relative documentation links available. A browser may display Markdown as text or download it.

## Before any eventual GitHub Pages publication

Publication needs separate owner authorization. Review the release claims against the final candidate manifest and gate record, authorize and publish the reviewed source checkpoint separately, then replace local `../docs/…` links with verified repository-document URLs or render the selected docs into the static output. The current draft explicitly states that its proposed working-tree documentation may not yet exist on GitHub.

If using a project Pages subpath, keep asset URLs relative and verify navigation at that subpath. The page has no third-party resources or build step. Publish only `site/` and intentionally selected public documents, never wallets, chain databases, administrative credentials, raw host diagnostics, or the whole repository tree. Do not add a `CNAME` for `adrenochain.com` until the owner has registered the domain and approved DNS.

A separate independent-provider design evaluation was not available in this environment. Internal static/browser checks, if recorded by the implementing agent, are not an external design or security review.
