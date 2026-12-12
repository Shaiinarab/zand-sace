import fs from "node:fs";
import path from "node:path";

// Checker (2026-12-09): content inventory, manifest integrity, Pages workflow and
// the Go build architecture. The stack decision is settled — Go owns the site —
// so the Next.js route assertions that used to live here are gone; keeping them
// would have pinned a tree nothing builds.

const root = process.cwd();
const groups = [
  "00-governance",
  "01-orientation",
  "02-workshops",
  "03-podcast",
  "04-alumni-mentoring",
  "05-operations",
  "06-research",
  "07-roadmap",
  "08-communities",
];
// `vendor/` and `dist/` are build inputs/outputs, not authored content: counting
// them made the manifest check fail the moment anyone ran `go mod vendor` or an
// export, which trains people to stop running the check.
const ignored = new Set([".git", "node_modules", ".next", "out", ".vercel", "vendor", "dist"]);
const ignoredPaths = ["web/static/js/"]; // compiled from web/static/ts by npm run build:assets
const failures = [];
const docs = [];

// *.tsbuildinfo is a local build artefact (already gitignored). Counting it made
// the manifest check fail right after any typecheck run, for a file nobody ships.
function isIgnored(name) {
  return ignored.has(name) || name.endsWith(".tsbuildinfo");
}

function listFiles(directory, prefix = "") {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    if (isIgnored(entry.name)) return [];
    const relative = path.posix.join(prefix, entry.name);
    if (ignoredPaths.some((p) => relative.startsWith(p))) return [];
    const absolute = path.join(directory, entry.name);
    return entry.isDirectory() ? listFiles(absolute, relative) : [relative];
  });
}

// 1. Content inventory — shared by both stacks.
for (const group of groups) {
  const dir = path.join(root, group);
  if (!fs.existsSync(dir)) {
    failures.push(`missing group directory: ${group}`);
    continue;
  }
  const files = fs.readdirSync(dir).filter((file) => file.endsWith(".md")).sort();
  if (files.length === 0) failures.push(`no markdown in ${group}`);
  for (const file of files) {
    const rel = path.posix.join(group, file);
    const content = fs.readFileSync(path.join(root, rel), "utf8");
    if (!/^#\s+\S/m.test(content)) failures.push(`missing top-level heading: ${rel}`);
    if (content.trim().length < 80) failures.push(`suspiciously short document: ${rel}`);
    docs.push(rel);
  }
}

// 2. Upstream: every declared learning-path syllabus exists.
const expectedPaths = [
  "path-software-engineering.md",
  "path-game-development.md",
  "path-iot-embedded.md",
  "path-robotics.md",
  "path-cybersecurity.md",
  "path-ctf.md",
  "path-networking.md",
];
for (const file of expectedPaths) {
  if (!fs.existsSync(path.join(root, "02-workshops", file))) {
    failures.push(`missing learning path: ${file}`);
  }
}

// 3. Roadmap gates (local invariant).
const roadmap = fs.readFileSync(path.join(root, "00-governance/90-day-roadmap.md"), "utf8");
// Upstream rewrote the 90-day roadmap as a stage document: the gates are now
// "دروازه عبور" lines, not table rows. Count either shape so the check survives
// both the local v2 and the upstream form.
const gates = roadmap
  .split(/\r?\n/)
  .filter((line) => line.includes("دروازه عبور") || (
    line.trim().startsWith("|") &&
    !/^\|\s*:?-{2,}/.test(line.trim()) &&
    !line.includes("|بازه|")
  ))
  .length;
if (gates < 5) failures.push(`expected at least 5 roadmap gates, found ${gates}`);

// 4. Manifest matches the real (merged) tree.
const manifest = JSON.parse(fs.readFileSync(path.join(root, "manifest.json"), "utf8"));
const actualFiles = listFiles(root).filter((file) => file !== "manifest.json").sort();
const listedFiles = [...manifest.files].sort();
const missingFromManifest = actualFiles.filter((file) => !listedFiles.includes(file));
const missingFromRepository = listedFiles.filter((file) => !actualFiles.includes(file));
if (manifest.file_count_excluding_manifest !== actualFiles.length) {
  failures.push(`manifest file count is ${manifest.file_count_excluding_manifest}; actual count is ${actualFiles.length}`);
}
if (listedFiles.length !== actualFiles.length || missingFromManifest.length || missingFromRepository.length) {
  failures.push("manifest file list does not match the repository tree");
  for (const file of missingFromManifest) failures.push(`not listed in manifest: ${file}`);
  for (const file of missingFromRepository) failures.push(`manifest entry missing from repository: ${file}`);
}
if (new Set(listedFiles).size !== listedFiles.length) failures.push("manifest contains duplicate file paths");

// learning_paths semantics (added 2026-12-12): the count is hub `path-*.md`
// syllabi PLUS independent projects that have no hub syllabus (they are still
// learning paths, just hosted standalone). History: at 6d7c104 it went 22->24
// when path-ai.md and path-cloud.md were added (12->14 syllabi), which is how
// the old "24 vs 14 files" confusion arose. Assert the breakdown so the field
// can never silently drift from both lists again.
{
  const syllabi = listedFiles.filter((f) => /^02-workshops\/path-[^/]+\.md$/.test(f)).length;
  const independent = Array.isArray(manifest.independent_projects) ? manifest.independent_projects.length : 0;
  const overlapSlugs = ["sace-course-technical-english", "sace-roadmap-ctf", "sace-roadmap-networking"];
  const overlapped = overlapSlugs.filter((slug) =>
    (manifest.independent_projects ?? []).some((u) => String(u).endsWith(`/${slug}`))
  ).length;
  const expectedBreakdown = { hub_syllabi: syllabi, independent_only: independent - overlapped };
  const declared = manifest.learning_paths_breakdown;
  if (!declared || declared.hub_syllabi !== syllabi || declared.independent_only !== independent - overlapped) {
    failures.push(`learning_paths_breakdown mismatch: declared ${JSON.stringify(declared ?? null)}; computed ${JSON.stringify(expectedBreakdown)}`);
  }
  if (manifest.learning_paths !== syllabi + (independent - overlapped)) {
    failures.push(`learning_paths is ${manifest.learning_paths}; expected ${syllabi} + ${independent - overlapped} = ${syllabi + (independent - overlapped)}`);
  }
}

// 5. Authored inputs that must never disappear with a refactor.
const requiredFiles = [
  "02-workshops/workshop-03-last-drops.md",
  ".github/workflows/pages.yml",
  "public/Zand-CE-Creative-Playbook.pdf",
];
for (const file of requiredFiles) {
  if (!fs.existsSync(path.join(root, file))) failures.push(`missing required file: ${file}`);
}

// 6. Build architecture: Go owns the site (decided 2026-12-09), so the Go files
// are the contract. Route coverage is asserted by internal/site/export_test.go,
// which walks the same Paths table the exporter does — not by a list here that
// nobody remembers to update (it had drifted to four impossible paths).
const pkg = JSON.parse(fs.readFileSync(path.join(root, "package.json"), "utf8"));
if (!pkg.scripts.build.includes("go run ./cmd/export")) failures.push("Build script must use the Go static exporter");
for (const file of [
  "go.mod",
  "go.sum",
  "cmd/export/main.go",
  "internal/site/site.go",
  "internal/site/export_test.go",
  "api/search.go",
  "web/static/ts/app.ts",
  "web/static/site.css",
]) {
  if (!fs.existsSync(path.join(root, file))) failures.push(`missing Go build file: ${file}`);
}
// The Next.js tree is no longer built by anything. If it is still present, say so
// loudly rather than letting it drift into looking load-bearing.
if (fs.existsSync(path.join(root, "app"))) {
  console.log("note: app/ (Next.js v2) still present but not built — candidate for archiving");
}

// 7. Pages workflow permissions (local invariant).
const workflow = fs.readFileSync(path.join(root, ".github/workflows/pages.yml"), "utf8");
for (const permission of ["pages: write", "id-token: write"]) {
  if (!workflow.includes(permission)) failures.push(`Pages workflow missing permission: ${permission}`);
}

const playbook = path.join(root, "public/Zand-CE-Creative-Playbook.pdf");
const playbookBytes = fs.existsSync(playbook) ? fs.statSync(playbook).size : 0;

console.log(`documents: ${docs.length}`);
console.log(`learning paths checked: ${expectedPaths.length}`);
console.log(`roadmap gates: ${gates}`);
console.log(`manifest files: ${manifest.file_count_excluding_manifest}`);
console.log(`playbook: ${playbookBytes} bytes`);
console.log("stack: Go (exporter + search handler), htmx 4 + TypeScript 7 client");

if (failures.length > 0) {
  console.error("\nFAIL");
  for (const failure of failures) console.error(`- ${failure}`);
  process.exit(1);
}

console.log("\nPASS: content, manifest, workflow and the Go build stack are consistent");
