# Example sites

Small sites, one per static site generator the app recognises, for trying features by hand (`pnpm dev`, add the site with this repository and the folder as its root) and for checking that what the app writes really builds.

| Folder | Generator | Build | Starts with |
|---|---|---|---|
| `hugo/` | Hugo | `hugo` | built-in RSS on (`/index.xml`) |
| `zola/` | Zola | `zola build` | feed off (`generate_feeds = false`) |
| `jekyll/` | Jekyll | `bundle install && bundle exec jekyll build` | no feed (no `jekyll-feed`) |
| `astro/` | Astro 5 | `npm install && npx astro build` | no feed |
| `eleventy/` | Eleventy 3 | `npm install && npx eleventy` | no feed |

Each has two posts under a `posts` collection. Keep them minimal: no themes, no styling. They are not part of the pnpm workspace, and their installs and build output are gitignored. Each site has its own `package.json` or `Gemfile`, so its installs stay in its own folder.

To reset one after an experiment: `git checkout -- examples/<name>`.
