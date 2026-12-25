# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project uses [Semantic Versioning](https://semver.org/). Before 1.0,
a change that breaks the extension contract bumps the middle number and says
so here.

## [Unreleased]

### Added

- **Click a button by its name.** Type `click`, Enter, and the launcher
  goes away and a search opens over the app you were in: type part of a
  button's name, Enter, and it is clicked. The search and the click are
  [neru](https://github.com/y3owk1n/neru)'s, a separate program, so the row
  shows only on a Mac that has it
- **The search bar across the top or the bottom.** Settings, Search bar:
  over the list, as before, or across the whole width at the top or the
  bottom, with the preview under or over the list. Preview width then
  sets the preview's height. A new choice shows the next time the
  launcher opens

## [0.18.0] - 2026-12-14

The list puts your apps first and groups the window and desktop actions; on Linux, window rows work under Hyprland and apps are found by a second name.

### Added

- **Apps are found by a second name.** On Linux an app is also found by
  the last part of its desktop file's reverse-DNS name, shown dim after
  its own:
  "nautilus" finds Files, which shows as `Files nautilus`. On macOS
  Finder is in the list now, and "files" finds it too (`Finder files`).
  The word shows because the list matches only what it shows. The
  `Keywords=` lists in desktop files are not used: they run to five or
  six words, and each would show on the row
- **Window rows work on Linux under Hyprland.** Left Half, Maximize and
  the rest move a window through `hyprctl`. In a terminal they move
  that terminal, as on macOS. In a panel of its own, which says so with
  `SWOOP_SHELL` set (as the macOS frame does), they move the window you
  were in before the panel. Next and Previous Display take the window to
  the workspace the other screen shows. Hyprland places only a floating
  window this way, so a tiled one says so and stays. Without Hyprland the rows still say they
  do not work on this system yet

### Changed

- **The list puts your apps first, and groups the rest.** With the bar
  empty, the root list is the recent rows, then your apps, then every
  other row by title, then the window actions under a Window header and
  the system actions under a Desktop header. Before, everything after
  the recent rows was one list by title, so Lock Screen sat among the
  apps. Typing ranks the rows as before, with no headers. An extension
  joins a group with a `root-group` file beside it, which makes the
  extension contract 1.1

### Fixed

- **An app opened from the list stays open on Linux.** It starts in a
  session of its own, so it is not hung up when the launcher's window
  closes. Before, an app that `gio launch` started itself got the hang
  up, and some, such as Chromium browsers, quit on it

## [0.17.0] - 2026-12-01

Ask AI talks to any model server on your machine, under its own name.

### Added

- **Ask AI talks to any model server on your machine, under its own
  name.** Set Local server URL in Settings to a server with the OpenAI
  API, such as `http://127.0.0.1:8080/v1`, and its models are listed
  under AI model and ctrl-k as `<name> <model>`, with the name the
  server gives itself, where before such a server had to pose as LM
  Studio. The address is its own setting, so `openai:` models and LM
  Studio's list stay where they were, and no API key is sent to it. (#281)

## [0.16.1] - 2026-10-22

After `brew install`, swoop says what to do next.

### Changed

- **After `brew install`, swoop says what to do next.** The formula's
  caveats are three numbered steps: start the frame with `brew services
  start swoop`, press the hotkey, and turn on Accessibility the first
  time macOS asks. The frame posts one notification the first time it
  starts on a machine, "swoop is running. Press alt+shift+space", and
  never again, a restart included. `swoop status` names the command that
  starts a stopped frame for how it was installed, and the launcher,
  closed in a terminal on a Mac whose Homebrew-installed frame is not
  running, prints that same line. (#268)

## [0.16.0] - 2026-10-22

A page for people coming from a GUI launcher, and a skill for coding agents.

### Added

- **A docs page for people coming from a GUI launcher.** [Coming from a
  GUI Launcher](https://swoop.sh/docs/coming-from-a-gui-launcher) sits
  after Getting Started: one table of the things such a launcher taught
  you to expect, each with swoop's word for it, where it lives on disk
  and the page that covers it, then what swoop does not do as of this
  release, then how to move over one thing at a time. Getting Started and
  the README link to it.

- **A skill for coding agents: `skills/swoop/SKILL.md`.** One file that
  teaches Claude Code, Codex, opencode or Cursor to write an extension,
  run `swoop-check` on it, reload the launcher and confirm the rows show,
  add a quicklink, and back up a settings file before editing it.
  Installed with `npx skills add https://github.com/beatzball/swoop
  --skill swoop`, or by copying the folder. It links the contract and
  Writing an Extension rather than repeating them, and names the contract
  version it was written against. The site has it at
  [/docs/agent-skill](https://swoop.sh/docs/agent-skill), and the README
  one line under Install

## [0.15.1] - 2026-10-14

The gutter bar gone, and the demo recorded on 0.15.0.

### Fixed

- **No more vertical bar down the left of the list.** fzf 0.74 draws a
  gutter mark on every row that is not the current one, and it grew with
  the list. The launcher now passes `--gutter ' '`, which is what the
  gutter column was before. The demo is recorded again without it, and the
  tape now runs every program once, hidden, before the launch it records:
  the system's first-run check of a fresh copy is one to five seconds per
  program, a minute in all, and a fixed pause could not cover it.

### Changed

- **The third fact in the headline is "Any program can be an extension."**
  It was "Every extension is a program that prints lines." Hero, README,
  getting-started and the site's test all say the new one. Under the
  recording, a line says it was recorded in a terminal window, and that the
  installed launcher is the same program in a floating panel on a hotkey.
- **The demo is recorded on 0.15.0.** The README's recording, and the
  site's, now show the app filter, the action menu, the calculator, the
  tasks view with its Past due, Today and Later headers, and Ask AI. The
  tape seeds the tasks from `demo/tasks.md` and pins the day, so the same
  recording comes out on any day it is run.

## [0.15.0] - 2026-10-13

The frame on libghostty 2.2, and a blog on the site.

### Changed

- **The macOS frame runs on libghostty-spm 2.2, and presses keys as keys.**
  The frame pins the package from 2.2.0 and tracks its weekly release. The
  keys it sends the launcher, `cmd+,` and the menu's Settings…, `cmd+k`,
  `cmd+[` and `cmd+]`, are true key presses now, which the terminal encodes
  the way a keyboard's would, where before they were bytes written as text.
  Dependabot watches the Swift package weekly.

## [0.14.0] - 2026-10-02

A made tool gets its own frame, and every hot path is measured on every pull request.

### Added

- **`make bench` measures every moment you feel, and CI holds each to a
  budget.** `scripts/bench` prints one line of JSON per metric: Open, a
  keystroke at the root and in a view, a cursor move to the preview
  drawn, Enter on a view row, Esc, each bundled extension's `list`, the
  frame's show and hide, the release archive's size and the memory of
  the frame with its fzf. A key is timed in the launcher itself, in a
  pseudo-terminal, from the key to the text it causes; a tool is timed
  by hyperfine. Each number is the smallest of many runs, in a home of
  its own with the same notes and tasks on every machine. CI runs it on
  macOS, Linux and Windows for every pull request, comments each number
  against the last main run from the same runner, and fails a pull
  request with a metric over its budget; the budgets are at the top of
  the script, each with its reason. The main runs are kept on the branch
  `bench-history`, and `scripts/bench graph` draws them. The frame logs
  how long a show and a hide took, under `SWOOP_SHELL_DEBUG`. Nothing in
  the launcher changed.
- **A tool made by `swoop new` gets a frame of its own on a Mac.**
  `mytool/bin/mytool start` installs it beside swoop's: a copy of the
  kit's frame in `~/.local/share/mytool/frame`, signed under the tool's
  `id`, and two launchd agents, `<id>.shell` and `<id>.clipd`, with their
  logs in `~/Library/Logs/mytool`. Each tool has its own frame process,
  its own key, its own folders and its own entry under Accessibility.
  `mytool start`, `stop`, `restart` and `status` look after it; `restart`
  installs again, which is how the tool takes a newer frame after the kit
  is updated. Before, `start` printed swoop's install lines. `new` prints
  the start line, and writes `ctrl+alt+space` as the new tool's hotkey,
  so its frame and swoop's do not want the same key.
- **`swoop-clipd pid`** prints the process id of the watcher of the tool
  it runs as, and nothing when none runs. The watcher now writes its id
  into the lock file it holds, in the tool's own folder.

### Changed

- **Stopping one tool's frame never stops another's.** Every tool's
  frame is the same program, and so is every watcher. The installer and
  `<name> start|stop|restart|status` selected by the program's name, so
  with two tools on one Mac an install of one stopped the frame and the
  watcher of the other, and `status` could show the other tool's frame
  as its own. They now select by the tool: a service by its label,
  `<id>.shell`; a frame started by hand by the launcher it runs,
  `SWOOP_LAUNCHER`; a watcher by the lock it holds. A frame started by
  hand with no `SWOOP_LAUNCHER`, with `swoop` found on `PATH`, is no
  longer found: start it with the variable set, as the README now shows.
  A watcher from an older version cannot say which process it is; over
  one of those, an install stops every watcher once, as before.

## [0.13.0] - 2026-10-02

swoopkit is whole: the contract is a document with a checker, and one command makes a tool of your own.

### Added

- **The extension contract is a document with a version: `CONTRACT.md`,
  contract 1.** It was the history in the spec issue, a list of dated
  additions. It is now one text at the repository root, and the same
  text at [swoop.sh/docs/contract](https://swoop.sh/docs/contract): the
  line, the verbs (`list`, `view`, `preview`, `run`, `actions`, `send`),
  the row kinds, the files beside a program (`keyword`, `key`, `views`,
  `cache`, `icons`), the variables, the limits, the `tool` file and
  `swoop-match`, each with what the launcher promises and what an
  extension must do, and an extension in ten lines that runs. The
  promise: within a major version an extension that met the contract
  keeps working; an addition is a new minor version with a dated line;
  a removal or a changed meaning is a new major. The issue stays as the
  history. Nothing in the launcher changed.
- **`swoop-check`, the conformance test.** `swoop-check <folder>` runs
  an extension the way the launcher does and prints each thing that
  breaks the contract on one line, with the rule's name:
  `hello: line: list: line 2 has 4 fields, not 5`. It exits 0, and says
  `hello: meets contract 1`, when there is nothing. It asks only the
  verbs that read (`list`, `view`, `preview`, `actions`) and checks the
  files beside the program; `-act` also tries `run` and `send`, for
  real, for an extension whose run is safe to do once. `make test` and
  CI run it on every bundled extension, through `scripts/contract-test`,
  in a home of its own.
- **`swoop new <name>` makes a tool of your own.** One command makes a
  folder with a `tool` file filled in with the name, one extension in ten
  lines of shell that lists three rows and runs one, the command
  `bin/<name>`, and a README. `<name>/bin/<name>` opens it in a terminal:
  its three rows and none of swoop's, in folders of its own. The files
  come from `templates/tool` in the repository, which ships in every
  release beside `extensions`, and `make test` makes a tool from them and
  checks it. `new` takes one plain word and writes over nothing. The
  site has a page for it, [Build Your Own
  Tool](https://swoop.sh/docs/build-your-own): what the folder holds, how
  to add an extension, how to name the frame, and how to ship it.
- **`SWOOP_TOOL_NAME`, the tool's name, for an extension.** The launcher
  reads it from the `tool` file and sets it for everything it runs, so an
  extension that keeps a file of its own puts it under
  `~/.local/share/<name>` or `~/.local/state/<name>` without reading the
  file itself. It joins the contract's variables.

### Changed

- **Define Word and Reminders keep their files in the folder of the tool
  they run under.** Both spelled swoop's. They take the folder from
  `SWOOP_TOOL_NAME` now, so under a tool of your own the words you looked
  up and the cache of reminders are that tool's. Under swoop nothing
  moves.

### Fixed

- **The first open after an install or an update has the apps in it.**
  macOS checks each program that is new on the machine the first time it
  runs, one at a time, a fifth to a third of a second each. The launcher
  starts every extension together, so on a busy machine the last of them
  waited up to 8 seconds, and any that passed the 2 seconds a list gets
  was left out: the root came up with a few rows and no apps until you
  typed. Now a list kept for the run, an extension with a `cache` file,
  has 10 seconds when the launcher starts, since it is asked once and
  the first list is not right without it; a list asked on every keystroke
  keeps its 2 seconds. When any list still misses its limit at the start,
  the launcher asks again by itself as it opens, with no key pressed, and
  the rows fill in. Each such list is written with its time to `late.log`
  beside the usage log (`~/.local/state/swoop`), and `swoop status` shows
  the ones from the last slow start. A warm start takes the same time as
  before.
Found by `swoop-check` on the bundled extensions:

- **Define Word lists words for one letter typed.** A common start,
  `a` or `un`, listed nothing: the script cut the word list off with
  `head`, which failed the whole view. A text that is not a pattern,
  `[`, is no words now and not a failure.
- **The Clipboard History and Notes rows have a preview at the root.**
  Each showed an error line in the preview while the cursor was on it,
  `bad id` and `no note "notes"`. Each now says what the row opens.
- **Search Files is not listed where there is no Spotlight.** On Linux
  its row opened a view that could only fail. It now prints no row
  there, as Reminders does. Define Word still lists words on Linux, and
  its preview says there is no dictionary on that system yet, where it
  showed an error.

## [0.12.0] - 2026-10-02

swoopkit: the tool's name, title, id and hotkey come from one file, and the core spells none of them.

### Changed

- **The toolkit has a name, swoopkit, and the tool's name comes from one
  file.** A file called `tool` beside the `extensions` folder says what
  the tool is, a key and a value on each line: `name` for its folders
  (`~/.config/<name>`, `~/.local/share/<name>`, `~/.local/state/<name>`,
  the logs) and its command, `title` for the frame's menu and its
  notifications, `id` for the launchd labels (`<id>.shell`, `<id>.clipd`)
  and the frame's signature, `hotkey` for the key that opens it until you
  pick one. The launcher, every program, the frame and the install scripts
  read it and spell none of those themselves. `swoop tool` prints what the
  file says, and `swoop tool name` one value. For swoop nothing changes:
  the same folders, labels, hotkey and titles, so an upgrade keeps your
  settings, notes, tasks and the Accessibility grant. A folder with a
  `tool` file of its own, its own extensions, and a shim that sets
  `SWOOP_TOOL` to that file and runs the launcher is a tool of its own,
  with none of swoop's rows and none of its folders. The programs and the
  `SWOOP_*` variables keep their names under every tool: they are the
  kit's, and the contract with an extension.

### Fixed

- **Settings… in the bird's menu opens the Settings pane.** It opened the
  config folder in Finder, often behind other windows, so it looked like
  nothing had happened. Now it shows the panel and presses the key the
  Settings extension claims, the one cmd+, sends, from a closed panel and
  from an open one. The pane's last row still opens the folder. The frame
  has no key of its own for this: it asks the launcher, `swoop keys for
  settings`, each time the menu opens, so a tool built on swoopkit with
  no Settings extension, or one that claims no key, has no such item in
  its menu.
- **The launcher test no longer fails now and then on a slow runner.** It
  looked like an Esc lost after a key opened a pane; the key was read.
  `scripts/launcher-test` did not read the terminal while it asked fzf
  for its state, so fzf stood still for two seconds in the middle of a
  draw, and a list that landed in that time could be left off the
  screen. The test now reads the terminal while it waits for fzf's
  answer, waits for a key's whole chain before the next key where that
  matters, prints the last keys and what each did to fzf's state when a
  check fails, and runs in a quarter of the time. CI can run it many
  times in a row:
  `gh workflow run ci.yml --ref <branch> -f launcher_runs=20`.

## [0.11.0] - 2026-10-02

The core knows no extension by name: the apps, Ask AI and Settings are extensions like any other, built from four small files anyone can use.

### Added

- **An extension can claim a key.** A file called `key` beside the
  program, one claim per line: the key, the view it opens, and the view's
  title. The key opens that view from anywhere, as Enter on its row would.
  The keys to claim are `tab`, `shift-tab`, `f1` to `f12`, and `alt-` with
  a letter, a digit, `,`, `.` or `/`. When two extensions claim one key
  the first by name has it, and `swoop status` lists who has which and
  every claim that lost. An extension turned off gives its keys up: with
  Ask AI off, Tab goes to the next extension that claims it.
- **A view's bar can be a prompt.** `bar=prompt` on the view's line in a
  file called `views`: typing does not filter or reload the rows, and
  Enter runs the extension's new `send <id> <text>` verb with the row
  under the cursor. Exit 0 clears the bar and lists the rows again, with
  the cursor on the row named in `$SWOOP_LAND` if there is one; any other
  exit leaves the text in the bar. A worker the extension leaves running
  redraws the pane through fzf's socket, `$FZF_SOCK` and `$FZF_API_KEY`.
- **A view can have a preview of its own.** `preview=` on its line in
  `views`: a width in percent, `wrap`, `follow`. It holds while the view
  is open.

### Changed

- **Ask AI and Settings are extensions like any other.** The launcher no
  longer knows either by name: Tab, alt+, (cmd+, in the frame), the prompt
  bar and the transcript's preview come from the `key` and `views` files
  beside them. Nothing on the screen changes.
- **The apps are an extension.** The list of applications was the one part
  of the list the launcher made itself. It is `extensions/apps` now, on the
  same contract as the rest: it shows, opens, and offers its actions and
  icons as before, and it can be turned off in Settings, under Extensions.
  What you opened before still counts: the usage log's entries for apps are
  moved to the extension's ids the first time the launcher opens. With no
  extension at all, the launcher opens to an empty list and works.
- **Two files an extension can put beside its program.** `cache`, holding
  the word `run`, has its `list` asked once per launch, with no text, and
  the rows kept until the launcher closes. `icons`, holding the word `id`,
  says each row's id is the path of a file whose icon the row shows; it
  needs `cache`. Both add to the contract and change nothing for an
  extension without them.
- The kept list and the other extensions are now listed side by side when
  the launcher opens, so the first paint waits for the slowest one and not
  for the apps and then the rest.

### Removed

- `swoop-list`. `swoop-apps list` prints the same lines. `swoop-run` and
  `swoop-preview` take an extension's row only: an app's id is
  `ext/apps/<path>`.

## [0.10.1] - 2026-09-30

Every view matches the way the root does: a few letters in order are enough.

### Added

- **Every view matches the way the root does.** Inside a view, a word's
  letters need only be in a row in order: `akey` finds API key in
  Settings, as it does at the root. Words still match in any order, in the
  title, the subtitle, or a setting's hidden words. The best rows come
  first: a word as typed ahead of one with letters in between, the start
  of a word ahead of its middle, a title ahead of a subtitle, a short
  reach ahead of a long one. Settings, its choices and Extensions, Tasks
  and Done, Notes, Snippets, Emoji, Stats, the action menu, and a
  keyword's rows (Links, Window) all filter this way. A note's text and a
  clipboard entry match a word only as typed. In Tasks and Reminders the
  groups and the days keep their order, and the best match leads among
  tasks due the same day. A row made from the text (Add task, New note,
  Use what you typed) still shows, where it was.
- **`swoop-match` for extensions.** A view in shell prints its rows and
  pipes them through `swoop-match <query>`, and gets the same matching and
  order as the bundled views. A `group` header with no matching row is
  left out. Reminders uses it, so it finds a reminder by its list's name
  too.

## [0.10.0] - 2026-09-30

Tasks in groups, headers the cursor skips, and a Settings filter that takes words in any order.

### Added

- **Tasks in groups.** The open tasks sit under headers by when they are
  due: Past due, Today, Tomorrow, This week, This month, Later,
  Unscheduled. A header shows only when it has a task, and typing filters
  inside the view. Reminders gets the same headers.
- **Done is its own view.** A ticked task leaves the list. Done, the last
  row, opens the done tasks, the most recently done first; `Back to open`
  or Esc comes back. The file format is the same.
- **Week starts on.** A new setting, `week = monday` or `sunday`, says
  where This week ends. Monday is the default.
- **A `group` row kind for extensions.** A row of kind `group` is a
  header: Enter on it does nothing.
- **Settings filters by words.** The text in the bar is split on spaces,
  and a row shows when every word is in its title or in the value beside
  it, in any order: `key api` finds API key, and `nvim` finds Editor when
  that is the editor. `ai` finds the API URL and API key rows too.
  Extensions and each setting's choices filter the same way.
- **The cursor skips a header.** A view opens on its first row that is
  not a header, Up and Down step over one, and typing, a tick and Esc
  all leave the cursor on a row you can act on. A click on a header does
  nothing. A header's title now starts at the left edge, dimmed, with the
  icons of its rows lined up under it. Every extension that prints a
  `group` row gets this.

### Fixed

- **Enter after typing in a view takes the first row.** The cursor used
  to keep its row number while you typed, so from a row further down,
  Enter on a new task could tick another one.
- **The API key can be typed in Settings.** In the API key pane, text in
  the bar hid every row, so there was nothing to press Enter on. The row
  that takes what you typed now shows, once the text is 8 characters or
  more.

## [0.9.2] - 2026-09-30

The site deploys itself, and a cut gets to the tap in half the time.

### Changed

- **The site knows its version.** https://swoop.sh/version.json carries
  the version and the build time, and a cut redeploys the site, so the
  live docs always name the release they describe.
- **Faster cuts.** CI keeps the frame's Swift build between runs and tags
  a release the moment its merge lands; the checks on a pull request are
  now required before a merge.

## [0.9.1] - 2026-09-29

The owl: on the site, in the menu bar, and the site on the supernova recipe.

### Changed

- **The owl in the menu bar.** The frame's menu bar item shows swoop's
  owl as a one-colour mark that takes the bar's colour, light or dark,
  instead of a stock bird symbol.
- **The owl is the logo.** The site's header, hero, touch icon and favicon
  carry it, cut from the drawing with the background removed; the hero
  shows it mirrored and large, larger still on a phone.
- The site at swoop.sh is rebuilt on litro's supernova recipe: a new
  landing page with the install command to copy, the keys worth knowing,
  and what swoop is built on. The docs pages and their addresses are the
  same.

## [0.9.0] - 2026-09-29

Keywords that scope the bar, a docs site, a Snippets pane, and a
launcher that never drops a key.

### Added

- **Keywords**: an extension's keyword and a space ask only that
  extension. `def ap` opens Define with `ap` typed, `win l` shows only the
  window rows for `l`. An extension declares its keyword in a `keyword`
  file beside it; the bundled ones are `def`, `calc`, `clip`, `files`,
  `ai`, `links`, `emoji`, `snip`, `win`, `notes`, `tasks`, `rem`, `stats`
  and `settings`.
- **A docs site, at https://swoop.sh**: install, trying it in a terminal,
  Ask AI, every extension that ships, and Settings, from the README's own
  words. The README links to it at the top.
- **Writing an Extension**, a page of the site that builds one extension
  from nothing: a shell script that lists, previews and runs, then opens a
  pane, then offers ctrl-k actions, then toggles and opens an editor, each
  step tried in the launcher.

### Changed

- **Ask AI loose ends.** With no model picked, ollama runs the model named
  by `ollama = <model>` in the settings file, or else the newest one
  pulled, and the line under the dots says which; `ai = ollama` with no
  model does the same. On Linux the Copy rows say when neither `wl-copy`
  nor `xclip` is installed. On Windows a worker that has stopped is seen
  as stopped, instead of dots until the five minute limit.

- **A New note with nothing typed is named by the date and time**,
  `2026-09-28 21:15` as its heading and `2026-09-28-21-15.md` as its
  file, instead of `untitled`. The New note row says the name it will
  get.
- **New note comes back on the note it made**, with the bar empty, so a
  second Enter does not make a second note. For extensions: a run of a
  `terminal` row may write a row id to the file named by `$SWOOP_LAND`,
  and the launcher comes back on that row with the bar cleared.

### Fixed

- **Snippets: Edit on ctrl-k, and the placeholders explained.** Edit
  opens the snippet's file in your editor. The how-to that the Snippets
  and New snippet rows preview, and the README, say what each of
  `{date}`, `{time}`, `{clipboard}`, `{uuid}` and `{cursor}` becomes.
- **A Snippets row, always.** Once a snippet existed, `snippets` matched
  nothing: each snippet is a row named after itself. Now a Snippets row
  opens a pane, New snippet first, then every snippet, filtered as you
  type; snippets stay at the root too.
- **Snippets with none yet: Enter makes the first one.** The row used to
  post the how-to and close the launcher. Now it writes the Signature
  example and opens it in your editor, in the panel; quit, and it is a
  row. ctrl-k on any snippet has `New snippet`, a file named by the date
  and time, opened the same way.


- **The Settings titles sit in one column.** Editor, Open the config
  folder, the Settings row at the root, and every choice had no icon,
  and the skin tone row's hand was two cells wide, so those titles were
  a cell off from the rest.
- **Keys typed while a list reloads are kept.** Two quick Enters on a
  checklist tick two tasks, and letters typed right after Esc all reach
  the bar. Before, the launcher ignored keys until the new list had
  landed, so the second Enter and the first letters were lost.
- **Accessibility survives a rebuild.** A checkout install makes
  `swoop-dev`, a self-signed code-signing certificate in the login
  keychain (one macOS password prompt, the first time), and `make
  shell-mac` signs the frame with it as `dev.swoop.shell`. Before, every
  build was signed ad-hoc, a new program to macOS, and window rows and
  pastes were refused although the switch still showed on. The permission
  messages now say what to do then: remove swoop-shell-mac with the minus
  button and add it again. Releases are not signed yet, so after an
  upgrade that step is still needed once.

## [0.8.0] - 2026-09-28

What a launcher has: quicklinks, emoji, snippets, window management,
notes, tasks and reminders, all in the panel, with an editor inside it,
a paste that lands where you were typing, and a switch for each.

### Added

- **Edit inside the panel.** Enter on a note, or on `New note`, opens it
  in your editor right in the panel, and quitting brings the list back
  with the preview redrawn; ctrl-k `Open in app` keeps the old way. The
  editor is a new Settings row, `editor = nvim` in the config, else
  `$EDITOR`, else `nano`. Tasks gets ctrl-k `Edit the list`, Search Files
  gets ctrl-k `Edit` on a text file. Extensions can use it too: a row of
  kind `terminal` gets the whole terminal and the launcher stays open.
- **Notes.** Type `notes`, Enter: markdown files in
  `~/.local/share/swoop/notes/`, newest change first, searched by title
  and text, previewed rendered. Enter opens the file; `New note` makes
  one from what you typed; ctrl-k copies, reveals, or deletes to
  `deleted/`.
- **Tasks.** Type `tasks`, Enter: a checklist in
  `~/.local/share/swoop/tasks.md`. Typed text adds a task, and
  `today`, `tomorrow`, a weekday or a date at its end is the due date.
  Enter ticks a task and the list stays open; ctrl-k undoes, deletes,
  copies. On a Mac, `reminders` is the same view over Apple Reminders.
- **Snippets.** Named text as rows at the root, one markdown file each in
  `~/.config/swoop/snippets/`: name, an optional `keyword:` line, text.
  Enter pastes into the app in front with `{date}`, `{time}`,
  `{clipboard}` and `{uuid}` filled, and leaves the caret at `{cursor}`;
  it copies where emoji copies. `swoop-snippets import` reads a JSON
  export (name, text, keyword); ctrl-k copies or deletes.
- **Emoji and symbols.** Type `emoji`, Enter, then a name or keyword:
  every emoji and flag, and a few hundred symbols. Enter pastes into the
  app in front, or copies without Accessibility, in a plain terminal,
  and on Linux; ctrl-k copies or picks one of six skin tones, and the
  default tone is a setting. The most recently used lead the view.
- **Window management.** Rows that move and size the window you were in:
  halves, thirds, quarters, maximize, almost maximize, reasonable size,
  center, next and previous display. macOS, through the Accessibility
  API; the first run without the permission opens the settings pane.
- **Quicklinks.** Named links as rows at the root, from
  `~/.config/swoop/quicklinks.tsv`: name, link, app to open it with. A
  link holding `{argument}` is a pane: Enter, type, Enter opens the link
  with the text in it, encoded. Google, DuckDuckGo, Wikipedia, YouTube,
  and GitHub ship until the file exists. `swoop-links add` and
  `swoop-links import` (a JSON export) write the file; ctrl-k copies
  the link or deletes it.
- **Apps on Linux.** swoop lists the applications in `.desktop` files, in
  XDG order, so a copy in `~/.local/share/applications` overrides or hides
  the system's. Enter launches with `gio launch`, or runs the Exec line
  when gio is missing; the menu shows the folder and copies the path. The
  preview shows the name, the command, the comment, and the file.
- **Start, stop, restart.** `swoop start|stop|restart|status` works the
  same from Homebrew, the curl installer, or a checkout; the bird menu
  has Restart and Quit; and after an upgrade the frame restarts itself
  once the panel is hidden.
- **Turn extensions on and off.** Settings, Extensions lists every
  extension, bundled and your own; Enter turns one off, and it leaves the
  root, Tab and ctrl-k until you turn it back on. It is one line in the
  config, `off = reminders, tasks`, which you can also write by hand.
  Settings itself stays on.

### Changed

- **Emoji and snippets paste from the frame.** The frame hides its panel,
  then presses cmd+V itself, and only into a text field (or an app that
  shows no focus, like a terminal); on a button or the desktop the text
  is copied and a notification says so. No more osascript keystroke or
  fixed wait, and the Accessibility prompt now names swoop-shell-mac.
- **Lighter tools.** The twelve tools together are 30 MB stripped, from
  35. swoop-settings no longer carries an HTTP stack for one request to
  LM Studio on localhost; the Kitty placeholder table and a small width
  function replace a Charm package that brought four modules along for
  two constants and one measurement.

### Fixed

- **The Reminders pane is no longer empty.** It opens at once, from a
  cache or with a `Loading reminders…` row, and fills itself when the
  list arrives. The list is read through EventKit in a fraction of a
  second, not in 40 through Apple Events.

## [0.7.0] - 2026-09-27

Settings inside the launcher, Ask AI with any model, and the list that
learns what you use.

### Added

- **Used recently, and Stats.** The root list starts with the five things
  opened most recently, marked. Every open is one line in
  `~/.local/state/swoop/usage.jsonl`; a `Stats` row shows what you open
  most, how often, when last, and a fortnight by day. A setting turns the
  group off; ctrl-k in Stats clears the log.
- **Start Screensaver**, a row beside Sleep and Lock Screen.
- **ctrl-k on New conversation changes the model.** The same list as
  Settings, Enter picks one and returns to the pane; the New row says
  which model will answer.
- **Ask AI with any model.** Presets under AI model in Settings: `claude`,
  `codex`, each `ollama` model, each model LM Studio has loaded, and
  `openai:<model>` for OpenAI or any server with that API (OpenRouter,
  Groq, vLLM) with the address under API URL and the key under API key.
  Two transports: a command with the conversation on stdin, or a small
  HTTP client in the OpenAI chat shape, streamed, with a model's thinking
  shown as "thinking" under the dots rather than in the answer. Web
  search, when on, reaches claude, codex and OpenAI; the line under the
  dots says when the model you picked cannot search.
- **Settings, inside the launcher.** Type `settings`, or cmd+, in the
  frame: one row per setting, Enter to change it. The hotkey, the preview
  width, the AI model (claude, or ollama with any model you have), web
  search on or off, the transcript renderer, and a door to the config
  folder. Every value is one line in `~/.config/swoop/config`. The frame
  watches that file, so a new hotkey works within a second.
- **A Homebrew tap.**

### Changed

- **Web search is off by default.** claude may search and fetch only when
  the Web search setting is on. Turn it on in Settings, or `web = on` in
  the config file. `brew install beatzball/tap/swoop`, and on a Mac
  `brew services start swoop` runs the frame at login. The formula is
  written by `scripts/tap-formula` from a release's checksums, and the
  release workflow pushes it to the tap when it has a token for it.

### Fixed

- **ollama answers are clean.** `ollama run` wrapped words with cursor
  moves even through a pipe, and a thinking model's reasoning came out
  as the answer. The ollama line now runs with `--nowordwrap`,
  `--hidethinking` and `--think=false`, escape codes are stripped from
  what any command prints, and with web search on and an ollama model
  the line under the dots says the model cannot search.

## [0.6.1] - 2026-09-26

The renderer as a command, and the watcher put to rest.

### Fixed

- **The launcher never starts a watcher launchd owns.** On a Mac with
  the agent installed, `swoop-clipd start` now does nothing: launchd
  brings its watcher back itself, and one started by the launcher in the
  second before it did held the lock from then on. The installer also
  waits for launchd's watcher to hold the lock before it starts the
  frame.

### Added

- **`swoop-md`.** The transcript's markdown renderer as a command:
  markdown on stdin, styled text on stdout, `-w` for the width. For
  anything else that wants markdown in a terminal.
- **`render =` in the settings file.** Any command can draw the AI
  transcript instead of the built-in renderer: `render = glow -s dark`.
  The answer goes to its stdin, its stdout is the pane.

## [0.6.0] - 2026-09-26

The frame grows up: a movable divider, a resizable panel, a bird in the
menu bar. And tests for the wiring.

### Added

- **The divider moves.** cmd+[ and cmd+] in the frame, alt+left and
  alt+right in a terminal, give the preview or the list 5% more, and the
  width is remembered in `~/.config/swoop/config`, the launcher's own
  settings file: one `key = value` per line.
- **The panel resizes.** Drag any edge of the frame; the size is kept in
  `shell-mac.json` beside the font size, and can be typed there too.
- **A handle on the edge.** Bring the mouse near an edge of the panel
  and a short bar appears there, a small mark near a corner: the edges
  drag. Nothing shows anywhere else.
- **A bird in the menu bar.** Open swoop, Settings, Quit. The one visible
  sign the frame is running.
- **Two end-to-end tests.** `scripts/launcher-test` drives the launcher
  through a pseudo-terminal: filter, a view and back, the action menu,
  Ask AI with a fake model, the divider keys, Enter on a row.
  `scripts/launchd-test` runs the installer's launchd steps against a
  fake launchctl and checks the order that keeps a stray watcher from
  winning. `make e2e` and `make test`; CI runs both.

### Changed

- **swoop-ai is half the size.** The AI transcript is rendered by
  swoop's own markdown renderer on goldmark, in place of glamour, which
  brought a code highlighter for every language along: 17.6 MB to
  9.3 MB, and 6.4 MB in the release tarball, which is now built with
  symbols stripped, as every tool in it is.

### Fixed

- **The launcher opens on Linux.** The app lister answered "not
  implemented" as an error there, and `bin/swoop` stopped before fzf
  started. It now answers with no apps, and the extensions' rows show.
  Found by the new launcher test on its first Linux run.
- **`make install` unloads before it kills.** A frame killed while its
  launchd service was still loaded came back within a second, ran swoop,
  and started a clipboard watcher outside launchd, which launchd's own
  then gave way to. The installer now unloads both services, waits for
  launchd to forget them, then stops what is left, then starts.

## [0.5.0] - 2026-09-25

Ask AI: a conversation pane on Tab, fed by whatever command you name.

### Fixed

- **`make install` leaves one clipboard watcher, launchd's.** A watcher
  still letting go of its lock made launchd's new one give up, and the
  frame's own swoop then started one outside launchd that won forever.
  The installer now waits for the old frame and watcher to be gone before
  it starts anything.
- **`make install` starts the frame the first time.** launchd's bootout
  returns before the old service is gone, and a bootstrap in that window
  was refused, so the frame came up only on a second run. The installer
  now waits for the old service to go and tries again if refused.

### Fixed

- **An answer that never comes says so.** A command that ended with
  nothing on stdout looked like one still thinking. It is now a red line
  under the prompt with the reason: the command's last words on stderr,
  or that it printed nothing. While waiting, the dots carry the seconds
  and the last thing the command said, which for the default `claude -p`
  is the tool it is using. A worker that dies is reported, not waited
  for; five minutes is the most an answer may take.

### Changed

- **App rows show only the name.** The folder is in the preview.
- **The preview is wider**, 58% of the window, and ctrl-u and ctrl-d
  scroll it half a page.
- **The AI transcript is rendered.** Answers are markdown, drawn by
  glamour: headings, lists, code, tables. The default `claude -p` may now
  search and fetch the web, so a question about the weather gets an
  answer instead of a refusal.

### Added

- **Ask AI.** Press Tab from anywhere: a pane with your conversations on
  the left and the transcript on the right. Enter sends what is in the bar;
  dots show under your prompt until the model starts, then the answer
  streams in, and each later prompt appends below. ctrl-k on a
  conversation offers Copy last answer, Copy conversation, and Delete. Esc
  brings the launcher back with the text you had before Tab. The model is
  whatever command you name in `~/.config/swoop/ai`; without that file,
  `claude -p` or `ollama run`. The launchd agents now carry the installing
  shell's PATH, so the frame finds the same tools your terminal does.

## [0.4.1] - 2026-09-25

Two fixes for the frame and for plain terminals, and a new demo.

### Fixed

- **No terminal flash on Enter in the frame.** Enter on an app showed the
  terminal's own screen for a moment before the panel went away. The
  runner now works while fzf still holds the screen, and the frame hides
  before anything else is drawn.
- **Pictures only where they draw.** A terminal that does not speak the
  Kitty graphics protocol showed row icons as boxes and the preview as
  noise. swoop now sends pictures only in a terminal known to draw them
  (Ghostty and the frame, kitty, WezTerm, Konsole); elsewhere rows keep
  their glyphs and the preview starts at the name. `SWOOP_PICTURES=1` or
  `0` overrides the guess.

## [0.4.0] - 2026-09-25

The action menu, a fast first run, and an install with no tools.

### Added

- **The action menu.** ctrl-k on a row, cmd+K in the frame, shows what else
  it can do. Apps offer Open, Reveal in Finder, and Copy path. Clipboard
  History offers Copy and Delete, and Delete removes the entry and brings
  the list back without it. Extensions gain an optional `actions <id>`
  verb, and `run` gets the action's name.
- **Install with no tools.** `curl -fsSL
  https://raw.githubusercontent.com/beatzball/swoop/main/scripts/get | bash`
  installs the latest release, or `--version X.Y.Z` a given one, into
  `~/.local/share/swoop`, with fzf if you have none, and on a Mac starts the
  frame and the clipboard watcher at login. No Go, fzf, or Xcode tools
  needed. Every tag now publishes a release with a tarball for macOS (Apple
  silicon and Intel, frame included), Linux (amd64 and arm64) and Windows.

### Changed

- **The first swoop on a machine opens at once.** It used to spend about
  half a second turning every app icon into a picture before the list
  showed. Now icons not converted yet keep their glyph on that run, and a
  background job converts them, so they are there from the next run.

## [0.3.0] - 2026-09-25

The macOS frame, and swoop as a daily driver.

### Added

- **A macOS frame of our own.** `shell/mac` is a Swift program: a floating
  panel with swoop in it, drawn by libghostty, shown by a global hotkey
  (alt+shift+space by default). The hotkey again, or a click elsewhere,
  hides it with your text kept; Esc ends it, and the next press is a fresh
  swoop, already drawn, because the next one starts while the panel is
  hidden. cmd+plus, cmd+minus and cmd+0 change the font size and the size
  is kept. No Ghostty.app and no permissions needed.
- **A click on a row is Enter on that row**, in every terminal.
- **`make install`.** Builds everything and runs the frame and the clipboard
  watcher at login through launchd, from this checkout. `make uninstall`
  removes them and keeps your history.

## [0.2.0] - 2026-09-25

Clipboard history and file search, both as views. Everything else in
milestone 0.2 shipped in 0.1.0.

### Added

- **Clipboard history.** A watcher, `swoop-clipd`, starts with the launcher
  and keeps what you copy, text only, newest first, in a file of your own
  under the data directory. Enter on "Clipboard History" opens it; typing
  filters; the preview shows the whole entry; Enter copies it back. Never
  kept: a copy carrying the concealed or transient mark, or one made while
  an app on `~/.config/swoop/clipboard.ignore` is in front (password
  managers by default). `swoop-clipd delete` and `clear` remove entries.
- **File search.** Enter on "Search Files" and type part of a name: files
  under your home folder from Spotlight, newest change first, or the files
  you used most recently when nothing is typed. The preview shows a picture
  as a picture, text as text, a folder as its listing, and the facts for the
  rest. Enter opens the file.

## [0.1.0] - 2026-09-24

The first version a person can build and use. macOS only; Linux and Windows
build and test but have no app source or frame yet.

### Added

- **A launcher in a terminal.** `bin/swoop` runs in any terminal on any OS. On
  a Mac, Ghostty's quick terminal is the window: alt+space shows it, Enter
  opens the app, the panel hides on its own (#11, #13).
- **Every app with its real icon on the row** (#18), and a preview pane with
  the large icon, version, bundle id, and path (#16). Pictures travel over the
  Kitty graphics protocol with Unicode placeholders, so fzf can redraw and
  scroll them like text. `swoop-img` shows any picture the same way.
- **Extensions that are programs.** A folder with one executable that answers
  `list`, `preview`, `run`, and `view`, printing tab-separated lines. Found in
  `~/.config/swoop/extensions` and in `SWOOP_EXTENSIONS` (#21, #27).
- **Navigation like the launchers you know** (#27). Esc clears the bar, then closes. Enter on
  a "view" row opens a pane with its own rows, prompt, and preview; Esc there
  clears, then returns to the root with the old text and the same row
  selected. Enter with no match does nothing (#24).
- **Bundled extensions**: `system` (Sleep, Lock Screen, Toggle Dark Mode,
  Empty Trash) (#21); `define` (Define Word: recent words, alphabetical prefix
  matches from the system word list, definitions from the Mac's own
  dictionary through `swoop-dict`, Enter opens Dictionary.app) (#27); `calc`
  (type `2+2` and a row says `2+2 = 4`; Enter copies the result) (#29).
- **CI on macOS, Linux, and Windows**: gofmt, vet, test, build, shellcheck
  (#14).

### Numbers on the development machine

| what | time |
|---|---|
| startup to first rows | about 30 ms |
| one keystroke at the root | 7 to 9 ms |
| one keystroke inside Define Word | 35 ms |
| the preview of an app | 3 ms warm |

The first run on a machine converts every app icon once and costs about half
a second (#19).

[Unreleased]: https://github.com/beatzball/swoop/compare/v0.18.0...HEAD
[0.18.0]: https://github.com/beatzball/swoop/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/beatzball/swoop/compare/v0.16.1...v0.17.0
[0.16.1]: https://github.com/beatzball/swoop/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/beatzball/swoop/compare/v0.15.1...v0.16.0
[0.15.1]: https://github.com/beatzball/swoop/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/beatzball/swoop/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/beatzball/swoop/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/beatzball/swoop/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/beatzball/swoop/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/beatzball/swoop/compare/v0.10.1...v0.11.0
[0.10.1]: https://github.com/beatzball/swoop/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/beatzball/swoop/compare/v0.9.2...v0.10.0
[0.9.2]: https://github.com/beatzball/swoop/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/beatzball/swoop/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/beatzball/swoop/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/beatzball/swoop/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/beatzball/swoop/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/beatzball/swoop/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/beatzball/swoop/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/beatzball/swoop/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/beatzball/swoop/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/beatzball/swoop/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/beatzball/swoop/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/beatzball/swoop/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/beatzball/swoop/releases/tag/v0.1.0
