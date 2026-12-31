# Spinbox documentation

The documentation of [Spinbox](https://github.com/spin-stack/spin), at
<https://docs.spinbox.dev/>, built with [Astro Starlight](https://starlight.astro.build) and published
to Cloudflare Pages.

The rule this site keeps: a page is generated from the code it describes, or held to it by a
check that fails the build, or it does not exist. Everything below is one of those checks.

```
task install      # the image with the dependencies, installed through Socket Firewall (sfw)
task dev          # http://localhost:4321, live reload, in that image
task sources      # spin, spin-terraform-aws and brand into .sources/, at the commits versions.yaml pins
task check        # what CI runs: the reference against the sources, and the gate
task gate         # the gates, the install, the tests, the public reference, the build, every link
task exposure     # what this public repository shows: every ref, its PRs and issues
task --list       # everything else
```

`task` is go-tools' task command, in no `go.mod`: `go install
github.com/spin-stack/go-tools/cmd/task@latest` once (a workflow uses spin-stack/go-tools). It
runs the Task go-tools pins, the version CI runs, with go-tools' latest commands on its PATH. A host needs Go and Docker, nothing of Node's: the install,
the build and the dev server run in the image the `Dockerfile` makes, at the Node it names, so a
laptop builds with the Node CI does. The install there goes through the firewall as it did on the
host - the image builds go-tools' `sfw` at the version `go.mod` pins - and `task dev` mounts the
source and runs as your user, with `node_modules` from the image. Go stays on the host: refgen
builds spin's CLI, and every check but the build runs there. `task check` is what CI runs: the reference against its sources, then `task
gate`, which fails first on an install that skips the firewall (`sfw check`), a workflow step
that is not one task (`taskgate`), or a workflow actionlint refuses or that uses an action by a
tag (`task lint:workflows`). That task, `versions` (which pins are behind) and `bump NAME=<entry>`
are go-tools' own, the same in every spin-stack repository: the Taskfile includes them and
defines none. A source's pin moves with `task sources:bump`, below: its entry in `versions.yaml`
says so (`bump:`), and `bump` refuses it.

- **The sources are pinned** in `versions.yaml`, go-tools' versions format, held by
  `tools/sources/repo_test.go` as every spin-stack repository is: spin, spin-terraform-aws and
  brand, each at one commit. `task sources` (`tools/sources`) fetches exactly those commits, with
  their history and tags, into `.sources/`, which is where `SPIN`, `TERRAFORM` and `BRAND` point
  unless given (`SPIN=../spin` for a checkout of your own). refgen fails when
  `src/data/reference.json` records another commit than the pins, so the two never disagree.
  spin is private: `SOURCES_TOKEN`, or git's own credentials, reads it. In CI the read-only
  sources App's token reaches git only as `GIT_CONFIG_*` in the one step that fetches.
- **Without spin** - a fork's pull request has no secret - CI runs `task check:public`: the gate,
  whose `task reference:public` fetches spin-terraform-aws and brand at their pins and runs
  `refgen -only terraform,brand -check`, which builds no CLI and keeps what the site says of spin
  as `reference.json` has it.
- **The sync** is `.github/workflows/sync.yml`, every day: `task sources:bump` moves the pins to
  the newest releases (spin only to one that holds the commit pinned), `task
  reference` regenerates, and the sync App force-pushes branch `sync/sources` and opens or
  updates its one pull request, which a person reviews; nothing merges it. spin is private and
  this repository public, so the pull request lists the pins that moved and the files that
  changed, and what spin's commits say - grouped by the pages each path of spin feeds - goes in
  one issue in spin, "Site vs spin main", with the release chain: spin-machine as spin pins it
  against its newest release, the last runs of `machine.yml`, `propose.yml` and
  `fresh-install.yml`, and what spinbox.dev runs. Every Monday the same issue says what spin main
  has past the pin. `tools/sync` writes all of it.

- **The repository is public**, and so is every pull request the moment it is opened.
  `task exposure` (go-tools' `exposure`) reads every ref's commits, pull request heads included,
  and the issues, pull requests and comments for secrets and for what is private without being one;
  `.github/workflows/exposure.yml` runs it every morning. A value public on purpose is answered in
  `.github/exposure-allow.txt` with why, a secret gitleaks takes for one in `.gitleaks.toml`.
- **The code is linted** by `task lint`: [Biome](https://biomejs.dev) - its lint, its
  formatting and sorted imports, as `biome.json` sets them, the blog's settings - and `astro
  check` over the types, as a stage of the image. What is generated or copied (`src/data`,
  `src/assets`, brand's stylesheets, `public/`) is not linted, and nor is `pnpm-workspace.yaml`,
  which pnpm writes. `pnpm exec biome check --write .` in the image fixes what Biome can.
- **Pages** are Markdown under `src/content/docs/`. Every page needs a `description`: it is its
  line in `llms.txt` and its meta description, and the build fails on one under 70 characters or
  over 155. Its `<title>` is its `metaTitle`, or its title, with "| Spinbox" after unless it names
  Spinbox, and the build fails on one under 30 characters or over 65 (`Head.astro`). A page must be in `src/lib/nav.mjs`, or the build fails. Each group there
  belongs to a topic - Docs, Install and operate, Security, Reference - and the sidebar shows one
  topic's groups at a time (`starlight-sidebar-topics`). Images and diagrams zoom in place
  (`starlight-image-zoom`), and every page title offers its Markdown twin, copied or opened.
- **Reference pages** under `src/content/docs/reference/` are generated by `task reference` from
  spin and spin-terraform-aws at their pins (`SPIN=`, `TERRAFORM=` to point elsewhere). Each names its source in its frontmatter (`source: repository:path`), and its footer
  links that source at the documented commit instead of an edit link. Edit the source, not the
  page. Every page's footer says which spin release an installation runs, and the tree the
  reference is generated from.
- **A page that is a document of spin's** is written whole from it by `task reference`
  (`spinDocs` in `tools/refgen`): who gets into a workspace is spin's `docs/access.md`, and taking
  a runner out its `docs/runners.md`, each reviewed in spin beside the code it describes. Edit the
  document, not the page; the other pages link to it instead of saying it again. It is checked as
  any page is, so a command it quotes that the CLI no longer has fails here and is fixed there.
- **A hand-written page names what it reads**, in its frontmatter, each with the release it was
  last read against: `reads: ["spin:docs/storage/README.md@v20261108.01"]`. What a page says in
  prose no check reads, so `task reference:check` says when the file a page describes has changed
  since: the page, the file and the diff to read. Read the page against it, correct it, and
  `task reviewed PAGE=src/content/docs/<page>` stamps its reads with the sources as they are. A
  read is a file, the narrowest whose change would make the page wrong; a page with none fails,
  but for the two whose every claim another check holds (`unsealed` in `tools/refgen/reads.go`).
  The sync's issue in spin lists the commits that touched each read under its page.
- **Prose held to spin's own lists**: a page's description is one line of at most 155
  characters (it is its line in `llms.txt`), every `SPIN_` variable a page names is one spin's
  `hack/env-catalog.txt` lists, and the table of states in `concepts/workspaces.md` is the API's
  `WorkspaceState`, both ways. `task reference:check` fails on each.
- **The cost page's numbers are generated and dated**: `task pricing` (`tools/pricing`) writes
  `src/data/pricing.json` - the machines the module starts by default, priced on demand in each
  region with images, from the lists the AWS pricing page loads - and `task reference:check`
  fails on a record a month old or of other machines than the module's defaults at its pin. The
  daily sync rewrites it.
- **What the site documents** is `src/data/reference.json`, written by `task reference`. Two
  things it keeps apart: the spin release an installation runs (`spin.installs`, the release
  `versions.yaml` pins spin at, which spin-terraform-aws's image catalog must have signed images
  of, or `task reference` fails), and the spin commit the reference is generated from
  (`spin.commit`, with `spin.tag` empty when no release is cut from it, so the site says
  "generated from spin main at <commit>, not released"). With them, the commits of
  spin-terraform-aws and brand, and the feature board's counts, which the landing page shows.
  Every release a hand-written page names is pinned to the one an installation runs:
  `task reference` rewrites it, and `task reference:check` fails on another.
- **The status page** `reference/status/` is written from `spin features`, the feature board a
  test in spin holds to the tree. A built row shows what says it exists, and the tests that check
  it end to end or what none checks yet (`endToEnd`, `endToEndGap`); the landing page counts the
  first. refgen fails on a field of the board it does not know, on a built row with both or
  neither, and on a test spin does not have. The bullets of `overview/limitations.md` are its limit rows,
  and `task reference:check` fails on a bullet that is not one, or a row no bullet leads with.
  The landing page's straight answers are limit rows too, and the check fails on one that is not.
- **What a page says Spinbox does** is a link to the feature board's row that says so:
  `[idle suspend](<feature:Idle suspend, with a question before it that a keep answers>)`. The
  build points it at the row's area on the status page (`src/lib/feature-links.mjs`) and fails on
  a row the board does not have; `task reference:check` also fails on a row that is not built.
  The board is `src/data/features.json`, written by `task reference`.
- **Why it is built that way is the blog's**, and a page links the post that says it:
  `[why](<post:the-slug>)`. The build points it at the post on blog.spinbox.dev
  (`src/lib/post-links.mjs`) and fails on a slug the blog has not published:
  `src/data/posts.json`, which `task posts` (`tools/posts`) writes from the blog's feed, and the
  daily sync rewrites. A draft is private, so its slug goes nowhere here. The build reads the file,
  not the feed; a feed that cannot be read keeps the file as it is.
- **What Spinbox does and no page says** is `tools/refgen/unsaid.txt`: the built rows of the board
  that no hand-written page links, one a line. It may shrink. `task reference:check` fails on a
  built row that is neither linked nor listed - a feature spin ships reaches a page, or is written
  down as owed - and on a line whose row is linked, gone or no longer built.
- **Commands on the other pages** are held to the same checkouts: every `spin` command in a
  shell block must be one the CLI has, with flags its help lists, and every `task` one spin's
  Taskfile has (after a `cd` into another checkout, that one's). So is every `spin` command a
  string of `src/lib/*.ts` or `src/components/*.astro` holds - the landing page's hero.
  `task reference:check` fails on one that is not.
- **A command the prose quotes**, `` `spin ssh` `` in a sentence, is held by `task commands`
  (`tools/commands`) to the CLI of the release the site documents: each must be one it has, with
  flags its help lists. It takes the CLI from that release, as `SOURCES_TOKEN`, checks it against
  the release's checksums, and keeps it in the user's cache, so it needs no checkout of spin. It is
  no part of the gate: whoever brings the site up to a release runs it.
- **The landing page claims only what a test checks end to end**: every `feature="…"` of a
  component and every claim of the hero (`src/lib/undo.ts`) must name a built row of the board that names an
  end-to-end test.
- **The AWS pages are held to spin-terraform-aws.** Updating and removing an installation are the
  module's README, included verbatim between its `<!-- BEGIN website:aws/update -->` and
  `<!-- BEGIN website:aws/remove -->` markers and their END: edit the README, not
  `aws/update.md` or `aws/remove.md`. On every `aws/` page, a `tofu state rm` or `tofu import`
  address must be a resource of the module, a `-var` and a `tofu output` a variable and an output
  of the root, and a snake_case name in backticks a variable or output of a module, or one of
  `notTerraformNames` with why. The names `aws/prerequisites.md` lists are the ones the
  installation's Route 53 records give, and the optional modules' beside them. A module ref,
  `?ref=`, is the module's newest release (`terraform.release` in `reference.json`, the newest tag
  the documented commit holds), which `task reference` rewrites it to.
- **Figures the code decides** - a volume's commit size, how much older a runner may be, how long
  CloudWatch keeps the logs - are `src/data/constants.json`, read from spin's constants and the
  module's defaults by `task reference`, and a page shows one with `<Value name="…" />`.
- **What a command prints** is the golden a test in spin holds it to, copied by `task reference`
  into `src/data/output` (`outputs` in `tools/refgen`) and shown with `<Output name="…" />`,
  never retyped. A page points at what matters in it without editing it: `mark="…"`, `ins="…"`
  and `del="…"` are text of the output, which the block marks wherever it occurs, and refgen
  fails on one the golden no longer has, so a change to what the command prints cannot take a
  mark away unseen. The Markdown twin is the plain block.
- **A figure said in prose has a line** in `tools/refgen/figures.txt`: every duration, size and
  count a hand-written page says outside `<Value>`, with the constant of spin's that decides it
  (`spin:<file>#<Constant> = 15m`), which `task reference:check` reads and holds the line to; with the text of a file
  that decides it where no constant does (`spin:<file> has "<text>"`); or with why nothing holds it. A figure with no line fails, and so does a line its page no longer says.
- **What a release is made of**, `reference/release.md`, is written from spin's `versions.yaml` at
  the release installations run (its spin-machine), that release's file in the image catalog on
  spin-terraform-aws's `catalog` branch - read and its signatures checked with go-tools' `catalog`,
  as the module's spin provider reads it - and the module's newest release.
- **Diagrams** are the ones spin and spin-terraform-aws draw beside their sources (`.dot`, `.d2`):
  `task reference` copies each into `src/assets/diagrams` and writes its words to
  `src/data/figures.json`, which a Markdown twin carries in the picture's place. The site draws
  none of its own. `<Figure name="…" caption="…" />` shows one.
- **For models**, the build writes `llms.txt` (every page, with its description),
  `llms-full.txt` (every page's Markdown) and a `.md` twin of each page, all from the same
  content (`src/pages/`). The build fails on a twin that still carries MDX: a component, an
  expression or a directive `src/lib/pages.ts` does not translate.
- **For search engines**, every page carries one JSON-LD graph (`src/lib/jsonld.ts`): the
  person and the organization under the blog's own `@id`s, the site, Spinbox as software and its
  public repositories, and on every page but the landing page a `TechArticle` of its own and the
  trail back to the landing page, from its topic in `nav.mjs`.
- **A link's preview** is the page's card: `src/pages/cards/` draws one for every page, the
  generated ones included, from its topic in `nav.mjs`, its title and its description, in brand's
  colours and faces (`src/lib/card.ts`, with satori), and `Head.astro` names it as the page's
  `og:image`. Nobody draws one by hand; the landing page's is its hero, the title beside the
  terminal's session (`src/pages/og.png.ts`). A hundred cards add
  some two seconds to the build.
- **The look** is spin-stack/brand's: its palette, checked there for contrast and perceptual
  distance on real panels and through colour-vision deficiencies, and the organization's mark.
  `task reference` copies them from brand at its pin (`BRAND=` to point elsewhere) into
  `src/styles/brand-*.css`, `src/assets/` and `public/`, and `task reference:check` fails on a
  copy that is not brand's; `src/styles/custom.css` says only how the site's parts use them.
- **The dashboard's screenshots** are the documented spin release's own: spin's `site-shots.yml`
  takes them on the KVM fleet (`dashboard/e2e/site.spec.ts`) and puts them on the release as
  `site-shots.tar.gz`, which `task sources` unpacks into `.sources/spin-site-shots` with the
  sources token. `task reference` copies the one of each test that shoots into
  `src/assets/shots` and records the release, the commit and the test in `src/data/shots.json`;
  `task reference:check` fails on a picture that is not the release's, and on a record of
  another release than the site documents. A release without the asset fails `task sources`,
  saying to give it one: `gh workflow run site-shots.yml -R spin-stack/spin -f tag=<tag>`.
  Geist and Geist Mono are served from the site, and the hero types a session spin printed: a snapshot, the
  disk removed from inside, the machine restored (`src/components/Hero.astro`, `Undo.astro`). `task links` fails a page that loads a
  script, a stylesheet, a font or an image from another site.
- The site is served at `SITE_URL` + `BASE_PATH`, by default `https://docs.spinbox.dev` and `/`.
  Content links from the root (`/concepts/network/`), and under another base the build puts it in
  front; `task links` fails on one it cannot resolve.
- **Links out of the site** are opened by `task links:external`, with no credential, as a reader
  would: every link to another site and every `ghcr.io` reference a page quotes. A page links
  only to spin-stack repositories a reader can open (`publicRepos` in `tools/refgen`).
- **Every branch is published** to Cloudflare Pages by `.github/workflows/pages.yml`, after `task
  check`: `task upload` puts `dist/` in the `spinbox-docs` project as its branch. `main` is
  production, at https://docs.spinbox.dev; any other branch is a preview at its own address,
  `https://<branch>.spinbox-docs.pages.dev/` (lowercased, anything else a hyphen, 28
  characters), and its pull request gets one comment that says it, edited at each push. A preview
  is public, as the repository is. `task deploy` builds and uploads from a checkout, and `task
  cf:setup` made the project once. Both need `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`,
  which CI has as secrets.
- **What a page may run** is its Content-Security-Policy, a `<meta>` Astro writes with a hash of
  every script and style it emits (`security` in `astro.config.mjs`): Starlight's inline scripts
  are hashed from its own components (`src/lib/csp.mjs`), and the build fails on an inline script
  a page's policy does not allow. Stylesheets are files, never inlined. `public/_headers` adds
  what a `<meta>` cannot say: HSTS, no framing, and no indexing of the pages.dev copies.
- **Analytics**: Cloudflare's Web Analytics beacon, which Cloudflare adds at the edge, and, when
  the repository variable `GTM_ID` holds a Google Tag Manager container, Google Analytics through
  it in production's build alone (`pages.yml` gives it to a push to `main`). `public/consent.js`,
  the same file as the blog's and spinbox.dev's, loads Tag Manager with every kind of storage
  denied and runs the cookie banner (vanilla-cookieconsent, `public/cookieconsent.*`, served from
  here so the CSP needs no other address). Accepting Analytics grants it; the answer is the
  `cc_cookie` cookie on spinbox.dev, shared by the three sites. "Cookie preferences" in the footer
  (`Footer.astro`) asks again, and a No after a Yes deletes Google's cookies.
  What is measured is set up in the container. With no ID the build has no script of Google's,
  no banner, and its policy names none of Google's addresses.
- **The site stays static, which is what keeps it free**: Pages serves static files without charge
  or limit, and bills a Function's requests as Workers requests. `task static`, in the gate and
  before every upload, fails on a `functions/` directory or a `_worker.js` in `dist/`.

## Contributing

Pull requests are welcome. One from a fork runs the Gate once a maintainer approves it, and never
deploys: it has none of the secrets an upload needs. Dependencies are locked and installed through [Socket Firewall](https://spin-stack.github.io/go-tools/sfw/),
which `sfw check` holds every install and every workflow to; `pnpm-workspace.yaml` names the few that
may run an install script, and a release must be a week old before it is taken.

A security problem in Spinbox goes to a private advisory, never an issue: see
[Reporting a vulnerability](https://docs.spinbox.dev/security/reporting/).

## License

Apache License 2.0, the code and the pages alike. See [LICENSE](LICENSE).
