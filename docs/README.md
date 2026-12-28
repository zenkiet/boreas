# Boreas docs

The public site for Boreas: the landing page and the documentation.

It is a SvelteKit 3 app using Svelte 5 runes and Tailwind 4, with the same conventions as `../frontend`. The guides live in `content/` as Markdown, so GitHub and the site show the same text; `assets/` holds the images the root README uses.

## Develop

```sh
pnpm install
pnpm dev
```

| Command      | Runs                                                              |
| ------------ | ----------------------------------------------------------------- |
| `pnpm check` | svelte-check, which must stay at 0 errors and 0 warnings          |
| `pnpm lint`  | oxlint with type-aware rules, including the FSD import boundaries |
| `pnpm fmt`   | oxfmt; `pnpm fmt:check` only checks                               |
| `pnpm knip`  | knip, for unused files, exports and dependencies                  |
| `pnpm test`  | Node's built-in runner on `src/**/*.spec.ts`                      |
| `pnpm build` | the static site into `build/`; `pnpm preview` serves it           |

## Structure

Feature-Sliced Design: `app > pages > widgets > entities > shared`. A layer imports only from the layers below it and enters a slice through its `index.ts`, using the `#` aliases in `package.json`.

- `app/`: tokens (`tokens.css` maps the design system into Tailwind) and base styles; the root layout is `routes/+layout.svelte`.
- `routes/`: thin SvelteKit routes. Every route is prerendered, so the build is a plain static site.
- `pages/{home,doc,api-operation,changelog}`, `widgets/{site-header,site-footer,docs-shell}`, `entities/{doc,api}`.
- `shared/content`: the navigation order and the types. `shared/server`: the Markdown pipeline, the docs collection, the OpenAPI model and the chat settings; it is server-only and runs at build time.

## Content

- A guide is a file in `content/` and appears once it is listed in `GROUPS` in `shared/content/site.ts`. `privacy.md` and `terms.md` are copies of the team app's legal texts: keep them word for word (oxfmt skips them). Its title is the file's `# heading` and its description is the first paragraph.
- Links between guides stay as written for GitHub (`tasks.md#lock-a-task-with-a-password`); the pipeline turns them into site routes, and `../` links into repository links.
- On narrow screens, tables with three or more columns and the Live streams table show one record at a time with its column labels. Keep the header row meaningful.
- A quote that starts with `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` renders as a callout, as it does on GitHub.
- The API reference under `/docs/api-reference` is generated from `../api/openapi.yaml`; its "Try it" dialog calls the reader's own server and sends nothing until Send is pressed.
- The deploy endpoint uses the cURL example from step 3 of `content/deploy-from-ci.md`. Keep that example in a Bash fence and use the `DIGEST` supplied by the pipeline.
- Search indexes individual guide sections, API operations and releases. Try a setting name such as `BOREAS_LOG_LEVEL`, a method and path, or a release number with or without the leading `v`.
- Every page also exists as Markdown at its own address plus `.md` (`/docs/tasks.md`, `/legal/help.md`, `/docs/index.md` for the introduction), and the site serves `/llms.txt`, `/llms-full.txt`, `/search.json`, `/sitemap.xml` and `/robots.txt`.

## Ask Bora

The Ask Bora button (⌘I) in the docs opens the Libredesk live chat, where Bora answers. The site reads these variables at build time:

| Variable                 | What it does                                                                           |
| ------------------------ | -------------------------------------------------------------------------------------- |
| `BOREAS_LIBREDESK_URL`   | Your Libredesk server, such as `https://support.example.com`                           |
| `BOREAS_LIBREDESK_INBOX` | The UUID of a Libredesk **Live chat** inbox                                            |
| `PUBLIC_SITE_URL`        | The site's address, used in canonical links, `llms.txt`, `robots.txt` and the site map |

The first two are the server's settings of the same name; without them, the docs have no Ask Bora button. Add the site's address to the inbox's trusted domains, or browsers refuse to open the chat.

```sh
BOREAS_LIBREDESK_URL=https://support.example.com BOREAS_LIBREDESK_INBOX=<inbox UUID> pnpm dev
```

## Deploy

On every push to `main`, `.github/workflows/docs.yml` checks and builds the site, then deploys it as a Cloudflare Worker with static assets (`wrangler.json`). You can also run the workflow manually with `workflow_dispatch`.

Complete these steps once per repository.

- In Cloudflare, create an API token with the **Workers Scripts: Edit** permission, and add the token and your account ID as the repository secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`.
- Attach your custom domain (e.g. `boreas.zenkiet.dev`) to the `boreas` Worker under **Workers & Pages › Settings › Domains & Routes**.
- Add the two Libredesk variables above as repository variables. `PUBLIC_SITE_URL` defaults to `https://boreas.zenkiet.dev` in the workflow; set the variable only to publish under another address.

`static/_headers` caches the hashed files under `/_app/immutable/` for a year, and `not_found_handling: "404-page"` serves the build's `404.html` with a 404 status for unknown paths. The Team app guide, the privacy policy and the terms are served at `/legal/help`, `/legal/privacy` and `/legal/terms` (`LEGAL` in `shared/content/site.ts`), the addresses the team app and its store listings link to.
