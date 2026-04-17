# Proof of Work — Personal Site Notes

## Core Philosophy

- The site is a **Proof of Work** hub, not a portfolio. Everything on it is evidence of doing, not signaling.
- **Strictly avoid what you have consumed.** No book lists, no course badges, no "technologies I know." If you didn't build it, write it, or ship it — it doesn't belong here.
- Different audiences (recruiters, CTOs, peers, hiring managers) all get the same URL. Each gravitates to the layer that matters to them.
- Old-school, content-heavy, minimal design. The simplicity signals confidence — the ideas speak for themselves.

---

## Site Sections

### 1. What I Do / Who I Am
- Short, human-written summary (2-3 paragraphs max)
- What you care about technically, what kind of problems you enjoy solving
- Not a LinkedIn summary — has personality

### 2. How I Work / Engineering Values (optional but high-impact)
- Not a tech stack list — your engineering principles
- Examples: "I prefer boring technology for critical paths," "I think observability matters more than test coverage"
- Proof of thinking, which only comes from doing

### 3. Org Level Projects
- NDA-safe format: problem → your role → architectural approach → outcome
- Example framing: "Designed a pipeline that reduced processing time from 4 hours to 12 minutes"
- No proprietary details — focus on the shape of the problem and your decisions

### 4. Personal Projects
- Fully yours, no NDA filter needed
- Link to repos with proper READMEs
- One-liner on what each project demonstrates

### 5. OSS PRs
- Link to specific contributions
- Shows you operate beyond "assigned ticket → wrote code → shipped"

### 6. Writeups
Two flavors:
- **Technical writeups** — how you solved something, architecture decisions, debugging war stories
- **Opinion pieces** — your take on a technology choice, a pattern you think is overused
- Even 4-5 solid posts signal serious depth
- Highest-leverage thing a backend engineer can do

### 7. Other Life
- Swimming, Cricket, Badminton, Bike Rides
- Makes you a person, not a GitHub profile
- Keep it light, keep it real

---

## Architecture — Option C (Hybrid)

### How It Works
1. Content lives as **markdown files** in a GitHub repo
2. A small script (Python/Node) runs via **GitHub Action** on every push
3. Script reads all markdown files → converts to a single **`data.json`**
4. Static frontend fetches that one JSON file and renders it

### Why This Option
- Edit markdown → push → site updates automatically
- Boring technology, you understand every moving part
- No framework, no CMS, no database, no admin panel
- No runtime API calls or rate limits
- Frontend stays dead simple (plain HTML/CSS/JS)

### Content Structure
```
/content
  /projects
    org-project-1.md
    org-project-2.md
  /personal
    side-project-1.md
  /oss
    pr-1.md
  /writeups
    some-deep-dive.md
  /life
    swimming.md
```

### Markdown File Format
Each file has frontmatter at the top:
```markdown
---
title: "Redesigned Payment Pipeline"
date: 2024-03-15
tags: [distributed-systems, kafka, postgres]
summary: "Cut processing time from 4 hours to 12 minutes by rearchitecting the batch pipeline into a streaming model."
---

Full content goes here...
```

### Build Pipeline
1. **GitHub Action** triggers on push to `main`
2. Script walks `/content` directory
3. Reads each `.md` file, parses frontmatter + body
4. Outputs a single `data.json` grouped by section
5. Deploys static site (GitHub Pages / Netlify / Cloudflare Pages)

### Hosting Options
- **GitHub Pages** — free, simplest, tied to repo
- **Netlify** — free tier, auto-deploys from GitHub
- **Cloudflare Pages** — free tier, fast CDN

---

## Key Reminders
- Content matters infinitely more than design for a backend engineer
- Start with writeups and case studies — they take time but compound
- A well-documented side project speaks louder than 50 half-finished repos
- Pin best repos, write proper READMEs
- The site can be dead simple — substance over polish
