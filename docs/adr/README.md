# Architecture decisions

Each ADR records one decision: the context, what was decided, the consequences and how to
check it. Use [TEMPLATE.md](TEMPLATE.md) for a new one. The number is permanent; never reuse
one. A decision that changes is a new ADR that supersedes the old one.

| # | Title | Status | Date |
|---|---|---|---|
| [0001](0001-go-core-native-swift-shells.md) | One Go core, native Swift shells | accepted | 2026-12-16 |
| [0002](0002-module-path-and-product-name.md) | Module path `github.com/Omasiv/app/core` and product name omasiv | accepted | 2026-12-16 |
| [0003](0003-git-is-the-sync-layer.md) | Git is the sync layer, with no worktree | accepted | 2026-12-16 |
| [0004](0004-partial-clone-with-full-history.md) | Partial clone with full history (`blob:none`), not depth 1 | superseded by 0106 | 2026-12-16 |
| [0005](0005-two-layer-git-design.md) | Two layers: a git-terms layer under a product layer | accepted | 2026-12-16 |
| [0006](0006-merge-free-path-scoped-conflicts.md) | Merge-free sync with path-scoped conflicts | accepted | 2026-12-16 |
| [0007](0007-leased-atomic-ref-updates.md) | Every ref update states the value it replaces (leased, atomic) | accepted (verified) | 2026-12-16 |
| [0008](0008-drafts-as-branches-with-trailers.md) | Drafts are branches, described by commit trailers | accepted | 2026-12-16 |
| [0009](0009-v1-scope-single-clone-mode.md) | v1 scope: one clone mode | accepted | 2026-12-16 |
| [0010](0010-swift-bridge-basic-types-and-typed-errors.md) | Go-to-Swift boundary: basic types, typed errors, events | accepted | 2026-12-16 |
| [0011](0011-host-os-pieces-as-core-interfaces.md) | OS pieces are interfaces defined by the core | accepted | 2026-12-16 |
| [0012](0012-tests-use-in-process-git-server.md) | Tests use an in-process git server; no network in unit tests | accepted | 2026-12-16 |
| [0013](0013-draft-sync-replays-by-path.md) | Draft sync replays non-clashing paths; a clash is a per-path choice | accepted | 2026-12-17 |
| [0014](0014-deploy-hosts-read-only-providers.md) | Deploy hosts are read-only providers behind one interface | accepted | 2026-12-17 |
| [0015](0015-object-storage-s3-sigv4.md) | Object storage is a hand-written SigV4 S3 client in the core | accepted | 2026-12-17 |
| [0016](0016-fediverse-provider-mastodon-api.md) | Fediverse posting through the user's own server, Mastodon-API provider | accepted | 2026-12-17 |
| [0017](0017-atproto-protocol-client.md) | The atproto client is a stateless protocol package; the shell owns the sign-in redirect | accepted | 2026-12-17 |
| [0018](0018-standard-site-product-layer.md) | The standard.site product layer: settings, records and Bluesky posts, above the protocol client | accepted | 2026-12-17 |
| [0019](0019-frontmatter-line-patching.md) | Frontmatter line patching, and an entry's atproto link | accepted | 2026-12-17 |
| [0020](0020-schema-config-readers.md) | Reading the site's config: omasiv.yml, .pages.yml and Decap | accepted | 2026-12-17 |
| [0021](0021-schema-inference-adapters.md) | Inferring a schema from a site's files: generator adapters | accepted | 2026-12-17 |
| [0022](0022-schema-writer-preserves-the-file.md) | Writing the schema back to its config file, preserving the rest | accepted | 2026-12-17 |
| [0023](0023-content-layer-entries-over-fs.md) | The content layer: listing and reading entries over a file system view | accepted | 2026-12-17 |
| [0024](0024-content-drafts-saves-deletes.md) | Entries in drafts: draft rows, edits and deletes over the site's drafts | accepted | 2026-12-17 |
| [0025](0025-publish-with-atproto-records.md) | Publishing a draft with its atproto document records | accepted | 2026-12-17 |
| [0026](0026-atproto-site-enable-disable.md) | Turning a site's atproto publishing on, changing it, and off | accepted | 2026-12-17 |
| [0027](0027-bluesky-settings-and-config-fetch.md) | Bluesky cross-posting settings in the schema, and fetching config before it is read | accepted | 2026-12-17 |
| [0028](0028-bluesky-posting.md) | Posting an entry to Bluesky, and fetching entries before they are read | accepted | 2026-12-17 |
| [0029](0029-product-sections-in-the-schema.md) | The product sections in the schema | accepted | 2026-12-17 |
| [0030](0030-post-media-and-card-thumbnails.md) | Post images and card thumbnails | accepted | 2026-12-17 |
| [0031](0031-fediverse-posting.md) | Posting an entry to the fediverse, and reading its replies | accepted | 2026-12-17 |
| [0032](0032-fediverse-settings.md) | The fediverse settings flow, and where the sign-in lives | accepted | 2026-12-17 |
| [0033](0033-micropub-settings.md) | The Micropub settings flow | accepted | 2026-12-17 |
| [0034](0034-devto-settings.md) | The dev.to settings flow | accepted | 2026-12-17 |
| [0035](0035-micropub-posting.md) | Posting entries to Micropub | accepted | 2026-12-17 |
| [0036](0036-devto-posting.md) | Posting entries to dev.to | accepted | 2026-12-17 |
| [0037](0037-entry-history-restore-new-move.md) | Entry history, restore, new entries and moves | accepted | 2026-12-17 |
| [0038](0038-held-work.md) | Held work: Bluesky replies and reactions, and auto posting on publish | accepted | 2026-12-17 |
| [0039](0039-entry-gaps-duplicate-bundles.md) | Entry gaps: duplicate, page bundles in moves and restores, and a shared draft check | accepted | 2026-12-17 |
| [0040](0040-move-entries-between-collections.md) | Moving entries between collections, and file names from fields | accepted | 2026-12-17 |
| [0041](0041-links-and-backlinks.md) | Links, backlinks and broken links | accepted | 2026-12-17 |
| [0042](0042-external-link-checks.md) | External link checks | accepted | 2026-12-17 |
| [0043](0043-read-api-for-the-shells.md) | The read API for the shells | accepted | 2026-12-17 |
| [0044](0044-write-api-for-the-shells.md) | The write API for the shells: edits, drafts and discard | accepted | 2026-12-17 |
| [0045](0045-publish-and-sync-api.md) | The publish and sync API: sending drafts to origin, and choosing sides | accepted | 2026-12-17 |
| [0046](0046-history-api.md) | The history API: earlier versions of an entry | accepted | 2026-12-17 |
| [0047](0047-bluesky-settings-and-posting-api.md) | The Bluesky API: settings, previews and posts | accepted | 2026-12-17 |
| [0048](0048-micropub-settings-and-posting-api.md) | The Micropub API: settings, previews and posts | accepted | 2026-12-17 |
| [0049](0049-fediverse-settings-and-posting-api.md) | The fediverse API: settings, previews and posts | accepted | 2026-12-17 |
| [0050](0050-fediverse-sign-in-api.md) | The fediverse sign-in API | accepted | 2026-12-17 |
| [0051](0051-bluesky-sign-in-api.md) | The Bluesky sign-in API | accepted | 2026-12-17 |
| [0052](0052-micropub-sign-in-api.md) | The Micropub sign-in API | accepted | 2026-12-17 |
| [0053](0053-devto-settings-and-posting-api.md) | The dev.to settings, sign-in and posting API | accepted | 2026-12-17 |
| [0054](0054-media-library.md) | The media library | accepted | 2026-12-17 |
| [0055](0055-media-upload-replace-and-convert.md) | Uploading, replacing and converting media | accepted | 2026-12-17 |
| [0056](0056-media-edit-and-metadata.md) | Editing images, and their alt text and focal point | accepted | 2026-12-17 |
| [0057](0057-media-export-and-delete.md) | Exporting and deleting library files | accepted | 2026-12-17 |
| [0058](0058-codecs-without-system-libraries.md) | Image codecs without system libraries | accepted | 2026-12-17 |
| [0059](0059-maps-foundation.md) | Maps, first slice: the map file, and list, get, create and delete | accepted | 2026-12-17 |
| [0060](0060-maps-layout-and-discovery.md) | Maps, second slice: layout, discovery and the drawn graph | accepted | 2026-12-17 |
| [0061](0061-maps-edit.md) | Editing a map | accepted | 2026-12-17 |
| [0062](0062-maps-render-and-export.md) | Rendering and exporting a map | accepted | 2026-12-17 |
| [0063](0063-site-overview.md) | Site overview | accepted | 2026-12-17 |
| [0064](0064-search.md) | Search | accepted | 2026-12-17 |
| [0065](0065-site-copy.md) | Copying an entry between sites (first slice) | accepted | 2026-12-17 |
| [0066](0066-reader.md) | The Reader: feed subscriptions, items and read state (first slice) | accepted | 2026-12-17 |
| [0067](0067-reader-discovery.md) | Reader discovery | accepted | 2026-12-17 |
| [0068](0068-reader-refresh-scheduling.md) | Reader refresh scheduling | accepted | 2026-12-17 |
| [0069](0069-reader-readable-copies.md) | Readable copies in the Reader | accepted | 2026-12-17 |
| [0070](0070-reader-hacker-news-threads.md) | Hacker News threads in the Reader | accepted | 2026-12-17 |
| [0071](0071-library-repository.md) | The library repository | accepted | 2026-12-17 |
| [0072](0072-library-notes.md) | Notes in the library | accepted | 2026-12-17 |
| [0073](0073-library-scratchpad.md) | The library scratchpad and extraction | accepted | 2026-12-17 |
| [0074](0074-library-saved-items.md) | Saved items in the library | accepted | 2026-12-17 |
| [0075](0075-library-sync.md) | Library sync | accepted | 2026-12-17 |
| [0076](0076-reader-repository.md) | The Reader repository set-up | accepted | 2026-12-17 |
| [0077](0077-reader-subscriptions-in-the-repository.md) | Reader subscriptions in the Reader repository | accepted | 2026-12-17 |
| [0078](0078-reader-repository-sync.md) | Reader repository sync | accepted | 2026-12-18 |
| [0079](0079-reader-opml-import.md) | Importing an OPML file into the Reader repository | accepted | 2026-12-18 |
| [0080](0080-validation-rules-and-missing-images.md) | Validation rules and missing images in the site overview | accepted | 2026-12-18 |
| [0081](0081-rules-from-decap-and-pages-cms-and-the-publish-gate.md) | Rules from Decap and Pages CMS, and blocking a publish that breaks them | accepted | 2026-12-18 |
| [0082](0082-gitlab-sign-in.md) | GitLab sign-in (gitlab.com) | accepted | 2026-12-18 |
| [0083](0083-site-feed-and-robots.md) | Site feed and robots.txt for Astro sites | accepted | 2026-12-18 |
| [0084](0084-feed-and-robots-for-hugo-and-zola.md) | Feed, robots.txt and sitemap settings for Hugo and Zola | accepted | 2026-12-18 |
| [0085](0085-feed-robots-and-sitemap-for-jekyll-and-eleventy.md) | Feed, robots.txt and sitemap for Jekyll and Eleventy | accepted | 2026-12-18 |
| [0086](0086-hugo-yaml-and-json-configs.md) | Hugo YAML and JSON configs | accepted | 2026-12-18 |
| [0087](0087-old-versions-use-the-current-schema.md) | Old versions are read with the current schema | accepted | 2026-12-18 |
| [0088](0088-build-marker-for-deploy-status.md) | Build marker for deploy status | accepted | 2026-12-18 |
| [0089](0089-seo-completion.md) | SEO completion: sharing tags, the Astro sitemap and collection SEO fields | accepted | 2026-12-18 |
| [0090](0090-collections-from-the-app.md) | Creating and editing collections from the app | accepted | 2026-12-18 |
| [0091](0091-reader-explore.md) | Reader Explore: curated lists and the Standard.site directory, fetched at runtime (core) | accepted | 2026-12-18 |
| [0092](0092-feed-item-limits-for-hugo-and-jekyll.md) | Feed item limits for Hugo and Jekyll | accepted | 2026-12-18 |
| [0093](0093-live-feed-check.md) | Live feed check | accepted | 2026-12-18 |
| [0094](0094-collection-definitions-read.md) | Reading collection definitions for the editor | accepted | 2026-12-18 |
| [0095](0095-apple-shell-one-project-shared-frameworks.md) | Apple shell: one project, shared frameworks | accepted | 2026-12-18 |
| [0096](0096-github-sign-in.md) | GitHub sign-in (github.com) | accepted | 2026-12-18 |
| [0097](0097-first-screens-onboarding-sites.md) | First screens: onboarding, site list, site details | accepted | 2026-12-18 |
| [0098](0098-repositories-to-pick-from.md) | Repositories to pick from after sign-in | accepted | 2026-12-18 |
| [0099](0099-device-state-in-icloud.md) | Device state in iCloud: accounts, sites and tokens | accepted | 2026-12-18 |
| [0100](0100-mac-app-unsandboxed-for-live-preview.md) | The Mac app runs unsandboxed, so the live preview can run the site generator | accepted | 2026-12-18 |
| [0101](0101-two-mac-release-builds.md) | Two Mac release builds: sandboxed for the Mac App Store, unsandboxed for Developer ID | accepted | 2026-12-18 |
| [0102](0102-site-list-grouping-health-activity.md) | Site list grouping, health and activity | proposed | 2026-12-18 |
| [0103](0103-deploy-status-bridge.md) | Deploy status bridge: a site's last build from its deploy host | accepted | 2026-12-18 |
| [0104](0104-activity-log-kept-by-the-shell.md) | Activity log kept on the device by the shell | accepted | 2026-12-18 |
| [0105](0105-adaptive-layouts-per-screen-and-target.md) | Adaptive layouts per screen and target, from one registry | accepted | 2026-12-19 |
| [0106](0106-full-clone-with-blobs-on-device.md) | Full clone with blobs on device, superseding the partial clone | accepted | 2026-12-19 |
| [0107](0107-ipad-uses-the-mac-sidebar.md) | The iPad uses the Mac's sidebar layout, amending ADR 0105 for the iPad target | accepted | 2026-12-19 |
| [0108](0108-layout-target-follows-the-window.md) | The layout target follows the window's width, and views read it from the environment | accepted | 2026-12-19 |
| [0109](0109-derived-site-ids-and-sync-on-foreground.md) | A site's id is derived from its repository, and the device syncs when it comes to the foreground | accepted | 2026-12-19 |
| [0110](0110-explicit-icloud-restore-and-device-sync-setting.md) | iCloud sync is a per-device choice, and onboarding restores from iCloud explicitly | accepted | 2026-12-19 |
| [0111](0111-the-split-column-is-the-page-frame.md) | A page in the split view's detail column fills the column; the frame is not centred again | accepted | 2026-12-19 |
| [0112](0112-app-settings-and-sync-offline.md) | App settings are one sheet with tabs grouped as the app's own, and Sync & offline is the first | accepted | 2026-12-19 |
| [0113](0113-settings-root-list-and-pages.md) | Settings is a root list of rows, each row a page; the Duo's book posture shows the page beside the list | accepted | 2026-12-19 |
| [0114](0114-settings-open-changes-the-sidebar.md) | With Settings open, the Mac's and iPad's sidebar becomes the settings' nav | accepted | 2026-12-19 |
| [0115](0115-mac-settings-pages-as-grouped-forms.md) | The Mac's settings pages are grouped forms, and the action on a settings row uses glass where macOS 26 provides it | accepted | 2026-12-19 |
| [0116](0116-grouped-site-list-on-mac-and-ipad.md) | The site list on the Mac and iPad is a grouped page, with one column header and the main action as glass | accepted | 2026-12-19 |
| [0118](0118-site-page-margin-and-type-on-ipad.md) | The site page margin is 20 pt on the iPad and 24 pt elsewhere, shared by the site list and the overview; the iPad's list text is larger | accepted | 2026-12-19 |
| [0119](0119-remove-a-site-keeps-its-clone.md) | Removing a site from the list marks it removed in the device state and keeps its clone on the device | accepted | 2026-12-19 |
| [0120](0120-remove-a-site-deletes-its-clone.md) | Removing a site deletes its clone folder too, after an explicit confirmation; supersedes ADR 0119's keep-the-folder decision | accepted | 2026-12-19 |
| [0121](0121-sign-in-sync-is-a-note-not-a-failure.md) | A sign-in that cannot move into iCloud Keychain is a note, not a failure; the sites still sync and restore | accepted | 2026-12-19 |
| [0122](0122-sites-sync-through-cloudkit.md) | Sites and sign-in records sync through CloudKit, not the iCloud key-value store | accepted | 2026-12-19 |
| [0123](0123-activity-page-layout-and-actions.md) | The Activity page is one column with a site filter, and each event records its action; amends ADR 0104 | accepted | 2026-12-19 |
| [0124](0124-health-page-groups-issues-by-problem.md) | The Health page groups issues by problem, and its rows have no actions yet | accepted | 2026-12-19 |
| [0125](0125-several-git-accounts-per-host.md) | Several git accounts per host, each with a derived id, and each site names its account; amends ADR 0099 and 0122 | accepted | 2026-12-19 |
| [0126](0126-several-deploy-tokens-per-host.md) | Several deploy tokens per host, checked before they are saved, and a site picks its project from a list; amends ADR 0103 | accepted | 2026-12-19 |
| [0127](0127-appearance-is-a-device-setting.md) | Theme and palette are settings of the device, and `Palette` reads one observed choice | accepted | 2026-12-19 |
| [0128](0128-service-accounts.md) | Accounts on outside services are one kind of synced record, and a Bluesky session stays on its device; amends ADR 0126 | accepted | 2026-12-19 |
| [0129](0129-browser-sign-in-returns-to-the-app.md) | A browser sign-in returns to the app's own address, and Bluesky knows the app by a file on omasiv.com; amends ADR 0017, 0050 and 0051 | accepted | 2026-12-19 |
| [0130](0130-forms-open-as-dialogs-and-sheets.md) | Forms that add or edit open over the page, as a dialog or a bottom sheet; amends ADR 0112 | accepted | 2026-12-20 |
| [0131](0131-library-and-reader-repositories-in-the-app.md) | The app keeps the Library and the Reader in its own folder, and the choice of repository follows the user; amends ADR 0071 | accepted | 2026-12-20 |
| [0132](0132-the-library-screen-shows-saved-links-first.md) | The Library screen starts with saved links, and shows a copy as native text; amends ADR 0074 | accepted | 2026-12-20 |
| [0133](0133-a-saved-copy-is-read-in-a-text-view-and-loads-its-pictures.md) | A saved copy is read in the system's text view, and loads its pictures when it opens; amends ADR 0132 | accepted | 2026-12-20 |
| [0134](0134-reading-options.md) | The user sets the type of what they read, from the page or the settings | accepted | 2026-12-20 |
| [0135](0135-notes-are-written-in-the-app-and-saved-when-the-user-leaves.md) | Notes are written in a native editor, and saved when the user leaves them | accepted | 2026-12-20 |
| [0136](0136-one-markdown-editor-of-our-own.md) | One Markdown editor of our own, for every device | accepted | 2026-12-20 |
| [0137](0137-the-library-in-two-panes.md) | A list beside its open item is a panel, and each pane has its own buttons | accepted | 2026-12-20 |
| [0138](0138-a-note-made-from-the-scratchpad-takes-the-passage-out.md) | A note made from the scratchpad takes the passage out, and its link takes the passage's place | accepted | 2026-12-20 |
| [0139](0139-links-from-other-apps-wait-in-an-inbox.md) | A link shared from another app waits in an inbox, and the app saves it | accepted | 2026-12-20 |
| [0140](0140-shared-text-becomes-a-quote-a-note-or-scratchpad-text.md) | Text shared from another app becomes a quote, a note or scratchpad text | accepted | 2026-12-20 |
| [0141](0141-maps-live-in-the-library.md) | Maps live in the Library | accepted | 2026-12-20 |
| [0142](0142-maps-are-a-native-canvas-arranged-by-the-core.md) | Maps are a native canvas, arranged by the core | accepted | 2026-12-20 |
| [0143](0143-a-map-can-show-the-posts-of-sites.md) | A map can show the posts of sites | accepted | 2026-12-20 |
| [0144](0144-a-map-is-behind-the-library-panel.md) | On the iPad a map is behind the Library's panel | accepted | 2026-12-20 |
| [0145](0145-a-map-is-edited-from-its-card.md) | A map is edited from its card | accepted | 2026-12-20 |
| [0146](0146-a-map-is-exported-as-a-file.md) | A map is exported as a file | accepted | 2026-12-20 |
| [0147](0147-the-reader-opens-on-posts-from-every-feed.md) | The Reader opens on the posts of every feed | accepted | 2026-12-20 |
| [0148](0148-the-reader-screens.md) | The Reader's list and open post | accepted | 2026-12-20 |
| [0149](0149-flat-panes-with-their-buttons-above-them.md) | The panes are flat, and each has its buttons above it | accepted | 2026-12-20 |
| [0150](0150-feeds-are-managed-in-one-list.md) | Feeds are managed in one list | accepted | 2026-12-20 |
| [0151](0151-every-way-to-add-a-feed-is-in-one-dialog.md) | Every way to add a feed is in one dialog | accepted | 2026-12-20 |
| [0152](0152-searching-posts-and-the-icons-of-feeds.md) | Searching posts, and the icons of feeds | accepted | 2026-12-20 |
| [0153](0153-a-feed-goes-to-its-new-address.md) | A feed goes to its new address with its posts | accepted | 2026-12-20 |
| [0154](0154-one-player-in-a-floating-pill.md) | One player for podcasts, in a floating pill | accepted | 2026-12-20 |
| [0155](0155-bluesky-and-standard-site-feeds.md) | Bluesky accounts and Standard.site publications are feeds | accepted | 2026-12-21 |
| [0156](0156-a-debug-build-signs-in-to-bluesky-without-the-file.md) | A debug build signs in to Bluesky without the file | accepted | 2026-12-21 |
| [0157](0157-a-feed-of-everyone-an-account-follows.md) | A feed of everyone an account follows | accepted | 2026-12-21 |
| [0158](0158-the-code-is-mpl-2-0.md) | The code is licensed MPL-2.0 | accepted | 2026-12-21 |
| [0159](0159-the-standard-site-directory-is-a-list.md) | The Standard.site directory is a list in Add a feed | accepted | 2026-12-21 |
| [0160](0160-the-player-has-a-sleep-timer.md) | The player has a sleep timer | accepted | 2026-12-21 |
| [0161](0161-chapters-airplay-and-a-list-in-the-player.md) | Chapters, AirPlay and a list in the player | accepted | 2026-12-21 |
| [0162](0162-the-full-player-covers-the-window.md) | The full player covers the window | accepted | 2026-12-21 |
| [0163](0163-the-phone-reader-starts-with-its-feeds.md) | The phone's Reader starts with its feeds | accepted | 2026-12-21 |
| [0164](0164-a-hinge-split-ends-on-the-crease.md) | A hinge split ends on the crease of the window | accepted | 2026-12-21 |
| [0165](0165-video-episodes-and-youtube-videos.md) | Video episodes play in the player; YouTube videos play in the post when tapped | accepted | 2026-12-21 |
| [0166](0166-pictures-in-notes.md) | Pictures in notes are files beside the notes, named by their bytes | accepted | 2026-12-21 |
| [0167](0167-the-librarys-media.md) | The Library's media lists its pictures with the notes that use them | accepted | 2026-12-21 |
| [0168](0168-the-librarys-lists-are-in-the-sidebar.md) | The Library's lists are in the sidebar, and the phone starts with them | accepted | 2026-12-21 |
| [0169](0169-sync-is-in-the-bar.md) | Syncing the Library and the Reader is a button in the bar | accepted | 2026-12-21 |
| [0170](0170-pictures-can-be-pasted-and-dropped.md) | Pictures can be pasted and dropped into a note | accepted | 2026-12-21 |
| [0171](0171-deleting-pictures-from-the-media-grid.md) | Pictures are deleted from the grid, several at once, and leave no broken links | accepted | 2026-12-21 |
| [0172](0172-a-post-on-a-map-opens-in-the-app.md) | A post on a map opens in the app, to read | accepted | 2026-12-21 |
| [0173](0173-a-deleted-picture-leaves-no-link-behind.md) | A deleted picture leaves no link behind, and placeholders are told apart by a tag | accepted | 2026-12-21 |
| [0174](0174-the-open-duo-keeps-the-lists-buttons-in-its-rail.md) | The open Duo keeps the list's buttons in its rail, as the closed Duo does | accepted | 2026-12-21 |
| [0175](0175-settings-on-the-open-duo-is-a-panel-like-the-readers.md) | Settings on the open Duo is a panel like the Reader's | accepted | 2026-12-21 |
| [0176](0176-the-site-lists-buttons-are-in-the-open-duos-rail.md) | The site list's buttons are in the open Duo's rail too | accepted | 2026-12-21 |
| [0177](0177-a-site-shows-fetch-only-when-there-is-something-to-fetch.md) | A site shows Fetch only when there is something to fetch | accepted | 2026-12-21 |
| [0178](0178-a-collection-is-a-list-to-search-sort-and-open.md) | A site's collection is a list to search, sort, filter and open | accepted | 2026-12-21 |
| [0179](0179-a-post-is-edited-in-place-and-saved-to-its-draft.md) | A post is edited in place, saved to its draft as it is typed, with its fields in an inspector | accepted | 2026-12-21 |
| [0180](0180-the-fields-inspector-follows-pressroom.md) | The fields inspector follows Pressroom's field pane | accepted | 2026-12-21 |
| [0181](0181-site-pages-on-the-mac-and-ipad-follow-pressrooms-window.md) | Site pages on the Mac and the iPad follow Pressroom's window | accepted | 2026-12-22 |
| [0182](0182-a-collection-on-the-mac-and-ipad-is-a-table.md) | A collection on the Mac and the iPad is a table, with Pressroom's filter bar | accepted | 2026-12-22 |
| [0183](0183-many-posts-are-changed-at-once-by-one-core-call.md) | Many posts are changed at once by one core call, each in its own draft | accepted | 2026-12-22 |
| [0184](0184-a-new-post-starts-blank-and-is-made-on-its-first-save.md) | A new post starts as a blank page and is made on its first save | accepted | 2026-12-22 |
| [0185](0185-an-open-post-turns-the-sidebar-into-its-own.md) | An open post turns the sidebar into its own, as Craft does | accepted | 2026-12-22 |
| [0186](0186-a-posts-bar-has-publish-its-menu-and-the-reading-controls.md) | A post's bar has Publish, its ⋯ menu, and the reading controls | accepted | 2026-12-22 |
| [0187](0187-the-post-editor-formats-and-inserts-as-pressrooms-did.md) | The post editor formats and inserts as Pressroom's did | accepted | 2026-12-22 |
| [0188](0188-focus-mode-centres-the-line-and-dims-the-rest.md) | Focus mode centres the line and dims the rest, as Pressroom's did | accepted | 2026-12-22 |
| [0189](0189-a-posts-picture-goes-in-the-posts-draft.md) | A post's picture goes in the post's draft | accepted | 2026-12-22 |
| [0190](0190-site-pages-share-the-grouped-form.md) | The site's pages share the grouped form | accepted | 2026-12-22 |
| [0191](0191-deploys-is-the-hosts-build-history.md) | Deploys is the host's build history, with each build's log | accepted | 2026-12-22 |
| [0192](0192-site-settings-pages.md) | A site's settings are seven pages in the sidebar | accepted | 2026-12-22 |
| [0193](0193-site-icon-and-unpushed-warning.md) | A site's icon comes from its live address, and removing a site counts its unpushed drafts | accepted | 2026-12-22 |
| [0194](0194-site-icon-fetched-when-added.md) | A site's icon is fetched when the site is added | accepted | 2026-12-22 |
| [0195](0195-deploy-page-and-build-marker-switch.md) | The Deploy settings page, with the build marker as a switch that publishes | accepted | 2026-12-22 |
| [0196](0196-feed-and-seo-settings-pages.md) | The Feed and SEO settings pages | accepted | 2026-12-22 |
| [0197](0197-open-web-settings-page.md) | The Open web settings page: a site's cross-post destinations | accepted | 2026-12-22 |
| [0198](0198-a-feed-the-site-made-its-own-way.md) | A feed the site made its own way is found, shown and kept | accepted | 2026-12-22 |
| [0199](0199-cross-posts-at-publish.md) | Publishing an entry offers its cross-posts, then sends them | accepted | 2026-12-22 |
| [0200](0200-posted-to-in-the-post-sidebar.md) | A post's sidebar shows where it was posted, and posts it later | accepted | 2026-12-22 |
| [0201](0201-collections-settings-page.md) | The Collections settings page | accepted | 2026-12-22 |
| [0202](0202-media-settings-page.md) | The Media settings page | accepted | 2026-12-22 |
| [0203](0203-collection-icons.md) | A collection's sidebar icon | accepted | 2026-12-22 |
| [0204](0204-skip-and-unlink-cross-posts.md) | Skip and unlink on a post's Posted cards | accepted | 2026-12-22 |
| [0205](0205-the-phones-post-sheet.md) | The phone's post sheet | accepted | 2026-12-22 |
| [0206](0206-standard-site-settings.md) | Standard.site on the Open web page | accepted | 2026-12-22 |
| [0207](0207-standard-site-records-on-publish.md) | Posts recorded on Standard.site when they are published | accepted | 2026-12-22 |
| [0208](0208-no-save-history-setting.md) | No "how saves are kept" setting | accepted | 2026-12-22 |
| [0209](0209-waiting-records-kept-on-device.md) | Waiting Standard.site records are kept on the device across restarts | accepted | 2026-12-22 |
| [0210](0210-leave-out-deletes-the-record.md) | Leaving a post out of Standard.site deletes its record | accepted | 2026-12-22 |
| [0211](0211-site-public-folder.md) | A site's public folder is one setting, inferred until it is chosen | accepted | 2026-12-22 |
| [0212](0212-batch-publish.md) | A site's waiting drafts publish together, in one push | accepted | 2026-12-22 |
| [0213](0213-leave-guard.md) | Leaving a site page with unsaved edits asks first | accepted | 2026-12-22 |
| [0214](0214-the-phones-site-pages-share-the-grouped-form.md) | The phone's site pages share the grouped form | accepted | 2026-12-26 |
| [0215](0215-the-phone-writes-and-publishes-posts.md) | The phone writes and publishes posts, from a bar of three | accepted | 2026-12-26 |
| [0216](0216-the-phones-collection-list-follows-its-settings.md) | The phone's collection list follows the collection's settings, and changes many posts at once | accepted | 2026-12-26 |
| [0217](0217-the-phone-has-the-build-history-and-logs.md) | The phone has the build history, with a build's log in a sheet | accepted | 2026-12-26 |
| [0218](0218-touch-sizes-and-narrow-widths-on-the-ipad.md) | Site pages on the iPad have touch-sized controls, and fit its portrait width | accepted | 2026-12-26 |
| [0219](0219-publish-shows-only-with-something-to-publish.md) | A post's bar shows Publish only when there is something to publish | accepted | 2026-12-26 |
| [0220](0220-sync-sends-a-sites-drafts-and-clashes-are-chosen.md) | A site's Sync sends its drafts, and a file changed on both sides is chosen | accepted | 2026-12-26 |
| [0221](0221-typing-during-a-publish-is-kept.md) | What is typed during a publish is kept, as a new draft of the published post | accepted | 2026-12-26 |
| [0222](0222-post-history-rename-and-duplicate.md) | A post's history, rename and duplicate are in its ⋯ menu, and a restore keeps its cross-post links | accepted | 2026-12-26 |
| [0223](0223-health-rows-open-their-post.md) | A Health row opens its post | accepted | 2026-12-26 |
| [0224](0224-site-media-library.md) | A site's media library is a page of the site, and adds and deletes on the published site | accepted | 2026-12-26 |
| [0225](0225-publish-review.md) | Publish shows what changes first, and the waiting changes are ticked | accepted | 2026-12-26 |
| [0226](0226-broken-rules-open-their-post.md) | A broken rule in Changes to publish opens its post | accepted | 2026-12-26 |
| [0227](0227-choosing-a-posts-pictures.md) | A post's pictures are chosen from the site's media, for its text and its fields | accepted | 2026-12-26 |
| [0228](0228-relation-fields-and-saved-items-in-a-post.md) | A post's fields point at posts and data records, and its text takes saved items | accepted | 2026-12-26 |
| [0229](0229-replacing-and-converting-a-sites-pictures.md) | A site's picture can be replaced and converted from its page | accepted | 2026-12-26 |
| [0230](0230-copying-a-post-to-another-site.md) | A post is copied to another site from its ⋯ menu, with its pictures | accepted | 2026-12-26 |
| [0231](0231-checking-and-fixing-links.md) | Health checks links to other sites when asked, and fixes links in a draft | accepted | 2026-12-26 |
| [0232](0232-renaming-and-merging-tags.md) | A collection's tags are renamed and merged from one sheet, each post in its own draft | accepted | 2026-12-26 |
| [0233](0233-search-over-all-sites.md) | The Sites page searches all sites, and opens a post it finds | accepted | 2026-12-26 |
| [0234](0234-feeds-are-exported-as-a-file.md) | The Reader exports its feeds as an OPML file | accepted | 2026-12-26 |
| [0235](0235-editing-a-sites-pictures.md) | A site's picture is edited on its own page, and saved as a copy, into the posts or over the original | accepted | 2026-12-26 |
| [0236](0236-menus-and-shortcuts.md) | The menus list every command with its key, and the Mac has one window | accepted | 2026-12-26 |
| [0237](0237-the-command-palette.md) | ⌘K opens a palette of commands, places and the user's content | accepted | 2026-12-26 |
| [0238](0238-fixes-from-the-first-test-of-the-desktop-round.md) | ⌘K is always the palette, and media and the picture editor split on the open Duo | accepted | 2026-12-26 |
| [0239](0239-the-sites-list-syncs-every-site.md) | The sites list syncs every site | accepted | 2026-12-26 |
| [0240](0240-a-pictures-fill-is-its-own-tool.md) | A picture's fill is its own tool, with every kind of gradient | accepted | 2026-12-26 |
| [0241](0241-the-mac-shows-a-sync-as-the-iphone-does.md) | The Mac shows a sync as the iPhone does | accepted | 2026-12-26 |
| [0242](0242-health-lists-related-posts-that-are-gone.md) | Health lists related posts that are gone | accepted | 2026-12-26 |
| [0243](0243-files-in-posts-and-editing-before-adding.md) | A post links to files, a picture is edited before it is added, and a PDF shows its first page | accepted | 2026-12-26 |
| [0244](0244-pinned-collections.md) | Collections are pinned on the device | accepted | 2026-12-26 |
| [0245](0245-pinned-collections-sync.md) | Pinned collections sync through CloudKit | accepted | 2026-12-26 |
| [0246](0246-pins-show-in-the-sites-list.md) | Pinned collections show under their site and on their row | accepted | 2026-12-26 |
| [0247](0247-a-loader-while-the-app-starts.md) | A full-page loader while the app starts | accepted | 2026-12-26 |
| [0248](0248-single-files.md) | Single files of a site are edited in the app | accepted | 2026-12-26 |
| [0249](0249-words-offered-while-typing-tags.md) | A list of words offers what the collection already uses | accepted | 2026-12-26 |
| [0250](0250-several-reader-posts-are-marked-together.md) | Several posts of the Reader are selected and marked together | accepted | 2026-12-26 |
| [0251](0251-posts-start-from-map-ideas.md) | A post starts from an idea on a map | accepted | 2026-12-26 |
| [0252](0252-map-kinds-relink-and-small-map.md) | A map's kinds are explained and hidden in one sheet, deleted items are relinked, and large screens have a small map | accepted | 2026-12-26 |
| [0253](0253-the-outbox.md) | Cross-posts go through one Outbox, at the top of Activity, and go on in the background | accepted | 2026-12-27 |
| [0254](0254-conversations-on-bluesky-and-the-fediverse.md) | Replies and likes on Bluesky and the Fediverse are one conversation, read and answered in the app | accepted | 2026-12-27 |
| [0255](0255-my-posts-in-the-reader.md) | My Posts in the Reader lists what the user's accounts posted, with one row for a cross-posted entry | accepted | 2026-12-27 |
| [0256](0256-missing-single-files-are-made-by-their-first-edit.md) | A single file the site does not have is made by its first edit | accepted | 2026-12-27 |
| [0257](0257-short-text-fields-offer-what-other-posts-have.md) | A short text field offers what other posts have in it | accepted | 2026-12-27 |
| [0258](0258-several-reader-posts-are-saved-together.md) | Several posts of the Reader are saved to the Library together | accepted | 2026-12-27 |
| [0259](0259-notifications-from-the-device.md) | Notifications come from the device itself, for work the user started and for new replies | accepted | 2026-12-27 |
| [0260](0260-the-ipad-has-one-window.md) | The iPad has one window | accepted | 2026-12-27 |
| [0261](0261-a-key-opens-a-capture-window-on-the-mac.md) | A key opens a small capture window on the Mac, over any app | accepted | 2026-12-28 |
| [0262](0262-files-shared-to-a-site-wait-in-an-inbox.md) | Files shared to a site wait in an inbox, and go on the published site when the app opens | accepted | 2026-12-28 |
| [0263](0263-preview-and-focus-mode-are-in-the-posts-bar.md) | Preview and Focus Mode are in the post's bar, and a list's row takes its post away | accepted | 2026-12-28 |
| [0264](0264-the-phones-library-and-reader-open-on-their-lists.md) | The phone's Library and Reader open on their lists | accepted | 2026-12-28 |
| [0265](0265-the-system-makes-a-bars-more-menu.md) | The system makes a bar's ⋯ menu, and every bar has one order | accepted | 2026-12-29 |
| [0266](0266-the-keyboard-bar-has-seven-buttons.md) | The bar above the keyboard is a glass pill of seven buttons, with menus for the rest | accepted | 2026-12-29 |
| [0267](0267-live-preview-in-a-window-of-its-own.md) | Live preview runs the site's own generator and shows it in a window of its own | accepted | 2026-12-29 |
| [0268](0268-main-is-the-new-app-with-checks-and-releases.md) | main is the new app, with checks, releases and the site's deploy on GitHub | accepted | 2026-12-29 |
| [0269](0269-one-tag-releases-all-three-apps.md) | One version tag releases all three apps: the stores' from Xcode Cloud, the direct download from GitHub | accepted | 2026-12-29 |
| [0270](0270-sign-ins-use-the-macs-newer-keychain.md) | Sign-ins on the Mac use the data protection keychain, never the login keychain | accepted | 2026-12-29 |
| [0271](0271-bluesky-answers-for-a-handle-when-dns-does-not.md) | Bluesky is asked for a handle's account when DNS and the handle's site have no answer | accepted | 2026-12-30 |
| [0272](0272-what-is-new-feedback-and-a-note-of-an-update.md) | The app shows what is new, helps the user write feedback, and tells the direct download of an update | accepted | 2026-12-30 |
| [0273](0273-dark-is-true-black-with-lilac-highlights.md) | Dark is true black, with neutral greys and lilac highlights | accepted | 2026-12-30 |
| [0274](0274-two-palettes-and-an-accent-of-the-users-own.md) | Two palettes, and an accent of the user's own or the system's | accepted | 2026-12-30 |
| [0275](0275-sheets-are-the-systems-glass.md) | Sheets on the iPhone, the iPad and the Duo are the system's glass | accepted | 2026-12-30 |
| [0276](0276-mac-dialogs-have-the-systems-background.md) | The Mac's dialogs have the system's background | accepted | 2026-12-30 |
| [0277](0277-a-bluesky-posts-key-is-a-tid.md) | A Bluesky post's key is a TID made from the entry | accepted | 2026-12-31 |
| [0278](0278-replies-carry-pictures-and-stay-until-sent.md) | A reply can carry pictures, and an unfinished one stays on the device | accepted | 2026-12-31 |
| [0279](0279-following-lists-are-read-liked-and-answered-in-place.md) | Lists of people the user follows are read, liked and answered in place | accepted | 2026-12-31 |
| [0280](0280-an-open-post-leads-to-the-next.md) | An open post that covers its list leads to the next one | accepted | 2026-12-31 |
| [0281](0281-find-is-in-the-posts-sidebar.md) | Find and replace is in the post's sidebar | accepted | 2027-01-01 |
| [0282](0282-every-post-with-a-page-offers-it.md) | Every Reader post with a page offers it under its text | accepted | 2027-01-01 |
| [0283](0283-shortcuts-and-siri-use-the-inbox-and-the-palettes-places.md) | Shortcuts and Siri add through the inbox, and open what the palette opens | accepted | 2027-01-01 |
| [0284](0284-spotlight-finds-the-users-own-writing.md) | Spotlight finds the user's own writing, unless it is turned off | accepted | 2027-01-01 |
| [0285](0285-widgets-read-a-summary-the-app-leaves.md) | Widgets read a summary that the app leaves for them | accepted | 2027-01-01 |
| [0286](0286-read-marks-sync-through-icloud.md) | The Reader's read marks sync through iCloud | accepted | 2027-01-01 |
| [0287](0287-a-bluesky-post-takes-a-link-card-or-pictures-by-choice.md) | A Bluesky post takes a link card or pictures, chosen in the publish sheet | accepted | 2027-01-01 |
