package output

import (
	"encoding/json"
	"html/template"
	"io"
	"time"

	"github.com/kaiser-chris/pdx-translation-skill/internal/check"
	"github.com/kaiser-chris/pdx-translation-skill/internal/state"
)

// ValidateHTML writes a validation as a self-contained HTML report that can
// be filtered in the browser.
func ValidateHTML(w io.Writer, result *check.Result, title string) error {
	statuses := map[string]map[string]int{}
	for language, counts := range result.Statuses {
		statuses[language] = map[string]int{}
		for status, count := range counts {
			statuses[language][string(status)] = count
		}
	}

	order := make([]string, len(state.All))
	for i, status := range state.All {
		order[i] = string(status)
	}

	issues := result.Issues
	if issues == nil {
		issues = []check.Issue{}
	}

	data, err := json.Marshal(map[string]any{
		"title":       title,
		"generated":   time.Now().Format("2006-01-02 15:04"),
		"languages":   result.Languages,
		"keys":        result.Keys,
		"statuses":    statuses,
		"statusOrder": order,
		"checks":      check.Checks,
		"issues":      issues,
	})
	if err != nil {
		return err
	}

	return reportTemplate.Execute(w, map[string]any{
		"Title": title,
		"Data":  template.JS(data),
	})
}

var reportTemplate = template.Must(template.New("report").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
:root {
  --bg: #f7f7f5; --panel: #ffffff; --text: #1d1d1b; --muted: #6b6b66; --line: #e3e2dd;
  --error: #c4352b; --warning: #b7791f; --info: #4a6fa5; --ok: #3f8f5a; --accent: #5b4bb7;
  --mark-del: #fbe2df; --mark-add: #e1f1e6;
}
@media (prefers-color-scheme: dark) {
  :root {
    --bg: #161615; --panel: #1f1f1d; --text: #ecebe6; --muted: #9a998f; --line: #34332f;
    --error: #ef6b5f; --warning: #e0a548; --info: #7fa2d6; --ok: #6cc08a; --accent: #a093f0;
    --mark-del: #4a2724; --mark-add: #22392a;
  }
}
* { box-sizing: border-box; }
body { margin: 0; font: 14px/1.5 system-ui, -apple-system, "Segoe UI", sans-serif; background: var(--bg); color: var(--text); }
header { padding: 24px 32px 8px; }
h1 { margin: 0 0 4px; font-size: 22px; font-weight: 650; }
.sub { color: var(--muted); }
main { padding: 8px 32px 48px; max-width: 1500px; }
.cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 12px; margin: 16px 0; }
.card { background: var(--panel); border: 1px solid var(--line); border-radius: 10px; padding: 14px 16px; }
.card .n { font-size: 26px; font-weight: 650; font-variant-numeric: tabular-nums; }
.card .l { color: var(--muted); font-size: 12px; text-transform: uppercase; letter-spacing: .04em; }
.card.error .n { color: var(--error); } .card.warning .n { color: var(--warning); } .card.info .n { color: var(--info); }
section { background: var(--panel); border: 1px solid var(--line); border-radius: 10px; padding: 16px 20px; margin: 16px 0; }
h2 { font-size: 15px; margin: 0 0 12px; }
.bar { display: flex; height: 14px; border-radius: 4px; overflow: hidden; background: var(--line); margin: 6px 0 4px; }
.bar span { display: block; height: 100%; }
.legend { display: flex; flex-wrap: wrap; gap: 4px 14px; font-size: 12px; color: var(--muted); }
.legend i { display: inline-block; width: 9px; height: 9px; border-radius: 2px; margin-right: 5px; vertical-align: baseline; }
.lang { margin-bottom: 14px; } .lang b { font-weight: 600; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 7px 8px; border-bottom: 1px solid var(--line); vertical-align: top; }
th { font-size: 12px; color: var(--muted); font-weight: 600; text-transform: uppercase; letter-spacing: .04em; }
td.num { text-align: right; font-variant-numeric: tabular-nums; }
.checks td:first-child { white-space: nowrap; }
.checks tr { cursor: pointer; } .checks tr:hover td { background: color-mix(in srgb, var(--accent) 8%, transparent); }
.filters { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }
select, input { font: inherit; padding: 6px 10px; border-radius: 7px; border: 1px solid var(--line); background: var(--bg); color: var(--text); }
input[type=search] { flex: 1; min-width: 220px; }
.sev { display: inline-block; font-size: 11px; font-weight: 650; text-transform: uppercase; padding: 1px 7px; border-radius: 10px; color: #fff; }
.sev.error { background: var(--error); } .sev.warning { background: var(--warning); } .sev.info { background: var(--info); }
.key { font-family: ui-monospace, Consolas, monospace; font-size: 12.5px; word-break: break-all; }
.file { color: var(--muted); font-size: 12px; word-break: break-all; }
.texts { margin-top: 6px; display: grid; grid-template-columns: 34px 1fr; gap: 2px 8px; font-size: 13px; }
.texts .t { color: var(--muted); font-size: 11px; text-transform: uppercase; padding-top: 2px; }
.texts .v { white-space: pre-wrap; word-break: break-word; }
.tok { font-family: ui-monospace, Consolas, monospace; font-size: 12px; padding: 0 2px; border-radius: 3px; background: color-mix(in srgb, var(--accent) 14%, transparent); }
.more { margin-top: 12px; }
button { font: inherit; padding: 6px 14px; border-radius: 7px; border: 1px solid var(--line); background: var(--bg); color: var(--text); cursor: pointer; }
.empty { color: var(--muted); padding: 16px 0; }
</style>
</head>
<body>
<header>
  <h1 id="title"></h1>
  <div class="sub" id="sub"></div>
</header>
<main>
  <div class="cards" id="cards"></div>
  <section><h2>Translation status</h2><div id="statuses"></div></section>
  <section><h2>Checks</h2><table class="checks"><thead><tr><th>Check</th><th>What it means</th><th class="num">Errors</th><th class="num">Warnings</th><th class="num">Info</th></tr></thead><tbody id="checks"></tbody></table></section>
  <section>
    <h2>Issues</h2>
    <div class="filters">
      <select id="f-lang"><option value="">All languages</option></select>
      <select id="f-sev"><option value="1">Warnings and errors</option><option value="2">Errors only</option><option value="0">Everything</option></select>
      <select id="f-check"><option value="">All checks</option></select>
      <input type="search" id="f-text" placeholder="Search key, file, message or text">
    </div>
    <table><thead><tr><th style="width:90px">Severity</th><th style="width:110px">Check</th><th>Key and issue</th><th style="width:30%">File</th></tr></thead><tbody id="issues"></tbody></table>
    <div class="empty" id="empty" hidden>No issues match.</div>
    <div class="more"><button id="more" hidden>Show more</button> <span class="sub" id="count"></span></div>
  </section>
</main>
<script>
const data = {{.Data}};
const sevRank = { info: 0, warning: 1, error: 2 };
const statusColors = {
  "missing": "var(--error)", "untranslated": "#d9822b", "stale": "var(--warning)", "legacy-mt": "#9b8bd0",
  "machine": "var(--info)", "edited": "#4fa3a5", "human": "var(--ok)", "no-text": "var(--line)"
};
const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
const tokens = (s) => esc(s).replace(/(\$[^$\s&]+\$|@[A-Za-z0-9_\-]+!|#![^\s]?|#[A-Za-z][^\s#]*|\\n)/g, '<span class="tok">$1</span>');

$("title").textContent = data.title;
document.title = data.title;
$("sub").textContent = data.languages.join(", ") + " · " + data.keys + " keys · generated " + data.generated;

const count = (sev) => data.issues.filter((i) => i.severity === sev).length;
$("cards").innerHTML = [
  ["Keys", data.keys, ""], ["Errors", count("error"), "error"], ["Warnings", count("warning"), "warning"], ["Info", count("info"), "info"]
].map(([l, n, c]) => '<div class="card ' + c + '"><div class="n">' + n + '</div><div class="l">' + l + "</div></div>").join("");

const langs = Object.keys(data.statuses).sort();
$("statuses").innerHTML = langs.length ? langs.map((lang) => {
  const counts = data.statuses[lang];
  const total = Object.values(counts).reduce((a, b) => a + b, 0) || 1;
  const parts = data.statusOrder.filter((s) => counts[s]);
  return '<div class="lang"><b>' + esc(lang) + '</b><div class="bar">' +
    parts.map((s) => '<span title="' + s + ": " + counts[s] + '" style="width:' + (100 * counts[s] / total) + "%;background:" + statusColors[s] + '"></span>').join("") +
    '</div><div class="legend">' + parts.map((s) => '<span><i style="background:' + statusColors[s] + '"></i>' + s + " " + counts[s] + "</span>").join("") + "</div></div>";
}).join("") : '<div class="empty">Only the base language was checked.</div>';

const byCheck = {};
for (const i of data.issues) { (byCheck[i.check] ??= { error: 0, warning: 0, info: 0 })[i.severity]++; }
$("checks").innerHTML = Object.keys(byCheck).sort((a, b) => (byCheck[b].error - byCheck[a].error) || (byCheck[b].warning - byCheck[a].warning)).map((c) =>
  '<tr data-check="' + esc(c) + '"><td><b>' + esc(c) + "</b></td><td>" + esc(data.checks[c] || "") + '</td><td class="num">' + (byCheck[c].error || "") +
  '</td><td class="num">' + (byCheck[c].warning || "") + '</td><td class="num">' + (byCheck[c].info || "") + "</td></tr>").join("") ||
  '<tr><td colspan="5" class="empty">No issues.</td></tr>';
for (const row of document.querySelectorAll(".checks tr[data-check]")) {
  row.addEventListener("click", () => {
    $("f-check").value = row.dataset.check;
    if (!byCheck[row.dataset.check].error && !byCheck[row.dataset.check].warning) $("f-sev").value = "0";
    render(true);
    $("issues").scrollIntoView({ behavior: "smooth" });
  });
}

for (const l of data.languages) $("f-lang").insertAdjacentHTML("beforeend", '<option value="' + esc(l) + '">' + esc(l) + "</option>");
for (const c of Object.keys(byCheck).sort()) $("f-check").insertAdjacentHTML("beforeend", '<option value="' + esc(c) + '">' + esc(c) + "</option>");

const page = 300;
let shown = page;
function render(reset) {
  if (reset) shown = page;
  const lang = $("f-lang").value, sev = +$("f-sev").value, chk = $("f-check").value, text = $("f-text").value.toLowerCase();
  const rows = data.issues.filter((i) =>
    sevRank[i.severity] >= sev && (!lang || i.language === lang) && (!chk || i.check === chk) &&
    (!text || [i.key, i.file, i.message, i.source, i.target].some((v) => (v || "").toLowerCase().includes(text))));
  $("issues").innerHTML = rows.slice(0, shown).map((i) =>
    '<tr><td><span class="sev ' + i.severity + '">' + i.severity + "</span></td><td>" + esc(i.check) + "</td><td>" +
    (i.key ? '<div class="key">' + esc(i.key) + "</div>" : "") + "<div>" + esc(i.message) + "</div>" +
    (i.source || i.target ? '<div class="texts">' + (i.source ? '<span class="t">src</span><span class="v">' + tokens(i.source) + "</span>" : "") +
      (i.target ? '<span class="t">' + esc(i.language.slice(0, 3)) + '</span><span class="v">' + tokens(i.target) + "</span>" : "") + "</div>" : "") +
    '</td><td class="file">' + esc(i.language) + "/" + esc(i.file || "") + (i.line ? ":" + i.line : "") + "</td></tr>").join("");
  $("empty").hidden = rows.length > 0;
  $("more").hidden = rows.length <= shown;
  $("count").textContent = rows.length ? "Showing " + Math.min(shown, rows.length) + " of " + rows.length : "";
}
for (const id of ["f-lang", "f-sev", "f-check"]) $(id).addEventListener("change", () => render(true));
$("f-text").addEventListener("input", () => render(true));
$("more").addEventListener("click", () => { shown += page; render(false); });
render(true);
</script>
</body>
</html>
`))
