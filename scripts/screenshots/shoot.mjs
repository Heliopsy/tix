// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Screenshots every screen of the web interface, and every popup on it, at
// phone, tablet, Full HD and 4K sizes, then writes a contact sheet.
//
// By default it builds nothing and trusts --tix: it seeds a scratch database,
// serves it on a free loopback port, signs in as the seeded administrator and
// captures. The scratch directory and the server are removed on every exit,
// including a failure or ctrl-c. With --url it captures an instance that is
// already running instead, signing in with TIX_SHOT_EMAIL and
// TIX_SHOT_PASSWORD, and changes nothing there beyond the session it opens.
//
// routes.json lists every GET route in internal/web/routes.go, and a Go test
// fails when the two disagree, so a new screen cannot be left out silently.

import { spawn, spawnSync } from "node:child_process";
import { createHmac } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { dirname, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const HERE = dirname(fileURLToPath(import.meta.url));
const MANIFEST = JSON.parse(readFileSync(join(HERE, "routes.json"), "utf8"));

// Findings already reported and owned by somebody, so the strict check can
// gate on everything else from day one. An entry matches a finding on its
// page pattern, a substring of its kind, a substring of the element and,
// when given, a viewport prefix ("phone" covers "phone-dark"). An entry that
// matches nothing on a page the run captured is stale and fails --strict too,
// so the fix that clears a finding also deletes its entry. One marked popup
// is seen only with a popup open, so a run that opens none cannot judge it,
// and one marked varies turns on the fonts installed and is never stale.
const KNOWN = JSON.parse(readFileSync(join(HERE, "known.json"), "utf8")).findings.map((k) => ({ ...k, hits: 0 }));
const knownFor = (dirName, pattern, f) =>
  KNOWN.find(
    (k) =>
      k.page === pattern &&
      f.kind.includes(k.kind) &&
      f.el.includes(k.el) &&
      (!k.viewport || dirName === k.viewport || dirName.startsWith(`${k.viewport}-`)),
  );

const MOBILE_UA =
  "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1";
const TABLET_UA =
  "Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1";

const VIEWPORTS = {
  phone: { viewport: { width: 390, height: 844 }, deviceScaleFactor: 3, isMobile: true, hasTouch: true, userAgent: MOBILE_UA },
  tablet: { viewport: { width: 820, height: 1180 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true, userAgent: TABLET_UA },
  fullhd: { viewport: { width: 1920, height: 1080 }, deviceScaleFactor: 1 },
  "4k": { viewport: { width: 3840, height: 2160 }, deviceScaleFactor: 1 },
  // A laptop, which is where the task list sits between its phone layout and
  // its widest one. Opt-in: the default four are what the docs carry.
  laptop: { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 },
  // A small desktop. The projects screen goes to two columns at 1200px, and
  // between there and the laptop its names broke down to one letter while
  // every captured width looked fine. Opt-in, like laptop.
  desktop: { viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1 },
};
const DEFAULT_VIEWPORTS = ["phone", "tablet", "fullhd", "4k"];

// What each --theme value captures. Each one is a tix_theme cookie value.
const THEME_SETS = { light: ["light"], dark: ["dark"], oled: ["oled"], both: ["light", "dark"], all: ["light", "dark", "oled"] };

// The output directory, and the report column, of one viewport and theme.
const columnOf = (vp, theme) => (theme === "light" ? vp : `${vp}-${theme}`);

// One instant for the whole run. Every page sees the same Date.now(), so a
// relative time reads the same on the first screen and the last, and on every
// viewport, whatever the run's wall time.
const RUN_CLOCK = Date.now();

// The browser's language for the run, set from --locale.
let LOCALE = "en-US";

const QUIET_CSS = `*,*::before,*::after{transition:none!important;animation:none!important;
caret-color:transparent!important;scroll-behavior:auto!important}`;

const USAGE = `usage: node shoot.mjs [flags]

  --tix PATH            tix binary to seed and serve a scratch database with (default mode)
  --url URL             capture a running instance instead; signs in with TIX_SHOT_EMAIL,
                        TIX_SHOT_PASSWORD and, when the tenant asks for a code, TIX_SHOT_TOTP
  --viewports LIST      comma separated: phone,tablet,fullhd,4k,laptop,desktop (default the
                        first four)
  --theme T             light, dark, oled, both (light and dark) or all three (default light)
  --locale L            the browser's language, sent as Accept-Language, such as bg-BG
                        (default en-US)
  --only SUBSTR         only routes whose pattern contains SUBSTR (repeatable, comma separated)
  --max-popups N        popups captured per page state, after dedupe (default 40)
  --out DIR             parent of the timestamped output directory (default out/screenshots)
  --headed              show the browser
  --hostile             also seed content written to break layouts: tasks with long titles, long
                        tags and Markdown descriptions (headings, tables, code, unbroken tokens)
                        sorted to the top of /tasks, sixty more in one project, a long history,
                        long user, project and token names and many expiring tokens
  --strict              exit non-zero when the page check finds anything: a control on two lines,
                        a word broken in the middle, a list row or table cell that leaves one
                        letter on a line, a task row or card out of shape, the page
                        scrolling sideways, content spilling out of its box, a <time> without
                        datetime, or a raw Go time
  --jobs N              viewport and theme combinations captured at once (default 1)

  TIX_SHOT_DEBUG=1 prints how long each step took.
`;

function parseArgs(argv) {
  const a = { viewports: DEFAULT_VIEWPORTS, theme: "light", locale: "en-US", only: [], maxPopups: 40, out: "out/screenshots", jobs: 1 };
  for (let i = 0; i < argv.length; i++) {
    const k = argv[i];
    const v = () => {
      if (i + 1 >= argv.length) throw new Error(`${k} needs a value`);
      return argv[++i];
    };
    if (k === "--tix") a.tix = v();
    else if (k === "--url") a.url = v().replace(/\/+$/, "");
    else if (k === "--viewports") a.viewports = v().split(",").map((s) => s.trim()).filter(Boolean);
    else if (k === "--theme") a.theme = v();
    else if (k === "--locale") a.locale = v();
    else if (k === "--only") a.only.push(...v().split(",").filter(Boolean));
    else if (k === "--max-popups") a.maxPopups = Number(v());
    else if (k === "--out") a.out = v();
    else if (k === "--headed") a.headed = true;
    else if (k === "--strict") a.strict = true;
    else if (k === "--hostile") a.hostile = true;
    else if (k === "--jobs") a.jobs = Number(v());
    else if (k === "-h" || k === "--help") {
      out(USAGE);
      process.exit(0);
    } else throw new Error(`unknown flag ${k}\n\n${USAGE}`);
  }
  for (const vp of a.viewports) if (!VIEWPORTS[vp]) throw new Error(`unknown viewport ${vp}`);
  if (!THEME_SETS[a.theme]) throw new Error(`--theme must be light, dark, oled, both or all`);
  if (!(a.maxPopups >= 0)) throw new Error("--max-popups must be a number");
  if (!(a.jobs >= 1)) throw new Error("--jobs must be 1 or more");
  if (!a.url && !a.tix) throw new Error("pass --tix PATH, or --url URL for a running instance");
  if (a.hostile && a.url) throw new Error("--hostile seeds a scratch database, so it cannot be used with --url");
  return a;
}

// ---------------------------------------------------------------- lifecycle

const cleanups = [];
let cleaning = null;

// Runs every registered cleanup once, newest first. Every caller, the normal
// exit and a signal arriving during it alike, waits on the same run, so the
// process never exits halfway through stopping the server.
function cleanup() {
  cleaning ??= (async () => {
    while (cleanups.length) {
      try {
        await cleanups.pop()();
      } catch (err) {
        say(`cleanup: ${err.message}`);
      }
    }
  })();
  return cleaning;
}

// Output that outlives its reader: once a pipe is closed, as in
// `just screenshots | head`, a write fails, and the run carries on quietly
// rather than dying with the server still up.
function write(stream, line) {
  try {
    stream.write(`${line}\n`);
  } catch {
    // nobody is reading any more
  }
}
const say = (line) => write(process.stderr, line);
const out = (line) => write(process.stdout, line);
for (const stream of [process.stdout, process.stderr]) stream.on("error", () => {});

for (const event of ["uncaughtException", "unhandledRejection"]) {
  process.on(event, async (err) => {
    say(`screenshots: ${err?.message || err}`);
    await cleanup();
    process.exit(1);
  });
}

for (const sig of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(sig, async () => {
    say(`\n${sig}: stopping`);
    await cleanup();
    process.exit(130);
  });
}

function freePort() {
  return new Promise((ok, fail) => {
    const s = createServer();
    s.unref();
    s.on("error", fail);
    s.listen(0, "127.0.0.1", () => {
      const { port } = s.address();
      s.close(() => ok(port));
    });
  });
}

// The environment every tix child runs in: no TIX_* variable from the
// caller's shell, and XDG directories inside the scratch directory, so no
// configuration file, context or default store of the caller's is reachable.
function isolatedEnv(dir) {
  const env = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith("TIX_")) env[k] = v;
  for (const x of ["CONFIG", "DATA", "STATE", "CACHE"]) env[`XDG_${x}_HOME`] = join(dir, x.toLowerCase());
  return env;
}

async function startLocal(tix, hostile) {
  const dir = mkdtempSync(join(tmpdir(), "tix-shots-"));
  cleanups.push(() => rmSync(dir, { recursive: true, force: true }));
  const db = join(dir, "tix.db");
  const env = isolatedEnv(dir);
  const password = "tix-demo-password";
  const seed = spawnSync(tix, ["demo", "seed", "--db", db, "--no-discovery", "--password", password, "-q"], {
    env,
    cwd: dir,
    encoding: "utf8",
  });
  if (seed.status !== 0) throw new Error(`tix demo seed failed: ${seed.stderr || seed.stdout}`);
  if (hostile) seedHostile(tix, db, env, dir);
  // The demo admin is made a global admin from the shell, the way the first
  // one is on a real installation, so the global admin area has a reader.
  const grant = spawnSync(tix, ["--db", db, "--no-discovery", "global-admin", "grant", "nadia@demo.invalid", "-q"], {
    env,
    cwd: dir,
    encoding: "utf8",
  });
  if (grant.status !== 0) throw new Error(`tix global-admin grant failed: ${grant.stderr || grant.stdout}`);
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const server = spawn(
    tix,
    ["serve", "--db", db, "--no-discovery", "--listen", `127.0.0.1:${port}`, "--no-webhook-dispatcher", "--log-level", "warn"],
    { env, cwd: dir, stdio: ["ignore", "ignore", "pipe"] },
  );
  let serverLog = "";
  server.stderr.on("data", (d) => (serverLog = (serverLog + d).slice(-4000)));
  cleanups.push(
    () =>
      new Promise((ok) => {
        if (server.exitCode !== null) return ok();
        const kill = setTimeout(() => server.kill("SIGKILL"), 5000);
        server.once("exit", () => {
          clearTimeout(kill);
          ok();
        });
        server.kill("SIGTERM");
      }),
  );
  for (let i = 0; i < 100; i++) {
    if (server.exitCode !== null) throw new Error(`tix serve exited: ${serverLog}`);
    try {
      if ((await fetch(`${base}/readyz`)).ok) {
        out(`serving a scratch database at ${base}`);
        return { base, email: "nadia@demo.invalid", password, local: true };
      }
    } catch {
      // not listening yet
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(`tix serve did not become ready: ${serverLog}`);
}

// Content shaped like a real imported checklist and worse: Markdown bodies
// with headings, tables, fenced code, nested lists and tokens with no break
// opportunity, long titles and long tags. Every task is highest priority and
// overdue so urgency puts them on the first page of /tasks, and there are
// more than nine so the references change width part way down the list.
const HOSTILE_TOKEN = "checklists/01-product-development-readiness/1.3-openspec-and-working-agreement.md";
function hostileBody(i) {
  return [
    `**Checklist item \`1.3.${i}\`** \u2014 section 01 \u00b7 Product & Development Readiness`,
    "Subsection: OpenSpec",
    "Tier: **V1** \u00b7 Owner: **SWE**",
    "",
    "# A heading inside a description",
    "",
    "Definition of done includes updating OpenSpec on any feature or behaviour-changing fix, written into the team's working agreement, so the obligation outlives any one person.",
    "",
    "| column | another |",
    "|---|---|",
    `| ${"x".repeat(120)} | y |`,
    "",
    "```",
    "y".repeat(200),
    "```",
    "",
    "- **Audit notes:**",
    `  - nested \`${HOSTILE_TOKEN}\``,
    "",
    `https://example.com/${"z".repeat(150)}`,
    "",
    `_Source: \`${HOSTILE_TOKEN}\`_`,
  ].join("\n");
}

function seedHostile(tix, db, env, dir) {
  const run = (argv) => {
    const r = spawnSync(tix, [...argv, "--db", db, "-q"], { env, cwd: dir, encoding: "utf8" });
    if (r.status !== 0) throw new Error(`tix ${argv.slice(0, 3).join(" ")} failed: ${r.stderr || r.stdout}`);
  };
  run(["project", "create", "HOSTILE", "Hostile content"]);
  // Names a list cell has to give room to: two letters, one word of a
  // length that fits a row but not a squeezed one (with a key as long), and
  // a Cyrillic one. Each was broken down to its last letter on /projects.
  run(["project", "create", "QA", "QA"]);
  run(["project", "create", "INFRASTRUCTUREPLATFORM", "Infrastructureplatform"]);
  run(["project", "create", "MREZHI", "Инфраструктура и мрежи", "--description", "Мрежи, DNS и балансьори на натоварването за всички среди"]);
  // A second tenant for the demo admin, named past any width a sidebar
  // entry has, so the tenant switcher and Choose a tenant are drawn.
  run(["tenant", "create", "second", "A second tenant whose name is long enough to wrap in the sidebar of a phone"]);
  run(["tenant", "user", "add", "second", "nadia@demo.invalid", "--role", "admin"]);
  const due = new Date(Date.now() - 86400000).toISOString().slice(0, 10);
  const titles = [
    "1.1.1 Core customer problem works end-to-end",
    "A very long title that keeps going and going well past any reasonable width for a single row in the list view of tasks, and then some more",
    HOSTILE_TOKEN,
    "w".repeat(90),
    "tagged",
    "1.3.15 OpenSpec updated on every behaviour change",
  ];
  for (let i = 0; i < 12; i++) {
    const argv = ["task", "add", titles[i % titles.length], "-p", "HOSTILE", "--priority", "highest", "--due", due, "--body", hostileBody(i)];
    if (i % 3 === 1) argv.push("--tag", "an-extremely-long-tag-name-without-any-spaces-at-all-anywhere", "--tag", "another-long-tag-name-here");
    if (i % 4 === 2) argv.push("--assignee", "nadia");
    run(argv);
  }
}

// ---------------------------------------------------------------- sign in

function totp(secret, now = Date.now()) {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  let bits = "";
  for (const c of secret.toUpperCase().replace(/[^A-Z2-7]/g, "")) bits += alphabet.indexOf(c).toString(2).padStart(5, "0");
  const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(now / 30000)));
  const h = createHmac("sha1", key).update(counter).digest();
  const o = h[h.length - 1] & 15;
  return String((h.readUInt32BE(o) & 0x7fffffff) % 1e6).padStart(6, "0");
}

async function signIn(page, target) {
  await page.goto(`${target.base}/login`, { waitUntil: "domcontentloaded" });
  await page.fill("#email", target.email);
  await page.fill("#password", target.password);
  const away = (u) => !u.pathname.startsWith("/login");
  const landed = () =>
    Promise.race([
      page.waitForURL(away, { timeout: 15000 }),
      page.locator("input#code").waitFor({ timeout: 15000 }),
      page.locator("p.flash.error").waitFor({ timeout: 15000 }),
    ]).catch(() => {});
  await page.click("form[action='/login'] button[type=submit]");
  await landed();
  if (await page.locator("input#code").count()) {
    if (!target.totp) throw new Error("the instance asks for a second factor; set TIX_SHOT_TOTP to the account's TOTP secret");
    if (await page.locator("text=/recovery codes|scan|enrol/i").count() && !(await page.locator("input[name=ticket]").count())) {
      throw new Error("the account has no second factor enrolled yet; enrol it once by hand first");
    }
    await page.fill("input#code", totp(target.totp));
    await page.locator("input#code").press("Enter");
    await page.waitForURL(away, { timeout: 15000 }).catch(() => {});
  }
  if (!away(new URL(page.url()))) {
    const why = (await page.locator("p.flash.error").first().textContent().catch(() => "")) || "still on /login";
    throw new Error(`sign in failed: ${why.trim()}`);
  }
}

// Things the seed does not write, so the screens that show one have one.
// Only ever run against the scratch database.
async function addFixtures(page, base, taskRef) {
  const post = async (path, data) => {
    const r = await page.request.post(`${base}/api/v1${path}`, { data });
    if (!r.ok()) say(`fixture ${path}: ${r.status()} ${(await r.text()).slice(0, 200)}`);
  };
  await post("/templates", { name: "Release checklist", task_ref: taskRef, with_subtasks: true, due_in: "3d" });
  await post("/filters", { name: "Urgent", query: "priority:1", shared: true });
  await post("/filters", { name: "Mine open", query: "assignee:me" });
  await post("/channels", { name: "Phone", url: "https://ntfy.invalid/tix-demo", format: "ntfy" });
  await post("/calendar", {});
}

// Content written to break a layout rather than to look good: tokens with no
// place to wrap, names longer than any column, Markdown that renders as a
// table or a code block, a project with more tasks than a page holds and a
// task with a long history. A screen that holds up against this holds up
// against what people paste. Additive only: it adds rows on top of the demo
// and changes none, so a route's preferred parameter still resolves.
const HOSTILE = (() => {
  const word = "Wolfeschlegelsteinhausenbergerdorffvoralternwarenge";
  const hex = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
  const url = `https://ci.example.invalid/artifacts/builds/2026/11/06/regression-${hex}/report.html?filter=${"x".repeat(48)}`;
  const path = "internal/service/workflow/transitions/validators/strict_mode_regression_guard_test.go";
  const body = [
    `# ${word}${word}`,
    "",
    `Paste from a log: \`${hex}${hex}\` then ${url} and ${path}:1234.`,
    "",
    `An unbroken token in prose: ${"A".repeat(30)}${word}${"9".repeat(20)}.`,
    "",
    "| Column with a long header that keeps going | Path | Hash | Status | Owner | Notes |",
    "| --- | --- | --- | --- | --- | --- |",
    `| ${word} | \`${path}\` | ${hex} | blocked-on-upstream-dependency | ${word} | ${url} |`,
    `| short | \`a/b\` | ${hex.slice(0, 8)} | ok | me | - |`,
    "",
    "```go",
    `func ${word}(ctx context.Context, ${"argument".repeat(6)} string) error { return fmt.Errorf("${"wrapped: ".repeat(12)}%w", errUpstream) }`,
    "```",
    "",
    `> A quoted line ${"that keeps going ".repeat(8)}${word}${word}`,
    "",
    `- one ${url}`,
    `  - nested ${path}`,
    `    - deeper ${hex}${hex}`,
  ].join("\n");
  const title = (n) =>
    `Investigate why the background synchronisation worker retries upstream webhook deliveries after the lease expires ${n} ${word}${hex.slice(0, 24)}`;
  return { word, hex, url, path, body, title };
})();

async function addHostileFixtures(page, base, taskRef) {
  const api = async (method, path, data) => {
    const r = await page.request.fetch(`${base}/api/v1${path}`, { method, data });
    if (!r.ok()) {
      say(`hostile fixture ${method} ${path}: ${r.status()} ${(await r.text()).slice(0, 200)}`);
      return null;
    }
    return r.json().catch(() => null);
  };
  const { word, hex, url, path, body, title } = HOSTILE;
  await api("POST", "/projects", { key: "overflow", name: `Overflow ${word} ${word} regression project with a long name` });
  const created = [];
  for (let i = 1; i <= 64; i++) {
    const t = await api("POST", "/tasks", {
      project_ref: "web",
      title: i % 4 === 0 ? `${word}${word}${i}` : title(i),
      body: i % 2 ? body : `${url}\n\n${path}`,
      priority: (i % 4) + 1,
      tags: i % 3 ? [`${word.toLowerCase()}-${i}`, "regression"] : undefined,
    });
    if (t?.ref) created.push(t.ref);
    if (t?.ref && i % 5 === 0) await api("PATCH", `/tasks/${encodeURIComponent(t.ref)}`, { due_at: new Date(RUN_CLOCK + i * 86400000).toISOString(), version: 0 });
  }
  await api("POST", "/tasks", { project_ref: "overflow", title: title(0), body });
  await api("PATCH", `/tasks/${encodeURIComponent(taskRef)}`, { body, version: 0 });
  for (let i = 1; i <= 25; i++) {
    await api("PATCH", `/tasks/${encodeURIComponent(taskRef)}`, { priority: (i % 4) + 1, version: 0 });
    await api("POST", `/tasks/${encodeURIComponent(taskRef)}/comments`, { body: i % 2 ? body : `${hex}${hex} ${url}` });
  }
  if (created[0]) await api("PATCH", `/tasks/${encodeURIComponent(taskRef)}`, { parent_ref: created[0], version: 0 });
  // A subtask chain deeper than the task screen draws at once, with the
  // longest titles, so the tree's indent, its fold buttons and the Show
  // subtasks link are captured at phone width.
  let parent = taskRef;
  for (let i = 1; i <= 5; i++) {
    const sub = await api("POST", "/tasks", { project_ref: taskRef.replace(/-\d+$/, ""), title: title(i), parent_ref: parent });
    if (!sub?.ref) break;
    parent = sub.ref;
  }
  for (let i = 1; i <= 3; i++) {
    await api("POST", "/users", {
      display_name: `${word} ${i} Konstantinopolskaya-${word}`,
      email: `${word.toLowerCase()}.${i}.${hex.slice(0, 20)}@example.invalid`,
      handle: `h${i}-${word.toLowerCase()}`.slice(0, 40),
      role: "member",
    });
  }
  // Sync sources whose rows carry the longest things the screen draws for
  // one: every "missing on the server" line, a stored mapping and a long url.
  await api("PUT", "/sync/sources", { system: "openproject", name: `${word}-${hex.slice(0, 16)}` });
  await api("PUT", "/sync/sources", {
    system: "openproject",
    name: "op",
    config: { url: `https://openproject.example.invalid/${word}/${hex}`, project: word.toLowerCase() },
    mapping: `version: 1\nproject: web\nidentity:\n  id: id\nfields:\n  subject: title\n  description.raw: body\n`,
  });
  const day = 24 * 60 * 60 * 1000;
  for (let i = 1; i <= 24; i++) {
    await api("POST", "/tokens", {
      name: i % 3 ? `ci-${word.toLowerCase()}-${hex.slice(0, 16)}-${i}` : `deploy ${i}`,
      scopes: ["task:read"],
      expires_at: i % 2 ? new Date(RUN_CLOCK + i * 7 * day).toISOString() : undefined,
    });
  }
}

// ---------------------------------------------------------------- page work

// Waits for the page to stop changing. networkidle is only worth waiting for
// after a navigation, and never for long: a live screen keeps a connection
// open and would hold every shot to the timeout.
async function settle(page, { navigated = false } = {}) {
  await page.waitForLoadState("domcontentloaded").catch(() => {});
  if (navigated) await page.waitForLoadState("networkidle", { timeout: 1500 }).catch(() => {});
  await page
    .waitForFunction(() => !document.querySelector(".htmx-request, .htmx-settling, .htmx-swapping, .htmx-added"), null, {
      timeout: 4000,
    })
    .catch(() => {});
  await page.evaluate(async () => {
    await document.fonts.ready;
    await Promise.all(
      [...document.images].filter((i) => !i.complete).map((i) => new Promise((r) => ((i.onload = i.onerror = r), setTimeout(r, 3000)))),
    );
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
  });
}

const DEBUG = !!process.env.TIX_SHOT_DEBUG;
let lastMark = Date.now();
function mark(what) {
  if (!DEBUG) return;
  const now = Date.now();
  say(`  [${now - lastMark}ms] ${what}`);
  lastMark = now;
}

// A touch viewport is not captured with fullPage. Playwright draws a full-page
// shot under a device metrics override of its own that drops touch emulation,
// so while it captures, (hover: none) and (pointer: coarse) stops matching and
// the shot shows what a phone hides. Growing the viewport itself to the page's
// height keeps the context's touch and mobile emulation, and the shot is then
// one plain viewport capture.
async function shoot(page, file, layout) {
  mkdirSync(dirname(file), { recursive: true });
  await page.evaluate(() => window.scrollTo(0, 0));
  mark(`before ${file.split("/").pop()}`);
  const opts = { path: file, animations: "disabled", caret: "hide" };
  const touch = await page.evaluate(() => matchMedia("(hover: none) and (pointer: coarse)").matches);
  if (!touch) {
    await page.screenshot({ ...opts, fullPage: true });
    mark("shot");
    if (layout) for (const f of await page.evaluate(LAYOUT_SCRIPT)) layout(f);
    return;
  }
  const size = page.viewportSize();
  try {
    let height = size.height;
    for (let i = 0; i < 4; i++) {
      const want = Math.max(size.height, await page.evaluate(() => document.documentElement.scrollHeight));
      if (want === height) break;
      height = want;
      await page.setViewportSize({ width: size.width, height });
      await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
    }
    await page.screenshot(opts);
  } finally {
    await page.setViewportSize(size);
  }
  mark("shot");
  if (layout) for (const f of await page.evaluate(LAYOUT_SCRIPT)) layout(f);
}

// ---------------------------------------------------------------- layout check

// What counts as a control, whose label is one unit and must sit on one line,
// and what counts as a label or heading, whose words must never be split.
// A "Save" drawn as "Sav" over "e" is what this exists to catch: the browser
// draws it without complaint, and no screenshot reviewer reads every button.
const LAYOUT = {
  controls: [
    "button", "summary", "[role=button]", "[role=menuitem]", "[role=tab]",
    ".flowgo", ".ghostlink", ".segment", ".badge", ".pill", ".chip", ".qchip", ".role", ".state",
    ".evchip", ".statuspill", ".navbadge", ".pager-step", ".backlink a", "nav.tabs a", "kbd",
  ].join(","),
  words: "h1,h2,h3,h4,h5,h6,label,legend,th,dt",
  // The text of a list row or a table cell: a name, a key, a description, a
  // count. Rendered Markdown is prose somebody wrote and is left out. A lane
  // heading is judged the same way: its name is a flex item that shrank, so
  // the heading check's too-wide exemption let a project name split mid-word.
  cells: "td, .projrow-title, .projrow-desc, .recrow-title, .recrow-meta, .person-id, .tm, .lane > .grouphead > h2",
  prose: ".md, [contenteditable], pre",
  rows: "ul.tasklist",
  cards: "article.card",
  blocks: "p,ul,ol,h1,h2,h3,h4,h5,h6,pre,table,blockquote,hr",
  aside: "[popover],details,dialog",
  columnsFrom: 640,
};

// Runs in the page. Returns every visible control whose label takes more than
// one line or runs past the window's edge, and every control, label or
// heading with a word split across two lines. Lines are told apart by the
// rectangles a Range reports for each text node, which is the only place the
// browser says where it broke a line.
function layoutFindings({ controls, words, cells, prose, rows, cards, blocks, aside, columnsFrom }) {
  const found = [];
  const shown = (el) => {
    if (el.closest("[hidden], .sr-only, [aria-hidden=true] > .sr-only")) return false;
    const r = el.getBoundingClientRect();
    if (r.width <= 2 || r.height <= 2) return false;
    const cs = getComputedStyle(el);
    return cs.visibility !== "hidden" && cs.display !== "none";
  };
  const texts = (el) => {
    const out = [];
    const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    for (let n = walk.nextNode(); n; n = walk.nextNode()) {
      if (!n.nodeValue.trim()) continue;
      const p = n.parentElement;
      if (!p || p.closest(".sr-only") || p.getBoundingClientRect().width <= 2) continue;
      out.push(n);
    }
    return out;
  };
  const rects = (range) => [...range.getClientRects()].filter((r) => r.width > 0.5 && r.height > 0.5);
  const lines = (nodes) => {
    const tops = [];
    for (const n of nodes) {
      const r = document.createRange();
      r.selectNodeContents(n);
      for (const b of rects(r)) {
        const mid = b.top + b.height / 2;
        if (!tops.some((t) => Math.abs(t - mid) < b.height / 2)) tops.push(mid);
      }
    }
    return tops.length;
  };
  const ctx2d = document.createElement("canvas").getContext("2d");
  // A run of characters with no break opportunity that is wider than the box
  // it sits in has to be broken or has to spill, and breaking it is the right
  // call. Such a token is not reported as a split word.
  const tooWide = (n, index) => {
    const v = n.nodeValue;
    let a = index;
    let b = index;
    while (a > 0 && !/\s/.test(v[a - 1])) a--;
    while (b < v.length && !/\s/.test(v[b])) b++;
    let box = n.parentElement;
    while (box.parentElement && /^(inline|contents)$/.test(getComputedStyle(box).display)) box = box.parentElement;
    const cs = getComputedStyle(n.parentElement);
    ctx2d.font = cs.font || `${cs.fontSize} ${cs.fontFamily}`;
    return ctx2d.measureText(v.slice(a, b)).width > box.clientWidth * 0.9;
  };
  const broken = (nodes) => {
    for (const n of nodes) {
      for (const m of n.nodeValue.matchAll(/\p{L}{2,}/gu)) {
        const r = document.createRange();
        r.setStart(n, m.index);
        r.setEnd(n, m.index + m[0].length);
        const tops = new Set(rects(r).map((b) => Math.round(b.top)));
        if (tops.size > 1 && !tooWide(n, m.index)) return m[0];
      }
    }
    return "";
  };
  // A split in a list row or table cell, judged without the too-wide
  // exemption above. That exemption is what hid a project name broken down to
  // one letter: the cell had collapsed, so every word in it was wider than
  // its box. A run of up to 24 characters between spaces fits any cell that
  // has not collapsed, so splitting one is reported, as "one letter left on
  // a line" when a piece is a single character. A longer run is a token (an
  // address, a hash, a pasted path) and breaking it is the cell's right call
  // once it is wider than the cell. Lines are told apart one character at a time, since a split
  // word is two rectangles and which characters went where is the point.
  const SHORT_WORD = 24;
  // A cell that truncates (a one-line clamp, a clipped box) breaks the word
  // onto a line nobody sees; what shows is the word cut short with an
  // ellipsis, which is the truncation asked for. Only what shows is judged.
  const clipOf = (n) => {
    for (let a = n.parentElement; a && a !== document.body; a = a.parentElement) {
      if (/(hidden|clip)/.test(getComputedStyle(a).overflowY)) return a.getBoundingClientRect();
    }
    return null;
  };
  const cellSplit = (nodes) => {
    for (const n of nodes) {
      const clip = clipOf(n);
      for (const m of n.nodeValue.matchAll(/[\p{L}\p{N}]{2,}/gu)) {
        const whole = document.createRange();
        whole.setStart(n, m.index);
        whole.setEnd(n, m.index + m[0].length);
        if (new Set(rects(whole).map((b) => Math.round(b.top))).size < 2) continue;
        const parts = new Map();
        for (let i = 0; i < m[0].length; i++) {
          const r = document.createRange();
          r.setStart(n, m.index + i);
          r.setEnd(n, m.index + i + 1);
          const b = rects(r)[0];
          if (!b || (clip && (b.top + b.height / 2 > clip.bottom || b.top + b.height / 2 < clip.top))) continue;
          const top = [...parts.keys()].find((t) => Math.abs(t - b.top) < b.height / 2) ?? b.top;
          parts.set(top, (parts.get(top) || "") + m[0][i]);
        }
        if (parts.size < 2) continue;
        const v = n.nodeValue;
        let a = m.index;
        let b = m.index + m[0].length;
        while (a > 0 && !/\s/.test(v[a - 1])) a--;
        while (b < v.length && !/\s/.test(v[b])) b++;
        if (b - a > SHORT_WORD && tooWide(n, m.index)) continue;
        const shown = [...parts.values()].join(" / ");
        if ([...parts.values()].some((p) => p.length === 1)) return { kind: "one letter left on a line", word: shown };
        return { kind: "word split in a list cell", word: shown };
      }
    }
    return null;
  };
  const scrolls = (el) => {
    for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) {
      if (/(auto|scroll|hidden|clip)/.test(getComputedStyle(a).overflowX)) return true;
    }
    return false;
  };
  const pastEdge = (el) => el.getBoundingClientRect().right > document.documentElement.clientWidth + 1 && !scrolls(el);
  const name = (el) => {
    let s = el.tagName.toLowerCase();
    if (el.id) s += `#${el.id}`;
    for (const c of el.classList) s += `.${c}`;
    return s;
  };
  const label = (el) => (el.innerText || el.textContent || "").replace(/\s+/g, " ").trim().slice(0, 60);
  const seen = new Set();
  const report = (el, kind, extra) => {
    const key = `${kind}|${name(el)}|${label(el)}`;
    if (seen.has(key)) return;
    seen.add(key);
    found.push({ kind, el: name(el), text: label(el), word: extra || "" });
  };
  for (const el of document.querySelectorAll(controls)) {
    if (!shown(el)) continue;
    if (el.parentElement && el.parentElement.closest(controls) && !el.matches("kbd, .badge, .pill, .navbadge")) continue;
    const nodes = texts(el);
    if (!nodes.length) continue;
    const w = broken(nodes);
    if (w) report(el, "word split", w);
    else if (lines(nodes) > 1) report(el, "control on two lines");
    else if (pastEdge(el)) report(el, "control past the window edge");
  }
  for (const el of document.querySelectorAll(words)) {
    if (!shown(el)) continue;
    const w = broken(texts(el));
    if (w) report(el, "word split", w);
  }
  for (const el of document.querySelectorAll(cells)) {
    if (!shown(el) || el.closest(prose) || el.closest(controls)) continue;
    const nodes = texts(el).filter((n) => !n.parentElement.closest(`${controls}, ${prose}`));
    const f = cellSplit(nodes);
    if (f) report(el, f.kind, f.word);
  }

  // A task row or card is a summary of a task. Its description, rendered,
  // belongs on the task, and a row wider than its list or far taller than
  // its neighbours is the list losing its shape. Popovers and folds inside a
  // row are its menus, drawn elsewhere, so their paragraphs do not count.
  const wider = (el, box) => el.scrollWidth > el.clientWidth + 1 || el.getBoundingClientRect().right > box.getBoundingClientRect().right + 1;
  const leaked = (el) => [...el.querySelectorAll(blocks)].find((b) => !b.closest(aside) && shown(b));
  for (const list of document.querySelectorAll(rows)) {
    if (!shown(list)) continue;
    const items = [...list.querySelectorAll(":scope > li.task")].filter(shown);
    for (const li of items) {
      if (wider(li, list)) report(li, "row wider than its list");
      const b = leaked(li);
      if (b) report(li, "markdown block inside a row", b.tagName.toLowerCase());
    }
    if (items.length < 3) continue;
    const heights = items.map((li) => li.getBoundingClientRect().height).sort((x, y) => x - y);
    const median = heights[Math.floor(heights.length / 2)];
    for (const li of items) {
      if (li.getBoundingClientRect().height > 2 * median + 1) report(li, "row over twice the height of the others", `${Math.round(median)}px`);
    }
    if (document.documentElement.clientWidth < columnsFrom) continue;
    const at = new Map();
    for (const li of items) {
      for (const cell of li.querySelectorAll(".task-meta > .tm")) {
        if (!shown(cell)) continue;
        const kind = [...cell.classList].find((c) => c.startsWith("tm-"));
        const x = Math.round(cell.getBoundingClientRect().left);
        if (!at.has(kind)) at.set(kind, { x, li });
        else if (Math.abs(at.get(kind).x - x) > 1) {
          report(li, "column out of line with the rows above", `${kind} ${at.get(kind).x}px vs ${x}px`);
          at.set(kind, { x, li });
        }
      }
    }
  }
  for (const card of document.querySelectorAll(cards)) {
    if (!shown(card)) continue;
    const box = card.parentElement.closest(".column, .lane, .board, .lanes") || card.parentElement;
    if (wider(card, box)) report(card, "card wider than its column");
    const b = leaked(card);
    if (b) report(card, "markdown block inside a card", b.tagName.toLowerCase());
  }

  for (const f of pageFindings(shown, name, label)) report(f.el, f.kind, f.word);
  return found;
}

// The checks that hold on every screen, whatever it shows. Runs in the page,
// inside layoutFindings, so it reuses its idea of shown, name and label.
//
// The page scrolling sideways: on a phone that is the whole screen sliding
// under a thumb, and the usual cause is one long token in one row.
//
// A box its content spills out of: an element that neither clips nor scrolls
// (overflow-x visible) whose content is wider than it. A container that
// clips or scrolls has chosen what happens to the extra and is left alone.
// Only the innermost such box is reported, since every visible ancestor of
// it overflows too.
//
// Time: every <time> carries a machine-readable datetime, and no visible text
// or tooltip shows what Go prints for a zero or a default-formatted time.
function pageFindings(shown, name, label) {
  const out = [];
  const se = document.scrollingElement || document.documentElement;
  const vw = document.documentElement.clientWidth;
  const inScroller = (el) => {
    for (let a = el.parentElement; a && a !== document.body && a !== document.documentElement; a = a.parentElement) {
      if (/(auto|scroll|hidden|clip)/.test(getComputedStyle(a).overflowX)) return true;
    }
    return false;
  };
  const skip = (el) => el.closest("svg, [hidden], dialog:not([open]), [popover]:not(:popover-open), .sr-only, [data-shot-quiet]");
  if (se.scrollWidth > vw) {
    let culprit = null;
    for (const el of document.body.querySelectorAll("*")) {
      if (skip(el) || !shown(el) || inScroller(el)) continue;
      const r = el.getBoundingClientRect();
      if (r.right > vw + 0.5 && ![...el.children].some((c) => c.getBoundingClientRect().right > vw + 0.5)) {
        culprit = el;
        break;
      }
    }
    out.push({ el: culprit || document.body, kind: `page scrolls sideways (${se.scrollWidth}px in ${vw}px)` });
  }
  // A few pixels is a negative margin or a rounding, not a layout coming apart.
  const SLACK = 3;
  const seen = (el) => el.checkVisibility({ visibilityProperty: true });
  const spilled = new Map();
  const box = (cs) => !/^(inline|contents|table-row|table-row-group|table-header-group|table-footer-group)$/.test(cs.display);
  const spill = (start, right) => {
    for (let a = start; a && a !== document.body; a = a.parentElement) {
      const cs = getComputedStyle(a);
      if (cs.overflowX !== "visible" || cs.clipPath !== "none") return;
      if (box(cs)) {
        const r = a.getBoundingClientRect();
        const edge = r.right - parseFloat(cs.borderRightWidth || "0");
        if (right > edge + SLACK) {
          spilled.set(a, Math.max(spilled.get(a) || 0, Math.round(right - edge)));
          return;
        }
      }
      if (cs.position === "absolute" || cs.position === "fixed") return;
    }
  };
  const tw = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n = tw.nextNode(); n; n = tw.nextNode()) {
    const p = n.parentElement;
    if (!n.nodeValue.trim() || !p || p.closest("script, style, template, select, textarea") || skip(p)) continue;
    if (!seen(p)) continue;
    const r = document.createRange();
    r.selectNodeContents(n);
    const right = Math.max(...[...r.getClientRects()].filter((b) => b.width > 0.5).map((b) => b.right), -Infinity);
    if (right > -Infinity) spill(p, right);
  }
  for (const el of document.body.querySelectorAll("img, svg, input:not([type=hidden]), select, textarea, video, canvas")) {
    if (el.parentElement?.closest("svg") || skip(el.parentElement) || !shown(el) || !seen(el)) continue;
    spill(el.parentElement, el.getBoundingClientRect().right);
  }
  for (const [el, px] of spilled) {
    if ([...spilled.keys()].some((o) => o !== el && el.contains(o))) continue;
    out.push({ el, kind: `content spills ${px}px out of its box` });
  }
  // The task screens' filter toolbar is one row on a wide window, never more
  // than an eighth of its height, and at most two rows on a phone: it used to
  // take a third of the screen above the first task.
  // Rows are counted from the controls themselves, and not while an (i) in
  // the bar is open, which is meant to push the row apart.
  const bar = document.querySelector("[data-filter-toolbar]");
  if (bar && shown(bar) && !bar.querySelector("details[open]")) {
    const h = bar.getBoundingClientRect().height;
    const tops = [];
    for (const c of bar.querySelectorAll("input:not([type=hidden]), button, a.btn, .segmented, summary")) {
      if (c.closest("[popover], .sr-only") || !shown(c)) continue;
      const r = c.getBoundingClientRect();
      const mid = r.top + r.height / 2;
      if (!tops.some((t) => Math.abs(t - mid) < r.height / 2)) tops.push(mid);
    }
    if (vw >= 900 && h > window.innerHeight / 8) out.push({ el: bar, kind: `filter toolbar ${Math.round(h)}px, over an eighth of the window` });
    if (tops.length > (vw >= 900 ? 1 : 2)) out.push({ el: bar, kind: `filter toolbar on ${tops.length} rows` });
  }
  // And the tasks start near the top: within 200px of the content's top on a
  // Full HD window and 310px on a phone, a little over what the layout
  // measures today so it cannot quietly grow back. A project's board used to start
  // 290px down, under a title, three lines of meta, quick add, the toolbar,
  // a repeated workflow line and a stray (i). Measured only with nothing in
  // force that is meant to push the tasks down: chips, a refusal, a toast,
  // the lanes-by-tag note or an open (i). The pager over the listing is not
  // counted: a project with one page has none, and on a wide screen it is
  // held to one slim line of its own below.
  const main = document.querySelector("main.wrap");
  const first = document.querySelector("#tasks-listing [data-shortcut-row]");
  const pushed = [
    ...document.querySelectorAll(
      ".fbchips, .filterfault, .flash, .lanes-note, .boardfault, .addpop.is-inplace, .quickadd-preview > *, details.tip[open], .taskbar ~ .lede, [popover]:popover-open",
    ),
  ].some(shown);
  // An (i) opened on purpose pushes the tasks down wherever it sits, so the
  // gate stays out of those shots.
  const tipOpen = !!document.querySelector("details.field-info[open], details.tip[open]");
  if (bar && main && first && !pushed && !tipOpen && (vw >= 1600 || vw < 600)) {
    const frame = first.closest(".board, .lanes") || first;
    const pager = document.querySelector("#tasks-listing > nav.pager");
    const over = pager && shown(pager) && pager.getBoundingClientRect().bottom <= frame.getBoundingClientRect().top ? pager.getBoundingClientRect().height + 8 : 0;
    const top = Math.round(frame.getBoundingClientRect().top - main.getBoundingClientRect().top - over);
    const most = vw >= 1600 ? 200 : 310;
    if (top > most) out.push({ el: frame, kind: `tasks start ${top}px down the screen, over ${most}px` });
  }
  const pagerOver = document.querySelector("#tasks-listing > nav.pager");
  if (pagerOver && shown(pagerOver) && vw >= 900 && pagerOver.getBoundingClientRect().height > 44) {
    out.push({ el: pagerOver, kind: `pager over the tasks ${Math.round(pagerOver.getBoundingClientRect().height)}px tall, more than one line` });
  }
  for (const el of document.querySelectorAll("time")) {
    const dt = el.getAttribute("datetime");
    if (!dt) out.push({ el, kind: "time without datetime" });
    else if (/^0001-01-01/.test(dt)) out.push({ el, kind: "time with a zero datetime", word: dt });
  }
  const goTime = /0001-01-01|\+0000 UTC|\bm=[+-]\d/;
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    const m = n.nodeValue.match(goTime);
    const p = n.parentElement;
    if (m && p && !p.closest("script, style, template") && shown(p) && seen(p)) out.push({ el: p, kind: "raw Go time", word: m[0] });
  }
  for (const el of document.querySelectorAll("[title]")) {
    const m = el.getAttribute("title").match(goTime);
    if (m && shown(el) && seen(el)) out.push({ el, kind: "raw Go time in a tooltip", word: m[0] });
  }
  return out;
}

// Both checks as one expression, since page.evaluate ships a function's source
// and nothing it refers to.
const LAYOUT_SCRIPT = `(() => { ${pageFindings}; return (${layoutFindings})(${JSON.stringify(LAYOUT)}); })()`;

function slug(s, max = 60) {
  return (
    s
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "")
      .slice(0, max)
      .replace(/-+$/, "") || "root"
  );
}

function pageSlug(pattern) {
  return slug(pattern.replace(/\{([a-z]+)\}/g, (_, n) => n.toUpperCase()), 80);
}

// Marks every popup the page can show with data-shot and describes it. A
// popup is a [popover] with an id, a <details> or a <dialog>. Its kind and
// text say whether it was already captured on another page, which keeps the
// sidebar and a tip with the same words to one shot per viewport. Its family
// is its kind without the row it belongs to plus the shape of its markup, so
// the same menu on fifty rows is captured once per page.
function discover() {
  const norm = (s) => (s || "").replace(/\s+/g, " ").trim();
  const out = [];
  let n = 0;
  const scope = document.querySelector("dialog[open]:modal") || document;
  const REF = /\b[A-Za-z0-9]+-[0-9]+\b/g;
  const skeleton = (el) =>
    [...el.querySelectorAll("*")].map((d) => d.tagName + "." + [...d.classList].sort().join(".")).join(" ");
  const label = (el) => norm(el.getAttribute("aria-label") || el.getAttribute("title") || el.textContent).slice(0, 60);
  for (const el of scope.querySelectorAll("[popover][id]")) {
    if (el.matches(":popover-open")) continue;
    const kind = "popover-" + el.id.replace(/-[a-z0-9]+-[0-9]+$/, "").replace(/[0-9a-zA-Z]{26}/g, "ID");
    const perRow = kind !== `popover-${el.id}`;
    const family = perRow ? kind : `${kind.includes("-", 8) ? kind.replace(/-[^-]+$/, "") : kind}#${skeleton(el)}`;
    el.dataset.shot = String(++n);
    out.push({ shot: n, type: "popover", kind, family, row: perRow, name: el.id, text: norm(el.textContent).slice(0, 2000) });
  }
  for (const el of scope.querySelectorAll("details")) {
    if (el.open) continue;
    const summary = el.querySelector(":scope > summary");
    if (!summary) continue;
    const kind = "details-" + ([...el.classList].join(".") || "plain");
    const name = label(summary) || kind;
    el.dataset.shot = String(++n);
    const general = name.replace(REF, "REF");
    out.push({ shot: n, type: "details", kind, family: `${kind}:${general}#${skeleton(el)}`, row: general !== name, name, text: norm(el.textContent).slice(0, 2000) });
  }
  for (const el of scope.querySelectorAll("dialog[id]")) {
    if (el.open) continue;
    el.dataset.shot = String(++n);
    out.push({ shot: n, type: "dialog", kind: "dialog-" + el.id, family: el.id, name: el.id, text: norm(el.textContent).slice(0, 2000) });
  }
  return out;
}

// Puts the page back the way it loaded: every popover hidden, every
// disclosure this script opened closed, every dialog shut.
function resetPopups() {
  document.querySelectorAll(":popover-open").forEach((p) => {
    try {
      p.hidePopover();
    } catch {
      // already gone
    }
  });
  document.querySelectorAll("details[data-shot][open]").forEach((d) => d.removeAttribute("open"));
  document.querySelectorAll("dialog[open]:not(#taskdlg)").forEach((d) => d.close());
  const help = document.getElementById("shortcuts-help");
  if (help && !help.hidden) help.querySelector("[data-shortcuts-close]")?.click();
  if (document.activeElement && document.activeElement !== document.body) document.activeElement.blur();
}

// The popups enclosing one, outermost first, so they can be opened in turn.
function ancestors(shot) {
  const el = document.querySelector(`[data-shot="${shot}"]`);
  const chain = [];
  for (let p = el?.parentElement; p; p = p.parentElement) {
    if (p.matches("details") && !p.open) chain.unshift({ type: "details", shot: p.dataset.shot });
    if (p.matches("[popover][id]") && !p.matches(":popover-open")) chain.unshift({ type: "popover", shot: p.dataset.shot, id: p.id });
  }
  return chain;
}

async function visibleTrigger(page, c) {
  const loc =
    c.type === "popover"
      ? page.locator(`[popovertarget="${c.name}"]:not([popovertargetaction="hide"])`)
      : page.locator(`[data-shot="${c.shot}"] > summary`);
  const count = await loc.count();
  for (let i = 0; i < count; i++) if (await loc.nth(i).isVisible()) return loc.nth(i);
  return null;
}

async function isOpen(page, shot) {
  return page.evaluate((s) => {
    const el = document.querySelector(`[data-shot="${s}"]`);
    if (!el) return false;
    if (el.matches("details")) return el.open;
    if (el.matches("dialog")) return el.open;
    return el.matches(":popover-open");
  }, shot);
}

async function openPopup(page, c) {
  if (c.type === "dialog") return false;
  let trig = await visibleTrigger(page, c);
  if (!trig) {
    for (const a of await page.evaluate(ancestors, c.shot)) {
      if (a.type === "details") await page.evaluate((s) => document.querySelector(`[data-shot="${s}"]`)?.setAttribute("open", ""), a.shot);
      else {
        const t = await visibleTrigger(page, { type: "popover", name: a.id });
        if (t) await t.click();
      }
    }
    trig = await visibleTrigger(page, c);
  }
  if (!trig) return false;
  await trig.scrollIntoViewIfNeeded().catch(() => {});
  await trig.click({ timeout: 1500 }).catch(() => {});
  return isOpen(page, c.shot);
}

async function applyState(page, state) {
  // click is a selector, or a list of them clicked in turn: a menu's
  // button, then an item in the menu it opened.
  for (const sel of [].concat(state.click || [])) {
    const loc = page.locator(sel);
    const n = await loc.count();
    let clicked = false;
    for (let i = 0; i < n && !clicked; i++) {
      if (await loc.nth(i).isVisible()) {
        await loc.nth(i).click();
        clicked = true;
      }
    }
    if (!clicked) return false;
  }
  if (state.press) {
    await page.evaluate(() => document.activeElement?.blur());
    await page.keyboard.press(state.press);
  }
  if (state.wait) {
    try {
      await page.locator(state.wait).first().waitFor({ state: "attached", timeout: 5000 });
    } catch {
      return false;
    }
  }
  await settle(page);
  return true;
}

// ---------------------------------------------------------------- plan

async function resolveParams(page, base, wanted) {
  const values = {};
  for (const name of wanted) {
    const p = MANIFEST.params[name];
    const re = new RegExp(p.match);
    await page.goto(`${base}${p.from}`, { waitUntil: "domcontentloaded" });
    const hrefs = await page.$$eval("a[href]", (as) => as.map((a) => new URL(a.href, location.href).pathname));
    const found = [...new Set(hrefs.map((h) => h.match(re)?.[1]).filter(Boolean))];
    values[name] = found.includes(p.prefer) ? p.prefer : found[0];
  }
  return values;
}

function plan(args, values) {
  const pages = [];
  const skipped = [];
  for (const r of MANIFEST.routes) {
    if (args.only.length && !args.only.some((o) => r.pattern.includes(o))) continue;
    if (r.skip) {
      skipped.push({ pattern: r.pattern, why: r.skip });
      continue;
    }
    let path = r.pattern;
    let missing = null;
    for (const [ph, resolver] of Object.entries(r.params || {})) {
      const v = values[resolver];
      if (!v) missing = `no ${resolver} found on ${MANIFEST.params[resolver].from}`;
      else path = path.replace(`{${ph}}`, encodeURIComponent(v));
    }
    if (missing) {
      skipped.push({ pattern: r.pattern, why: missing });
      continue;
    }
    pages.push({ pattern: r.pattern, path, slug: pageSlug(r.pattern), public: !!r.public, states: r.states || [] });
  }
  return { pages, skipped };
}

// ---------------------------------------------------------------- capture

async function newContext(browser, vp, theme, target, storageState) {
  const ctx = await browser.newContext({
    ...VIEWPORTS[vp],
    locale: LOCALE,
    colorScheme: theme === "light" ? "light" : "dark",
    reducedMotion: "reduce",
    storageState,
  });
  await ctx.clock.setFixedTime(RUN_CLOCK);
  const host = new URL(target.base).hostname;
  await ctx.addCookies([
    { name: "tix_theme", value: theme, domain: host, path: "/" },
    { name: "tix_advanced", value: "1", domain: host, path: "/" },
  ]);
  await ctx.addInitScript((css) => {
    const add = () => {
      const s = document.createElement("style");
      s.dataset.shotQuiet = "";
      s.textContent = css;
      (document.head || document.documentElement).appendChild(s);
    };
    if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", add);
    else add();
  }, QUIET_CSS);
  return ctx;
}

async function captureViewport(browser, args, target, storageState, vp, theme, runDir, plans, stats) {
  const dirName = columnOf(vp, theme);
  const shots = [];
  const seen = new Set();
  const globalsDone = new Set();
  const host = new URL(target.base).hostname;
  const layout = (pg, popup) => (f) => {
    const where = `${dirName} ${pg.path}${popup ? ` [${popup}]` : ""}`;
    const line = `${where}: ${f.kind}${f.word ? ` "${f.word}"` : ""} in ${f.el} "${f.text}"`;
    const sig = `${dirName}|${pg.pattern}|${f.kind}|${f.el}|${f.text}`;
    if (stats.layoutSeen.has(sig)) return;
    stats.layoutSeen.add(sig);
    const k = knownFor(dirName, pg.pattern, f);
    if (k) {
      k.hits++;
      stats.known.push(line);
    } else stats.layout.push(line);
  };
  const record = (pg, state, popup, file) => {
    shots.push({ page: pg.pattern, slug: pg.slug, state, popup, viewport: dirName, file: relative(runDir, file) });
    stats.images++;
    if (popup) stats.popups++;
  };

  for (const pg of plans.pages) {
    const ctx = await newContext(browser, vp, theme, target, pg.public ? undefined : storageState);
    const page = await ctx.newPage();
    try {
      const variants = [{ name: "", cookies: {} }, ...pg.states];
      for (const st of variants) {
        const cookies = Object.entries(st.cookies || {}).map(([name, value]) => ({ name, value, domain: host, path: "/" }));
        if (cookies.length) await ctx.addCookies(cookies);
        const res = await page.goto(`${target.base}${pg.path}${st.query || ""}`, { waitUntil: "domcontentloaded" });
        if (!pg.public && new URL(page.url()).pathname === "/login") throw new Error("session lost: landed on /login");
        if (res && res.status() >= 400) stats.problems.push(`${dirName} ${pg.path}: HTTP ${res.status()}`);
        await settle(page, { navigated: true });
        if (st.name && !(await applyState(page, st))) {
          stats.problems.push(`${dirName} ${pg.pattern}: state ${st.name} could not be reached`);
          for (const name of Object.keys(st.cookies || {})) await ctx.clearCookies({ name });
          continue;
        }
        const base = join(runDir, dirName, pg.slug + (st.name ? `--${st.name}` : ""));
        await shoot(page, `${base}.png`, layout(pg, st.name));
        const bar = await page.evaluate(toolbarHeights);
        if (bar) stats.toolbar.push(`${dirName} ${pg.path}${st.name ? ` [${st.name}]` : ""}: toolbar ${bar.bar}px, chips ${bar.chips}px, heading to list ${bar.above}px, tasks start ${bar.top}px, pager ${bar.pager}px, window ${bar.vh}px`);
        record(pg, st.name, "", `${base}.png`);
        if (!pg.public) await capturePopups(page, args, pg, st, base, seen, record, stats, dirName, layout);
        if (!pg.public && !st.name) {
          for (const g of MANIFEST.global) {
            if (globalsDone.has(g.name)) continue;
            await page.evaluate(resetPopups);
            if (await applyState(page, g)) {
              const f = `${base}--${g.name}.png`;
              await shoot(page, f, layout(pg, g.name));
              record(pg, st.name, g.name, f);
              globalsDone.add(g.name);
            }
            await page.keyboard.press("Escape").catch(() => {});
            await page.evaluate(resetPopups);
          }
        }
        for (const name of Object.keys(st.cookies || {})) await ctx.clearCookies({ name });
      }
      stats.pages.add(pg.pattern);
    } catch (err) {
      stats.problems.push(`${dirName} ${pg.pattern}: ${err.message.split("\n")[0]}`);
    } finally {
      await ctx.close();
    }
    out(`  ${dirName} ${pg.path}`);
  }
  for (const g of MANIFEST.global) if (!globalsDone.has(g.name)) stats.problems.push(`${dirName}: ${g.name} never opened`);
  return shots;
}

async function capturePopups(page, args, pg, st, base, seen, record, stats, dirName, layout) {
  const found = await page.evaluate(discover);
  const where = new URL(page.url()).pathname;
  const perRow = new Set();
  const names = new Set();
  let taken = 0;
  for (const c of found) {
    const sig = c.row ? c.family.replace(/#.*/, "") : `${c.kind}\u0000${c.text}`;
    if (seen.has(sig)) continue;
    if (perRow.has(c.family)) continue;
    if (taken >= args.maxPopups) {
      stats.capped++;
      continue;
    }
    await page.evaluate(resetPopups);
    let opened = false;
    try {
      opened = await openPopup(page, c);
    } catch {
      opened = false;
    }
    if (!opened) {
      perRow.add(c.family);
      continue;
    }
    seen.add(sig);
    perRow.add(c.family);
    await settle(page);
    const stem = slug(c.type === "details" ? `${c.kind.replace(/^details-/, "")}-${c.name}` : c.kind, 70);
    let name = stem;
    for (let i = 2; names.has(name); i++) name = `${stem}-${i}`;
    names.add(name);
    const f = `${base}--${name}.png`;
    await shoot(page, f, layout(pg, name));
    record(pg, st.name, c.type === "details" ? `${c.kind}: ${c.name}` : c.kind, f);
    taken++;
    if (new URL(page.url()).pathname !== where) {
      stats.problems.push(`${dirName} ${pg.pattern}: opening ${c.kind} navigated away`);
      return;
    }
  }
  await page.evaluate(resetPopups);
}

// The filter toolbar's own height, its chips row's, and the distance from the
// page heading to the first row, which is what the toolbar was measured by.
function toolbarHeights() {
  const bar = document.querySelector("[data-filter-toolbar]");
  if (!bar) return null;
  const chips = document.getElementById("tasks-chips");
  const list = document.getElementById("tasks-listing");
  const head = document.querySelector(".pagehead");
  const h = (el) => Math.round(el ? el.getBoundingClientRect().height : 0);
  // How far below the top of the content column the tasks begin: the board
  // or the lanes as a whole, or the first row of the list. -1 when none.
  const main = document.querySelector("main.wrap");
  const row = document.querySelector("#tasks-listing [data-shortcut-row]");
  const frame = row && (row.closest(".board, .lanes") || row);
  const pager = document.querySelector("#tasks-listing > nav.pager");
  return {
    pager: h(pager),
    bar: h(bar),
    chips: h(chips),
    above: list && head ? Math.round(list.getBoundingClientRect().top - head.getBoundingClientRect().bottom) : 0,
    top: main && frame ? Math.round(frame.getBoundingClientRect().top - main.getBoundingClientRect().top) : -1,
    vh: window.innerHeight,
  };
}

// ---------------------------------------------------------------- report

function esc(s) {
  return String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
}

function writeIndex(runDir, shots, viewports, summary) {
  const byPage = new Map();
  for (const s of shots) {
    if (!byPage.has(s.page)) byPage.set(s.page, new Map());
    const key = `${s.state}\u0000${s.popup}`;
    const rows = byPage.get(s.page);
    if (!rows.has(key)) rows.set(key, { state: s.state, popup: s.popup, cells: {} });
    rows.get(key).cells[s.viewport] = s.file;
  }
  const head = viewports.map((v) => `<th>${esc(v)}</th>`).join("");
  const sections = [...byPage]
    .map(([page, rows]) => {
      const trs = [...rows.values()]
        .map((r) => {
          const what = [r.state && `state: ${r.state}`, r.popup || (r.state ? "" : "page")].filter(Boolean).join(" / ");
          const tds = viewports
            .map((v) =>
              r.cells[v]
                ? `<td><a href="${esc(r.cells[v])}"><img loading="lazy" src="${esc(r.cells[v])}" alt="${esc(`${page} ${what} ${v}`)}"></a></td>`
                : `<td class="none">deduped or n/a</td>`,
            )
            .join("");
          return `<tr><th scope="row">${esc(what)}</th>${tds}</tr>`;
        })
        .join("\n");
      return `<section id="${esc(pageSlug(page))}"><h2>${esc(page)}</h2>
<table><thead><tr><th></th>${head}</tr></thead><tbody>
${trs}
</tbody></table></section>`;
    })
    .join("\n");
  const toc = [...byPage.keys()].map((p) => `<a href="#${esc(pageSlug(p))}">${esc(p)}</a>`).join(" ");
  const html = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>tix screenshots</title>
<style>
:root{color-scheme:light dark;--bg:#fff;--fg:#1b1b1f;--muted:#666;--line:#ddd}
@media (prefers-color-scheme:dark){:root{--bg:#141418;--fg:#e8e8ec;--muted:#999;--line:#333}}
body{margin:0 16px 48px;background:var(--bg);color:var(--fg);font:14px/1.4 system-ui,sans-serif}
h1{font-size:20px}h2{font-size:16px;margin:32px 0 8px;font-family:ui-monospace,monospace}
nav{display:flex;flex-wrap:wrap;gap:4px 12px;font-family:ui-monospace,monospace;font-size:12px}
table{border-collapse:collapse}th,td{border-top:1px solid var(--line);padding:6px;vertical-align:top;text-align:left}
th[scope=row]{font-weight:500;max-width:220px;word-break:break-word}
td img{display:block;width:180px;max-height:320px;object-fit:cover;object-position:top;border:1px solid var(--line)}
td.none{color:var(--muted);font-size:12px;width:180px}
p.meta{color:var(--muted)}
</style></head><body>
<h1>tix screenshots</h1>
<p class="meta">${esc(summary)}</p>
<nav>${toc}</nav>
${sections}
</body></html>
`;
  const file = join(runDir, "index.html");
  writeFileSync(file, html);
  return file;
}

// ---------------------------------------------------------------- main

async function main() {
  const args = parseArgs(process.argv.slice(2));
  LOCALE = args.locale;
  const started = Date.now();
  let target;
  if (args.url) {
    const email = process.env.TIX_SHOT_EMAIL;
    const password = process.env.TIX_SHOT_PASSWORD;
    if (!email || !password) throw new Error("--url needs TIX_SHOT_EMAIL and TIX_SHOT_PASSWORD in the environment");
    target = { base: args.url, email, password, totp: process.env.TIX_SHOT_TOTP, local: false };
  } else {
    target = await startLocal(resolve(args.tix), args.hostile);
  }

  // Playwright's own signal handlers exit the process after closing the
  // browser, which would leave the server running; ours close everything.
  const browser = await chromium.launch({
    headless: !args.headed,
    channel: "chromium",
    handleSIGINT: false,
    handleSIGTERM: false,
    handleSIGHUP: false,
  });
  cleanups.push(() => browser.close());

  const login = await browser.newContext({ viewport: { width: 1920, height: 1080 }, locale: LOCALE });
  const lp = await login.newPage();
  await signIn(lp, target);
  const wanted = new Set();
  for (const r of MANIFEST.routes) for (const v of Object.values(r.params || {})) wanted.add(v);
  let seeded = "";
  if (target.local) {
    const pre = await resolveParams(lp, target.base, ["task"]);
    await addFixtures(lp, target.base, pre.task);
    if (args.hostile) {
      await addHostileFixtures(lp, target.base, pre.task);
      seeded = pre.task;
    }
  }
  const values = await resolveParams(lp, target.base, [...wanted]);
  // The hostile fixtures add tasks ahead of the one they decorated, so the
  // listing's first task is no longer it. Capture the task that carries the
  // long body, the comments and the subtask chain.
  if (seeded) values.task = seeded;
  const storageState = await login.storageState();
  await login.close();

  const plans = plan(args, values);
  const stamp = new Date().toISOString().replace(/[:.]/g, "-").replace(/-\d+Z$/, "Z");
  const runDir = resolve(args.out, stamp);
  mkdirSync(runDir, { recursive: true });
  out(`capturing ${plans.pages.length} pages into ${runDir}`);

  const themes = THEME_SETS[args.theme];
  const stats = { pages: new Set(), images: 0, popups: 0, capped: 0, problems: [], layout: [], known: [], layoutSeen: new Set(), toolbar: [] };
  const combos = themes.flatMap((theme) => args.viewports.map((vp) => ({ theme, vp })));
  const columns = combos.map(({ theme, vp }) => columnOf(vp, theme));
  const results = new Array(combos.length);
  let next = 0;
  const worker = async () => {
    while (next < combos.length) {
      const i = next++;
      results[i] = await captureViewport(browser, args, target, storageState, combos[i].vp, combos[i].theme, runDir, plans, stats);
    }
  };
  await Promise.all(Array.from({ length: Math.min(args.jobs, combos.length) }, worker));
  const shots = results.flat();
  const stale = KNOWN.filter(
    (k) =>
      !k.hits &&
      stats.pages.has(k.page) &&
      !(k.popup && args.maxPopups === 0) &&
      !k.varies &&
      (!k.viewport || columns.some((c) => c === k.viewport || c.startsWith(`${k.viewport}-`))),
  );

  const secs = Math.round((Date.now() - started) / 1000);
  const summary =
    `${stats.pages.size} pages, ${stats.popups} popup shots, ${stats.images} images across ${columns.join(", ")}` +
    ` in ${secs}s` +
    (stats.capped ? `; ${stats.capped} popups over --max-popups not captured` : "");
  const index = writeIndex(runDir, shots, columns, summary);
  writeFileSync(
    join(runDir, "report.json"),
    JSON.stringify({ summary, skipped: plans.skipped, problems: stats.problems, layout: stats.layout, known: stats.known, stale, shots }, null, 2) + "\n",
  );
  out(summary);
  if (plans.skipped.length) {
    out(`not captured:`);
    for (const s of plans.skipped) out(`  ${s.pattern}: ${s.why}`);
  }
  if (stats.problems.length) {
    out(`problems:`);
    for (const p of stats.problems) out(`  ${p}`);
    if (args.strict && stats.problems.some((p) => / HTTP \d{3}$/.test(p))) process.exitCode = 1;
  }
  if (stats.toolbar.length) {
    out(`filter toolbar:`);
    for (const l of stats.toolbar) out(`  ${l}`);
  }
  if (stats.known.length) out(`known: ${stats.known.length} findings listed in known.json, not failing the run`);
  if (stale.length) {
    out(`stale: ${stale.length} known.json entries matched nothing, so the finding is gone; delete them:`);
    for (const k of stale) out(`  ${JSON.stringify({ page: k.page, kind: k.kind, el: k.el, viewport: k.viewport })}`);
    if (args.strict) process.exitCode = 1;
  }
  if (stats.layout.length) {
    out(`layout: ${stats.layout.length} findings`);
    for (const l of stats.layout) out(`  ${l}`);
    if (args.strict) process.exitCode = 1;
  } else out("layout: no control on two lines, no word split, every row and card in shape, nothing spilling, every time readable");
  out(`\ncontact sheet: ${index}`);
}

try {
  await main();
} catch (err) {
  say(`screenshots: ${err.message}`);
  process.exitCode = 1;
} finally {
  await cleanup();
}
