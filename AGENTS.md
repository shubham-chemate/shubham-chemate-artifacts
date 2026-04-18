# AGENTS.md

Context for AI agents working on this repo. Read this before making changes.

## What this is

A personal **Proof of Work** site for Shubham Chemate. It is intentionally **not** a traditional portfolio — no "technologies I know" badges, no book lists, no consumed-content signaling. Everything on it is evidence of building, writing, or shipping.

Full philosophy notes live in `proof-of-work-site-notes.md`. Read it.

## Current state

**Frontend (done):**
- Static HTML/CSS/JS. No frameworks. No build step yet.
- 4 pages: `index.html` (Work, default landing), `projects.html`, `oss.html`, `writeups.html`
- `style.css` — light + dark mode via `prefers-color-scheme`
- `script.js` — scroll-to-reveal sticky header

**Content:**
- All entries are filler/placeholder. Real content hasn't been written yet.

**Backend (not started):**
- The planned pipeline (markdown files → GitHub Action → single `data.json` → static frontend renders it) described in `proof-of-work-site-notes.md` is **not** built. No `/content` directory exists yet.
- No hosting configured. No GitHub Actions workflow.

## How to run

Open `index.html` in a browser:

```
open index.html
```

No server, no build, no dependencies.

## Design rules

These are hard rules, not preferences. They have been explicitly chosen through iteration and should not be relitigated without the user's input.

1. **"This is a page, read it" — not "this is an app, use it."**
   The site is a document. Reject UI patterns that make it feel like a dashboard or SaaS app (cards with hover lifts, heavy rounded corners on content areas, toggles, spinners, admin chrome).

2. **Flat lists with dividers, not cards.**
   Entries use `.entry` with a bottom border. No surrounding card shell. Cards were tried and rejected.

3. **System fonts for body, JetBrains Mono for headings/nav/meta.**
   Don't load additional body fonts. The system stack is intentional.

4. **Dark mode via `prefers-color-scheme` only. No toggle button.**
   A toggle is a UI feature. This site is a document. Let the OS decide.

5. **Color identity is accent-only.**
   All sections share the same background and border. Only `--accent` changes per section. Do **not** reintroduce per-section backgrounds — this was explicitly rejected as "rainbow-ish."
   - Light: content is slate (`#e8eaed`), surroundings are white (`#fff`)
   - Dark: content is deepest (`#131315`), surroundings are lighter (`#222224`) — the content feels sunken

6. **Header tabs span full width, 4 equal segments.**
   No gaps between tabs. Active tab background matches content background (tab flows into page).

7. **Footer is a tight, quiet footnote.**
   Small gray text, no border, minimal padding. Its color does NOT change with sections (stays neutral).

## Content rules

From the proof-of-work philosophy:

- **Never list things the user consumed.** No book lists, course badges, or "technologies I know." Only evidence of doing.
- **Org-level work must be NDA-safe.** Frame as: problem → role → architectural approach → outcome. No proprietary details.
- **Writeups are highest-leverage.** Technical deep-dives and opinion pieces both belong here.

## File map

```
/
├── index.html              # Work section (default landing)
├── projects.html           # Personal projects
├── oss.html                # Open source contributions
├── writeups.html           # Technical writeups + opinions
├── style.css               # All styles (single file, intentional)
├── script.js               # Scroll-to-reveal header
├── proof-of-work-site-notes.md   # Full project philosophy & plan
├── README.md               # Minimal (just "my portfolio")
└── AGENTS.md               # This file
```

## Conventions

- **One CSS file.** Don't split into modules — too small to justify.
- **Section identity via `body.s-*` class.** E.g. `<body class="s-work">`. Each section page sets its own class. `--accent` is derived from this.
- **No JS frameworks or dependencies.** `script.js` is plain vanilla JS.
- **Commit new features and fixes with short, specific messages.** Follow existing style (see `git log`).

## What the user plans next

1. Replace all filler content with real entries.
2. Decide where to place "Shubham Chemate" as a name/signature (removed from header).
3. Build the markdown → JSON pipeline (the "backend" phase).
4. Add "Life" section (swimming, cricket, badminton, bike rides) — kept as TODO for now.
5. Set up hosting (GitHub Pages / Netlify / Cloudflare Pages) + GitHub Actions for auto-deploy.

## What to avoid

- Don't introduce frameworks, CMSes, bundlers, or TypeScript. "Boring technology" is the rule.
- Don't add features not requested — the user explicitly prefers terse, minimal implementations.
- Don't create documentation files unless asked.
- Don't change the design rules above without discussing first. They were chosen deliberately.
