# Changelog

All notable changes to this project are documented in this file.

## Unreleased

- Fix Windows indexing when saving JSON artifacts. Keep the file flush and rename on all platforms and skip the unsupported directory flush on Windows.

## v0.1.10 - 2026-10-23

### Added

- `notepub audit --dist ./dist`: checks the built site against an SEO checklist, without network — what
  only the finished pages show, menus and templates included. Per page: title and description (missing,
  long, repeated), one `<h1>` and no skipped heading level, canonical (missing, relative, another host),
  OpenGraph tags and an `og:image` smaller than 1200×630, favicon, viewport, JSON-LD that does not parse,
  images without `alt`, heavy HTML and images, thin text. Links and images that lead nowhere or reach the
  page only through a redirect (no trailing slash), pages no other page links to. Site files:
  `robots.txt` and its sitemap line, every sitemap address against the build, `noindex` pages in the
  sitemap, indexable pages missing from it, `llms.txt` and its links, a `404.html` that is not a full
  document, no analytics counter. Errors fail the command, `--strict` fails on warnings too,
  `--format json` prints JSON. Search console verification files are skipped; on a site at the domain root,
  a link into a folder the build never wrote is reported as another site under the domain (information).
- `llms.txt` (llmstxt.org) written by `build` and answered by `serve` with `llms.enabled: true`: the site's
  title and description, then indexed pages by type (`llms.sections` sets the order and headings,
  `llms.limit` the count), each a link with its description. Made from the notes on every build, so it
  does not go stale like a hand-written file. Off by default: sites that write their own are left alone.
- `notepub type add <name>`: adds a kind of page in one command — the type in `rules.yaml` (comments,
  order and indentation kept; `--permalink`, `--no-sitemap`, `--no-search`) and its template copied from
  `page.html` (`--from`, `--template`); an existing template is never overwritten.
- `.PublicPath` on collection items: the item's address with its trailing slash, for links without a
  redirect (`{{ printf "%s%s" $.BaseURL .PublicPath }}`). `.Path` stays as it was.

### Fixed

- `[[wikilinks]]` and embeds pointed at the route without its trailing slash (`/docs/page`): on GitHub
  Pages and other static hosts every such link answered with a 301 to `/docs/page/`. They now link to the
  address the page is served at, as canonical and the sitemap already did.

## v0.1.9 - 2026-10-22

### Added

- `validate --seo`: missing, long and repeated titles and descriptions, pages no note links to, a site
  under a path whose `robots.txt` crawlers never read, and a sitemap where every page has the same date.
  `--seo-strict` fails on warnings, `--seo-format json` prints JSON. Template build scripts run it.
- `seo_title` in a note: the `<title>` (`.Meta.Title`) and `og:title`, while `title` stays the heading.
- `alternates` in a note: language versions as `.Meta.Alternates`, absolute and sorted, for hreflang.
- `seo.jsonld: auto`: schema.org markup (WebSite, WebPage, Article, or the note's `schema_type`) for pages
  without `jsonld` of their own. Off by default.
- RSS 2.0 feed (`feed.enabled`, `types`, `limit`, `path`), written by `build` and served by `serve`;
  `.FeedURL` in templates. Its bytes depend only on content.
- `site.language`, the same value as the `site_language` setting.
- Template functions `humanDate` (`{{ humanDate .Meta.Published "ru" }}` → «4 марта 2025», English
  otherwise) and `isoDate` (`2025-03-04`, for `<time datetime>`). They accept the strings and dates
  frontmatter gives. `dict "Key" value …` passes several values to one `{{ template }}` call.
- `template check` reports whether pages are dated by commits and whether the build runs the SEO check.

- Obsidian embeds find their file the way Obsidian does: next to the note, then from the content root,
  then by file name anywhere (the shortest path wins). `media.dirs` adds folders the build publishes
  under `/media/` besides the content folder (a vault's `media/`). `validate --markdown` reports
  `NP-MD-EMBED-MISSING` for an embedded file that exists nowhere.

### Fixed

- `![[photo.jpg]]` in a note under `works/` pointed at `/media/works/photo.jpg` even when the file lay in
  another folder, as Obsidian allows: the page showed a broken image and the page's `og:image` was wrong.
- `<lastmod>` in the sitemap was the file time, and a CI checkout gives every file the same one: every
  page claimed to have changed on the day of each deploy. The note's `updated` (`lastmod`, `modified`)
  now wins, and the template build script (`template update`) dates notes by their last git commit in CI
  — the workflow checks out the full history for it.
- An incremental `index` reused the meta of unchanged files even after the config changed, so a new
  `base_url` left the old canonical and `og:url` on every page that was not edited. The index now starts
  over when the site settings, OpenGraph types, SEO settings, rules or the engine's meta format change.
- Pages 2..N of a paginated list carried page 1's `og:url` (the OpenGraph map was shared between routes).
- Template build scripts turn the `http://` address GitHub reports for a custom domain into `https://`.

## v0.1.8 - 2026-09-10

### Added

- Pagination. A type may declare `paginate: { collection, per_page, path }`: page 1 keeps the type's own
  permalink and pages 2..N are synthesised from the same content file, each self-canonical and in the
  sitemap. Templates read the slice through `.Collections.<name>.Page` (`Current`, `Total`, `Count`,
  `PrevURL`, `NextURL`), which is nil for collections that are not paginated.

  This is the first feature to break the one-content-file-one-route invariant, and ten places walk
  `idx.Meta` assuming it holds. A synthesised route therefore carries no identity: its `Slug` is cleared,
  `RouteEntry.PageNum` marks it, and six builders skip it — the slug index, the resolver index, the wiki
  map, both search indexes and collection membership. Without that the same slug resolves to two paths and
  the winner is decided by Go's randomised map iteration; the resolver index reports it as a wikimap
  collision, the others fail silently.

  Route synthesis runs after `validateTypeCounts`, so a paginated singleton does not trip
  `single_page_of_type`; after `resolveLinks`, which resolves by file name and would call two routes
  sharing one source file ambiguous; and before `resolve.json` is written, so the sitemap and the static
  builder pick the routes up without changes.

### Fixed

- The build is deterministic. Two runs over identical content produced 59 differing files because three
  things were ordered by Go map iteration: the `og:` meta tags, which were ranged out of a map straight
  into a slice (a template sorts map keys, a slice keeps insertion order); the items of a collection,
  where a stable sort faithfully preserved a random input order, so entries sharing a sort key swapped
  places between builds; and the sitemap. Pagination made this a correctness problem rather than noise —
  with an unstable order an item moves between pages from one deploy to the next, and can land on both or
  neither. Two consecutive builds now differ only in `search.json`'s `generated_at`.

- Heading ids are transliterated instead of being discarded. goldmark's own generator drops every
  multi-byte rune, so a Cyrillic heading rendered as `id="-"` — or, when nothing survived, the literal
  `id="heading"` — and a page of such headings could not be linked to at all. Worse, `[[page#Heading]]`
  wikilinks were already resolved with `slug.MakeLang`, so every anchored wikilink pointed at an id that
  did not exist. Both sides now go through one `headingAnchor`, and duplicates get the usual `-1` suffix.

- Canonical links, `og:url` and sitemap entries now carry the trailing slash of the address the site
  actually serves. The builder writes every route as `<path>/index.html`, but route keys are stored
  trimmed because request matching normalises the same way, and the trimmed form was leaking into public
  URLs — so every canonical and every `<loc>` pointed at an address the host only redirects from.
  `urlutil.PublicPath` now converts a route key to its browsable form at the three points where a public
  URL is emitted; route keys, `resolve.json` and `search.json` paths are unchanged.

## v0.1.7 - 2026-04-29

### Fixed

- Fixed modern template infrastructure generated by `template update`:
  - `content.local_dir` is now resolved relative to config location (for example `.np/config.yaml` + `../content`),
  - removed incorrect root-relative interpretation that could skip media export from content directory.
- Fixed generated modern deploy workflow content sync path resolution:
  - workflow now resolves absolute content path from config before content-repo sync.

### Changed

- Added regression assertions for modern template update output to prevent path-resolution regressions in generated `build.sh` and `deploy.yml`.

## v0.1.6 - 2026-04-29

### Changed

- Updated `template update` for modern (`.np/*`) templates:
  - now updates `./.np/scripts/build.sh` alongside modern deploy workflow/config patches.
  - build script resolves `content.local_dir` from config instead of hardcoded `./content`.
  - build script supports environment overrides for path outputs:
    - `NOTEPUB_CONTENT_DIR`
    - `NOTEPUB_MEDIA_DIR`
    - `NOTEPUB_ARTIFACTS_DIR`
    - `NOTEPUB_DIST_DIR`
- Updated modern GitHub Pages workflow generated by `template update`:
  - resolves content directory from `./.np/config.yaml` before content-repo sync.
  - uses resolved content path for cleanup/sync, avoiding hardcoded `./content`.

### Fixed

- Fixed modern template infra drift where custom `content.local_dir` could break build/deploy scripts after `template update`.

## v0.1.5 - 2026-04-27

### Added

- Introduced `internal/mdproc` with shared markdown preprocessing utilities:
  - line ending normalization
  - safe rewrite outside fenced/inline code
  - code masking helpers for extraction stages
- Added parser option `WithAutoHeadingID()` in markdown renderer for stable heading anchors.
- Added markdown renderer support for:
  - Obsidian-style callouts (`> [!type]`, folded `+/-`)
  - Obsidian inline syntax (`==highlight==`, `~sub~`, `^sup^`)
  - footnotes
  - math wrappers for inline/block formulas
- Added support for raw HTML passthrough in markdown rendering.
- Added configurable markdown HTML policy in config:
  - `markdown.html_policy: safe` (default sanitizer)
  - `markdown.html_policy: unsafe`
  - `markdown.html_policy: deny` (diagnostics-level enforcement)
- Added `rules.links.kind: tags` extraction for Obsidian-style body tags.
- Added frontmatter link parsing for markdown link syntax in `value_syntax` (`markdown_link`, `markdown_image`, and `auto` detection).
- Added markdown diagnostics engine with typed codes and line-level reporting.
- Added new validate flags:
  - `--markdown`
  - `--markdown-strict`
  - `--markdown-format text|json`
  - `--output <path>` (write diagnostics report to file)
- Added `notepub template check` and `notepub template update` for updating template build infrastructure with dry-run/apply modes.
- Added flat Obsidian note overrides via `overrides.site_note` and `overrides.interface_note`; all scalar properties are exposed to templates through `.Settings` without a template-specific whitelist.
- Added regression tests for markdown preprocessing and extraction behavior:
  - `internal/mdproc/mdproc_test.go`
  - `internal/indexer/markdown_extract_test.go`
  - `internal/serve/markdown_test.go`
  - `internal/indexer/diagnostics_test.go`

### Changed

- Unified markdown preprocessing behavior between runtime `serve` and static `build`.
- Hardened wikilink/image preprocessing to avoid modifying content inside code fences and inline code spans.
- Updated image-embed handling so `![[...]]` is treated as an image only when target has an image extension.
- Updated non-image embed handling so `![[...]]` renders as linked embed block output.
- Updated OG image extraction to skip non-image embeds and prefer actual image targets.
- Updated media allowlist extraction to ignore non-image embeds and markdown/image syntax inside code blocks.
- Updated README Obsidian section to reflect default Obsidian-first behavior.
- Updated README with markdown diagnostics usage and strict validation examples.
- Updated README with JSON diagnostics output example for CI integration.
- Updated README with HTML policy behavior and file output example.
- Updated `notepub template update` to add root `Site.md` / `Interface.md` settings notes and wire them into config when missing.
- Updated config parsing so `settings:` is now a first-class input source (not template-specific tooling only).
- Updated settings precedence to: engine defaults -> `settings:` -> optional note overrides.
- Added optional `overrides.strict` mode for fail-fast note override handling.
- Updated `template check` status output so missing `overrides`/root notes are reported as optional.
- Updated `template update` to ensure `settings:` fallback block is present in config when missing.
- Added compatibility mode switch `compat_mode: auto|modern|legacy` with runtime override via `NOTEPUB_COMPAT_MODE`.
- Added automatic compatibility resolution in `auto` mode:
  - `modern` when `settings:` or `overrides` are present
  - `legacy` when both are absent
- Added template-author baseline section in README with stable required/optional engine contract for third-party templates.
- Added CI recommendation for template repositories to gate releases with `compat_mode x notes x source` matrix checks.

### Fixed

- Fixed false-positive Obsidian embed parsing that could leak into SEO metadata (for example incorrect `og:image`).
- Fixed link/media extraction false positives from fenced code and inline code snippets.
- Fixed hard dependency on note override files: missing note overrides now fall back to `settings:` by default.
- Fixed modern note-overrides coupling for legacy projects: `compat_mode: legacy` now skips note-overrides entirely.
- Fixed route matching in `serve` for mixed trailing-slash styles:
  - `/slug/` now resolves to `/slug` when canonical route is slashless
  - `/legacy-slug` now resolves to `/legacy-slug/` when canonical route includes trailing slash
  - non-canonical variant is redirected with `301` to canonical path.
- Fixed local media resolution for template settings-driven assets (logo/icons/OG):
  - `/media/*` allowlist now also includes media keys referenced from `settings:` values.
  - local `serve` now falls back from `content.local_dir` to sibling `../media` directory when serving `/media/*`.
  - `serve` now reloads `resolve.json` on first media allowlist miss to avoid transient first-request 404s before index cache warmup.
- Fixed `serve` search-page rendering:
  - `/search` now uses route/meta/body from the `search` content note when available (for example `content/search.md`),
  - query mode keeps canonical query URL and `noindex, follow` while preserving page body content.
- Fixed sitemap/robots serving completeness:
  - `index` now writes both `sitemap-index.xml` and `sitemap.xml` artifacts.
  - `serve /sitemap.xml` now falls back to `sitemap-index.xml` when alias file is missing.
- Fixed 404 indexability signaling in `serve`:
  - 404 responses now include `X-Robots-Tag: noindex, nofollow`.

### Release

- Added Windows arm64 release binary and inject tag version into release builds.
