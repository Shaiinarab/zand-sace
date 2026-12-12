package site

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type Path struct {
	Code, Slug, Category, Title, Description, Level, Status, Source, Href string
	External bool
}

var Paths = []Path{
	{"AI", "everyday-ai", "AI & INTELLIGENCE", "کارگاه صفر · آزمایشگاه هوش مصنوعی", "هوش مصنوعی کاربردی روزمره، آفرینش دیجیتال، توسعه Agent و پژوهش؛ نقطه ورود بی‌فشار برای تازه‌واردها با هسته مشترک و مسیرهای تخصصی.", "از صفر شروع می‌شود؛ ماژولار", "پروژه مستقل", "Everyday AI", "https://shaiinarab.github.io/sace-roadmap-everyday-ai/index.html", true},
	{"OPS", "special-ops-roadmap", "DEVOPS & OPERATIONS", "Special Ops · عملیات ویژه", "DevOps و CI/CD، کانتینر، SRE و مشاهده‌پذیری، MLOps، LLMOps، AIOps و AgentOps؛ هر مرحله یک خروجی اجراشده در لاب.", "میانی تا پیشرفته؛ ورود امن از مرحله صفر", "پروژه مستقل", "Special Ops Roadmap", "https://shaiinarab.github.io/sace-roadmap-special-ops/", true},
	{"WEB3", "web3-roadmap", "BLOCKCHAIN & DEFI", "Web3 & DeFi · زیرساخت و پروتکل", "قرارداد هوشمند، سازوکارهای DeFi، تحلیل آن‌چین و امنیت؛ بدون فعالیت مالی واقعی.", "میانی؛ ماژولار", "پروژه مستقل", "Web3 Roadmap", "https://shaiinarab.github.io/sace-roadmap-web3/", true},
	{"QUANT", "quant-roadmap", "QUANTITATIVE FINANCE", "Quantitative Finance · مالی کمی", "آمار، داده مالی، اقتصادسنجی، مدیریت ریسک و اعتبارسنجی پژوهش.", "پیشرفته؛ آمار و داده لازم است", "پروژه مستقل", "Quant Roadmap", "https://shaiinarab.github.io/sace-roadmap-quant/", true},
	{"FIN", "fintech-roadmap", "FINTECH & STARTUPS", "FinTech · محصول و استارتاپ مالی", "کشف مسئله، طراحی محصول، API مالی، اعتماد، ریسک و مدل کسب‌وکار.", "میانی؛ گروهی و پروژه‌محور", "پروژه مستقل", "FinTech Roadmap", "https://shaiinarab.github.io/sace-roadmap-fintech/", true},
	{"RES", "zand-researcher", "RESEARCH & ACADEMIC SKILLS", "Researcher · مهارت‌های پژوهش", "مسیر مهارتی مقاله‌خوانی، طراحی سؤال، روش پژوهش، اجرای baseline، تحلیل و نگارش علمی.", "مبتدی؛ مهارت پایه پژوهش", "پروژه مستقل", "Researcher", "https://shaiinarab.github.io/sace-roadmap-research/", true},
	{"PSY", "cyberpsychology", "CYBERPSYCHOLOGY & UX", "Cyberpsychology · روان‌شناسی سایبری و تجربه کاربر", "رفتار انسان در محیط دیجیتال، پژوهش UX، طراحی مسئولانه، فناوری آموزشی و محصول.", "میانی؛ میان‌رشته‌ای", "پروژه مستقل", "Cyberpsychology Roadmap", "https://shaiinarab.github.io/sace-roadmap-cyberpsychology/", true},
	{"RTD", "rtd-roadmap", "RESEARCH & TECHNOLOGY DEVELOPMENT", "RTD · پژوهش و توسعه فناوری", "از کشف مسئله و شواهد تا طراحی پژوهش، نمونه‌سازی، اعتبارسنجی و انتقال مسئولانه فناوری.", "پیشرفته؛ پژوهش و توسعه", "پروژه مستقل", "RTD Roadmap", "https://shaiinarab.github.io/sace-roadmap-rtd/", true},
	{"ENG", "ce-english", "TECHNICAL ENGLISH", "CE English · انگلیسی مهندسی کامپیوتر", "مسیر ماژولار انگلیسی کاربردی برای مستندات، واژگان فنی، Git، نوشتن و ارائه پروژه.", "همه سطح‌ها؛ خودت سطحت را انتخاب می‌کنی", "پروژه مستقل", "CE English", "https://shaiinarab.github.io/sace-course-technical-english/", true},
	{"QPU", "quantum-roadmap", "QUANTUM COMPUTING", "کوانتوم · محاسبات کوانتومی", "کیوبیت، گیت و مدار، درهم‌تنیدگی، نویز، Grover و VQE — کاملاً روی شبیه‌ساز محلی و بدون دسترسی به QPU.", "مبتدی با ریاضی پایه؛ از صفر", "پروژه مستقل", "Quantum Roadmap", "https://shaiinarab.github.io/sace-roadmap-quantum/", true},
	{"BIO", "bioinformatics-roadmap", "BIOINFORMATICS", "بیوانفورماتیک · از نمونه تا داده", "جریان مرکزی، هم‌ترازی، NGS، واریانت، RNA-seq و آلفافولد؛ پل کد و آزمایشگاه زیست‌فناوری پردیس.", "مبتدی؛ زیست دبیرستان کافی است", "پروژه مستقل", "Bioinformatics Roadmap", "https://shaiinarab.github.io/sace-roadmap-bioinformatics/", true},
	{"BME", "biomedical-roadmap", "BIOMEDICAL ENGINEERING", "مهندسی پزشکی · سیگنال و دستگاه", "ECG/EMG/EEG، پردازش سیگنال، DICOM، پوشیدنی و اعتبارسنجی؛ پژوهش و نمونه‌سازی، بدون ادعای تشخیص.", "مبتدی تا میانی؛ ایمنی مقدم است", "پروژه مستقل", "Biomedical Roadmap", "https://shaiinarab.github.io/sace-roadmap-biomedical/", true},
	{"ELE", "electronics-roadmap", "ELECTRONICS & EMBEDDED", "الکترونیک و سیستم‌های نهفته", "بردبورد و اندازه‌گیری، آردوینو/ESP32، سنسور و پروتکل، KiCad و مدیریت انرژی؛ پایهٔ IoT، رباتیک و مهندسی پزشکی.", "مبتدی؛ با شبیه‌ساز رایگان", "پروژه مستقل", "Electronics Roadmap", "https://shaiinarab.github.io/sace-roadmap-electronics/", true},
	{"AIM", "ai-roadmap", "AI & MACHINE LEARNING", "هوش مصنوعی · از داده تا سرویس", "پایتون و داده، ریاضی به‌اندازهٔ نیاز، یادگیری نظارت‌شده، ارزیابی صادقانه، شبکهٔ عصبی، ترنسفورمر، RAG و عامل‌ها؛ بدون GPU هم اجرا می‌شود.", "مبتدی؛ پایتون مقدماتی", "پروژه مستقل", "AI Roadmap", "https://shaiinarab.github.io/sace-roadmap-ai/", true},
	{"CLD", "cloud-roadmap", "CLOUD & INFRASTRUCTURE", "ابر و زیرساخت · با فرض ایران", "لینوکس و شبکه، کانتینر، آینه‌های داخلی و رجیستری خصوصی، compose تا k3s، CI/CD، پایش و SLO، بکاپ و بازیابی واقعی.", "مبتدی تا میانی", "پروژه مستقل", "Cloud Roadmap", "https://shaiinarab.github.io/sace-roadmap-cloud/", true},
	{"SE", "software-engineering", "SOFTWARE", "مهندسی نرم‌افزار و برنامه‌نویسی", "از الگوریتم و Git تا وب، Backend، API، پایگاه داده، تست، CI و پروژه تیمی.", "از صفر تا پیشرفته؛ از مبتدی وارد شو", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-software-engineering/", false},
	{"GAME", "game-development", "INTERACTIVE MEDIA", "بازی‌سازی و تجربه تعاملی", "طراحی بازی، Godot، Unity، ورودی، فیزیک، صدا، تست و انتشار بازی کوچک.", "از صفر؛ بازی کوچک اول", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-game-development/", false},
	{"IOT", "iot-embedded", "EMBEDDED & CONNECTED", "اینترنت اشیا و سیستم‌های نهفته", "ESP32، Arduino، سنسورها، پروتکل‌ها، MQTT، داشبورد و امنیت دستگاه.", "میانی؛ سخت‌افزار پایه لازم است", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-iot-embedded/", false},
	{"ROB", "robotics", "ROBOTICS", "روباتیک و سامانه‌های خودمختار", "الکترونیک، موتور، حسگر، کنترل، ROS 2، شبیه‌سازی و حرکت ایمن.", "میانی؛ گام‌به‌گام با سخت‌افزار", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-robotics/", false},
	{"SEC", "cybersecurity", "CYBER DEFENSE", "امنیت سایبری و دفاع دیجیتال", "مدل تهدید، سخت‌سازی، امنیت وب و شبکه، تحلیل رخداد و توسعه امن.", "میانی؛ شبکه پایه کمک می‌کند", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-cybersecurity/", false},
	{"CTF", "ctf", "SECURITY CHALLENGES", "فتح پرچم · CTF", "چالش‌های Web، Crypto، Forensics، Reverse، Pwn و OSINT در محیط مجاز و ایزوله.", "پیشرفته؛ چالش‌های واقعی در لاب ایزوله", "پروژه مستقل", "CTF Roadmap", "https://shaiinarab.github.io/sace-roadmap-ctf/", true},
	{"NET", "networking", "NETWORKS & INFRA", "شبکه و زیرساخت", "TCP/IP، subnetting، switching، routing، DNS، Linux Networking و مجازی‌سازی.", "از صفر؛ پایه زیرساخت همه مسیرها", "پروژه مستقل", "Networking Roadmap", "https://shaiinarab.github.io/sace-roadmap-networking/", true},
	{"LIN", "linux-roadmap", "OPERATING SYSTEMS", "لینوکس · مالکیت ماشین", "Shell و مجوزها، systemd، شبکه، اسکریپت‌نویسی Bash/Python و سرور آزمایشگاهی سخت‌شده.", "از صفر؛ بدون فشار، قدم‌به‌قدم", "پروژه مستقل", "Linux Roadmap", "https://shaiinarab.github.io/sace-roadmap-linux/", true},
	{"WIN", "windows-roadmap", "OPERATING SYSTEMS", "ویندوز · اکوسیستم مایکروسافت", "PowerShell، ‎.NET و Visual Studio، ‏WSL2، Group Policy و Entra ID، Azure و حسابرسی.", "از صفر؛ اکوسیستم مایکروسافت از پایه", "پروژه مستقل", "Windows Roadmap", "https://shaiinarab.github.io/sace-roadmap-windows/", true},
}

var groups = []string{"00-governance", "01-orientation", "02-workshops", "03-podcast", "04-alumni-mentoring", "05-operations", "06-research", "07-roadmap", "08-communities"}
var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func esc(s string) string { return template.HTMLEscapeString(s) }

// Level banding keeps newcomers in flow: every path declares where a student
// should enter (beginner/mid/advanced/all-levels) regardless of its ceiling.
var bandOf = map[string][2]string{
	"everyday-ai": {"all-levels", "چندسطحی · از صفر"}, "linux-roadmap": {"beginner", "مبتدی"}, "windows-roadmap": {"beginner", "مبتدی"}, "networking": {"beginner", "مبتدی"},
	"ce-english": {"all-levels", "چندسطحی"}, "software-engineering": {"beginner", "مبتدی"}, "game-development": {"beginner", "مبتدی"}, "zand-researcher": {"beginner", "مبتدی"},
	"special-ops-roadmap": {"mid", "میانی تا پیشرفته"}, "web3-roadmap": {"mid", "میانی"}, "fintech-roadmap": {"mid", "میانی"}, "cyberpsychology": {"mid", "میانی"},
	"iot-embedded": {"mid", "میانی"}, "robotics": {"mid", "میانی"}, "cybersecurity": {"mid", "میانی"},
	"ai-roadmap": {"beginner", "مبتدی"}, "cloud-roadmap": {"beginner", "مبتدی تا میانی"},
	"quantum-roadmap": {"beginner", "مبتدی با ریاضی پایه"}, "bioinformatics-roadmap": {"beginner", "مبتدی"}, "biomedical-roadmap": {"beginner", "مبتدی تا میانی"}, "electronics-roadmap": {"beginner", "مبتدی"},
	"quant-roadmap": {"advanced", "پیشرفته"}, "rtd-roadmap": {"advanced", "پیشرفته"}, "ctf": {"advanced", "پیشرفته"},
}

var catOf = map[string]string{
	"AI": "ai", "OPS": "sys", "LIN": "sys", "WIN": "sys", "NET": "sys", "IOT": "sys", "ROB": "sys",
	"SEC": "sec", "CTF": "sec", "WEB3": "fin", "QUANT": "fin", "FIN": "fin",
	"SE": "web", "GAME": "web", "RES": "res", "RTD": "res", "PSY": "res", "ENG": "res",
	"QPU": "sci", "BIO": "sci", "BME": "sci", "ELE": "sci", "AIM": "ai", "CLD": "sys",
}

func band(p Path) (string, string) {
	if b, ok := bandOf[p.Slug]; ok { return b[0], b[1] }
	return "all-levels", "چندسطحی"
}

func faNum(n int) string {
	digits := []rune("۰۱۲۳۴۵۶۷۸۹")
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for _, r := range s { if r >= '0' && r <= '9' { b.WriteRune(digits[r-'0']) } else { b.WriteRune(r) } }
	return b.String()
}

func levelChips() string {
	return `<div class="chips" role="group" aria-label="فیلتر سطح"><span class="chips-label">سطح تو:</span>` +
		`<button type="button" class="chip" data-filter-group="band" data-filter-value="all" aria-pressed="true">همه سطح‌ها</button>` +
		`<button type="button" class="chip" data-filter-group="band" data-filter-value="beginner" aria-pressed="false">مبتدی</button>` +
		`<button type="button" class="chip" data-filter-group="band" data-filter-value="mid" aria-pressed="false">میانی</button>` +
		`<button type="button" class="chip" data-filter-group="band" data-filter-value="advanced" aria-pressed="false">پیشرفته</button>` +
		`<button type="button" class="chip" data-filter-group="band" data-filter-value="all-levels" aria-pressed="false">چندسطحی</button></div>` +
		`<div class="chips" role="group" aria-label="فیلتر دسته"><span class="chips-label">حوزه:</span>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="all" aria-pressed="true">همه حوزه‌ها</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="sys" aria-pressed="false">سیستم و زیرساخت</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="sec" aria-pressed="false">امنیت</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="ai" aria-pressed="false">هوش مصنوعی</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="fin" aria-pressed="false">مالی و وب۳</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="web" aria-pressed="false">نرم‌افزار و بازی</button>` +
		`<button type="button" class="chip" data-filter-group="cat" data-filter-value="res" aria-pressed="false">پژوهش و مهارت</button><button type="button" class="chip" data-filter-group="cat" data-filter-value="sci" aria-pressed="false">علم و مهندسی</button></div>`
}

func ecosystemSVG(base string) string {
	link := func(x int, label string) string { return fmt.Sprintf(`<a href="%s/programs/" aria-hidden="true" tabindex="-1"><rect x="%d" y="18" width="128" height="44" rx="10"/><text x="%d" y="45">%s</text></a>`, base, x, x+64, label) }
	return `<svg class="eco" viewBox="0 0 920 300" role="img" focusable="false" aria-label="نقشه اکوسیستم SACE: خوشه‌های مسیرها و پیوند آن‌ها">` +
		`<text x="8" y="12">هوش مصنوعی و ساخت</text>` + link(8, "AI · کارگاه صفر") + link(144, "نرم‌افزار SE") + link(280, "بازی GAME") +
		`<text x="424" y="12">سیستم‌ها و عملیات</text>` + link(424, "لینوکس LIN") + link(560, "شبکه NET") + link(696, "Special Ops") +
		`<text x="8" y="108">امنیت و داده</text>` + link(8, "امنیت SEC") + link(144, "CTF") + link(280, "FinTech") + link(416, "Quant") + link(552, "Web3") +
		`<text x="696" y="108">پژوهش و انسان</text>` + link(696, "Researcher") + link(832, "RTD") +
		`<line x1="72" y1="62" x2="72" y2="120"/><line x1="208" y1="62" x2="208" y2="120"/><line x1="488" y1="62" x2="488" y2="120"/><line x1="760" y1="62" x2="760" y2="120"/>` +
		`<text x="8" y="196">مهارت‌های مشترک همه مسیرها</text>` + link(8, "English ENG") + link(144, "ویندوز WIN") + link(280, "رباتیک ROB") + link(416, "اینترنت اشیا IOT") + link(552, "روان‌شناسی PSY") +
		`<text x="8" y="282">از هر خوشه می‌توانی به خوشه دیگر پل بزنی؛ سطح‌بندی کارت‌ها می‌گوید از کجا وارد شوی تا در جریان بمانی.</text></svg>`
}
func href(base, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") { return path }
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}
func write(out, name, body string) error {
	target := filepath.Join(out, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil { return err }
	return os.WriteFile(target, []byte(body), 0644)
}
func markdown(source string) template.HTML {
	var b bytes.Buffer
	if err := md.Convert([]byte(source), &b); err != nil { return template.HTML("<p>Unable to render document.</p>") }
	return template.HTML(b.String())
}
func shell(base, title, description, body string) string {
	return fmt.Sprintf(`<!doctype html>
<html lang="fa" dir="rtl">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="theme-color" content="#021632"><meta name="description" content="%s">
<title>%s · SACE</title><link rel="icon" type="image/webp" href="%s/assets/sace-emblem.webp">
<link rel="preload" as="font" type="font/woff2" href="%s/assets/fonts/vazirmatn-variable.woff2" crossorigin>
<link rel="stylesheet" href="%s/assets/site.css">
<script defer src="%s/assets/htmx.min.js"></script>
<script defer src="%s/assets/app.js"></script>
</head><body>
<a class="skip" href="#main">رفتن به محتوای اصلی</a>
<header class="top"><a class="brand" href="%s/"><img class="brand-mark" src="%s/sace-logo.webp" alt="لوگوی SACE"><span><b>SACE</b><small>COMPUTER ENGINEERING</small></span></a>
<nav aria-label="ناوبری اصلی"><a href="%s/programs/">مسیرهای یادگیری</a><a href="%s/docs/">کتابخانه اسناد</a><a href="%s/roadmap/">نقشه راه</a><a href="%s/quiz/">آزمون مسیر‌یابی</a><a href="%s/workshops/">کارگاه‌ها و رأی‌گیری</a><a href="https://shaiinarab.github.io/sace-calendar/">تقویم شمسی</a><a class="nav-cta" href="https://github.com/Shaiinarab/sace-hub">مشارکت در GitHub ↗</a></nav></header>
<main id="main">%s</main>
<footer class="footer"><div><b>SACE · SCIENTIFIC ASSOCIATION</b><p>درگاه مستقل یادگیری، مسیرهای تخصصی و پروژه‌های انجمن علمی مهندسی کامپیوتر (SACE)</p></div><div class="footer-links"><a href="%s/programs/">مسیرها</a><a href="%s/docs/">اسناد</a><a href="https://shaiinarab.github.io/sace-calendar/">تقویم</a><a href="https://github.com/Shaiinarab/sace-hub">مخزن پروژه</a></div><p class="fine">SACE یعنی انجمن علمی مستقل دانشجویان مهندسی کامپیوتر؛ نماینده گروه آموزشی هیچ مؤسسه‌ای نیستیم و این را شفاف می‌گوییم. وضعیت برنامه‌ها پیشنهادی است و به‌معنی تصویب رسمی یا وابستگی به ACM/IEEE نیست.</p></footer>
</body></html>`, esc(description), esc(title), base, base, base, base, base, base, base, base, base, base, base, base, body, base, base)
}
func card(p Path, base string) string {
	target := href(base, p.Href)
	rel := ""
	if p.External { rel = ` target="_blank" rel="noopener noreferrer"` }
	bk, bl := band(p)
	return fmt.Sprintf(`<a class="path-card" href="%s"%s data-path-card data-band="%s" data-cat="%s"><div class="card-top"><span class="code">%s</span><span class="status">%s</span></div><p class="eyebrow">%s</p><h3>%s</h3><p class="muted">%s</p><div class="card-bottom"><span>%s</span><span class="band">%s</span><span class="arrow">←</span></div></a>`, esc(target), rel, esc(bk), esc(catOf[p.Code]), esc(p.Code), esc(p.Status), esc(p.Category), esc(p.Title), esc(p.Description), esc(p.Level), esc(bl))
}
// searchForm is the one search box both / and /programs/ use. It points at the
// Go handler when the site is served by cmd/serve, and app.ts downgrades to
// filtering the cards in place when a static host answers that route with 404.
func searchForm(base string) string {
	endpoint := href(base, "/api/search")
	return fmt.Sprintf(`<form class="search" role="search" action="%s" method="get" hx-get="%s" hx-trigger="input changed delay:180ms, search" hx-target="#path-results" hx-swap="innerHTML"><span>⌕</span><input id="path-search" type="search" name="q" placeholder="جست‌وجو در مسیرها؛ مثلاً امنیت، بازی‌سازی، شبکه..." aria-label="جست‌وجو در مسیرهای یادگیری" autocomplete="off"><kbd>SEARCH</kbd></form>`, endpoint, endpoint)
}

func Export(root, out, base, siteURL string) error {
	root, _ = filepath.Abs(root)
	out, _ = filepath.Abs(out)

	// Read every required input before touching the output directory. The old order
	// deleted `out` first, so a missing compiled asset left a half-written site
	// behind — and a Pages deploy would publish exactly that.
	type asset struct {
		name string
		data []byte
	}
	var assets []asset
	for _, spec := range []struct{ source, name string }{{"site.css", "site.css"}, {"js/app.js", "app.js"}, {"../../vendor/htmx/htmx.min.js", "htmx.min.js"},
		{"../../vendor/fonts/vazirmatn-variable.woff2", "fonts/vazirmatn-variable.woff2"},
		{"../../vendor/fonts/space-mono-400.ttf", "fonts/space-mono-400.ttf"},
		{"../../vendor/fonts/space-mono-700.ttf", "fonts/space-mono-700.ttf"}} {
		src := filepath.Join(root, "web", "static", filepath.FromSlash(spec.source))
		data, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read asset %s: %w (run `npm run build:assets` first)", src, err)
		}
		assets = append(assets, asset{spec.name, data})
	}

	if err := os.RemoveAll(out); err != nil { return err }
	if err := os.MkdirAll(out, 0755); err != nil { return err }
	for _, a := range assets {
		if err := write(out, "assets/"+a.name, string(a.data)); err != nil { return err }
	}
	logo, logoErr := os.ReadFile(filepath.Join(root, "public", "sace-emblem.webp"))
	if logoErr == nil { if err := write(out, "assets/sace-emblem.webp", string(logo)); err != nil { return err } }
	if err := write(out, ".nojekyll", ""); err != nil { return err }

	var cards strings.Builder
	for _, p := range Paths { cards.WriteString(card(p, base)) }
	home := fmt.Sprintf(`<section class="hero"><div class="hero-grid"></div><div class="hero-copy"><p class="eyebrow mono">SACE / OPEN LEARNING ECOSYSTEM</p><span class="hero-kicker">LEARN · BUILD · SHARE</span><h1>از کنجکاوی<br><em>تا ساختن.</em></h1><p class="hero-lead">اینجا آدم‌ها کنار هم یاد می‌گیرند و چیزی واقعی می‌سازند. لازم نیست از قبل همه‌چیز را بلد باشی؛ فقط باید بدانی از کجا شروع کنی. برای همین درگاه، آزمون کوتاه مسیر‌یابی دارد و هر مسیر با سطحش مشخص شده است تا وسط راه گم نشوی و در جریان یادگیری بمانی.</p><div class="hero-actions"><a class="button primary" href="%s/programs/">کاوش مسیرهای یادگیری <span>←</span></a><a class="button ghost" href="%s/quiz/">مسیرم را پیدا کن</a><a class="button ghost" href="%s/docs/">مرور کتابخانه اسناد</a></div><div class="hero-note"><span class="pulse"></span> %s مسیر · محتوای باز و پروژه‌محور · فارسی‌محور · ابزارهای آزاد</div></div><div class="hero-visual" aria-label="نمای گرافیکی شبکه دانش"><div class="orbit orbit-a"></div><div class="orbit orbit-b"></div><div class="core"><span>۰۱</span><b>BUILD</b><small>YOUR NEXT</small></div><span class="node n1">AI</span><span class="node n2">SYS</span><span class="node n3">WEB</span><span class="node n4">SEC</span><span class="node n5">DATA</span><span class="node n6">∞</span><div class="visual-caption">A CONNECTED LEARNING MAP</div></div></section>
<section class="section quiz-cta"><div><p class="eyebrow mono">START HERE / QUIZ</p><h2>نمی‌دانی از کجا شروع کنی؟ اشکالی ندارد.</h2><p class="muted">هشت پرسش کوتاه درباره سلیقه و انرژی‌ات می‌پرسیم؛ در پایان دو سه مسیر مناسب سطح و علاقه‌ات را پیشنهاد می‌دهیم. بدون ثبت‌نام و بدون ذخیره پاسخ؛ همه‌چیز فقط در مرورگر خودت می‌ماند.</p></div><a class="button primary" href="%s/quiz/">شروع آزمون مسیر‌یابی ←</a></section>
<section class="section paths-section"><div class="section-head"><div><p class="eyebrow mono">LEARNING PATHS / %s</p><h2>مسیرهای یادگیری</h2></div><a class="text-link" href="%s/programs/">مشاهده کاتالوگ کامل ←</a></div><p class="muted">هر کارت برچسب سطح دارد: مبتدی، میانی، پیشرفته یا چندسطحی؛ یعنی نقطه ورود امن برای تو کجاست. از همان‌جا وارد شو تا وسط مسیر گیر نکنی و از جریان نیفتی.</p>%s%s<div class="eco-wrap">%s</div><div class="path-grid" id="path-results">%s</div><noscript><p class="muted">برای جست‌وجوی زنده، JavaScript را فعال کنید. همه مسیرها در فهرست بالا نمایش داده می‌شوند.</p></noscript></section>
<section class="method"><div class="section method-inner"><p class="eyebrow mono">THE LEARNING LOOP / %s</p><h2>فهمیدن کافی نیست.<br><em>چیزی بساز.</em></h2><div class="loop"><article><span>01</span><h3>LEARN</h3><p>مفهوم را از منبع معتبر یاد بگیر.</p></article><article><span>02</span><h3>BUILD</h3><p>یک تمرین کوچک و قابل اجرا بساز.</p></article><article><span>03</span><h3>VERIFY</h3><p>تست کن، محدودیت‌ها را ثبت کن.</p></article><article><span>04</span><h3>SHARE</h3><p>مستند کن و با جامعه به اشتراک بگذار.</p></article></div></div></section>
<section class="section community-stories"><div class="section-head"><div><p class="eyebrow mono">COMMUNITY / STORIES</p><h2>اینجا آدم‌ها با هم یاد می‌گیرند</h2></div><span class="muted">سه روایت کوتاه از جامعه‌های SACE</span></div><div class="project-grid"><article class="project-card ai"><span>FINANCIAL LAB</span><h3>لابراتوار مالی میان‌رشته‌ای</h3><p>در FinTech مسئله و محصول تعریف می‌شود، در Quant داده و ریسک سنجیده می‌شود و در Web3 زیرساخت و پروتکل بررسی می‌شود. دانشجوهای کامپیوتر در کنار نقش‌های مکمل مدیریت، حقوق و حسابداری کار می‌کنند؛ این همکاری‌ها پیشنهادند و تا توافق دو طرف رسمی اعلام نمی‌شوند. بدون فعالیت مالی واقعی.</p><a href="https://shaiinarab.github.io/sace-roadmap-fintech/"><b>دیدن این جامعه ↗</b></a></article><article class="project-card chain"><span>PEOPLE &amp; PRODUCT</span><h3>روان‌شناسی سایبری و تجربه کاربر</h3><p>این جامعه می‌پرسد انسان در محیط دیجیتال چطور رفتار می‌کند و محصول خوب چطور ساخته می‌شود: پژوهش UX، اعتماد دیجیتال، فناوری آموزشی و طراحی مسئولانه. مسیر درمان یا تشخیص بالینی نیست.</p><a href="https://shaiinarab.github.io/sace-roadmap-cyberpsychology/"><b>ساختن تجربه بهتر ↗</b></a></article><article class="project-card sys"><span>PUBLICATION</span><h3>TechnoFan · نشریه دانشجویی</h3><p>جایی برای روایت‌کردن آموخته‌ها: یادداشت فنی، مرور پژوهش و گزارش آزمایش. چیزی که ساختی را بنویس تا بقیه هم از آن یاد بگیرند؛ وضعیت هر شماره پیش از فراخوان عمومی با تحریریه تأیید می‌شود.</p><a href="https://github.com/Shaiinarab/sace-hub/blob/main/06-research/technofan.md"><b>خواندن طرح نشریه ↗</b></a></article></div></section>
<section class="section resources"><div><p class="eyebrow mono">OPEN KNOWLEDGE / START HERE</p><h2>منابعی برای عمیق‌تر شدن</h2><p class="muted">این‌ها مرجع مطالعه‌اند، نه محتوای کپی‌شده. مجوز و شرایط هر منبع را جداگانه رعایت کنید.</p></div><div class="resource-list"><a href="https://github.com/ossu/computer-science"><b>OSSU Computer Science</b><span>برنامه جامع علوم کامپیوتر ↗</span></a><a href="https://teachyourselfcs.com/"><b>Teach Yourself CS</b><span>راهنمای خودآموزی مبانی ↗</span></a><a href="https://missing.csail.mit.edu/"><b>MIT Missing Semester</b><span>ابزارهای ضروری کار با رایانه ↗</span></a><a href="https://github.com/sindresorhus/awesome"><b>Awesome Lists</b><span>فهرست منابع منتخب متن‌باز ↗</span></a><a href="https://www.open.edu/openlearn/"><b>OpenLearn</b><span>دوره‌های رایگان Open University ↗</span></a></div></section>`, base, base, base, faNum(len(Paths)), base, faNum(len(Paths)), base, searchForm(base), levelChips(), ecosystemSVG(base), cards.String(), faNum(len(Paths)))
	if err := write(out, "index.html", shell(base, "درگاه یادگیری", "درگاه مستقل یادگیری و پروژه‌های انجمن علمی مهندسی کامپیوتر (SACE)", home)); err != nil { return err }

	programBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">SACE / LEARNING PATHS</p><h1>مسیرت را پیدا کن.<br><em>بعد چیزی بساز.</em></h1><p class="hero-lead">%s مسیر مستقل و متصل از مبانی برنامه‌نویسی تا هوش مصنوعی، امنیت، شبکه، عملیات ویژه، مالی کمی و فین‌تک. برچسب سطح روی هر کارت می‌گوید از کجا وارد شوی تا در جریان بمانی؛ وضعیت «طرح آموزشی» به معنی تصویب یا زمان‌بندی قطعی نیست.</p></section><section class="section"><div class="section-head"><div><p class="eyebrow mono">CATALOG / %s</p><h2>کاتالوگ مسیرها</h2></div><a class="text-link" href="%s/docs/">کتابخانه اسناد ←</a></div>%s%s<div class="path-grid" id="path-results">%s</div></section>`, faNum(len(Paths)), faNum(len(Paths)), base, searchForm(base), levelChips(), cards.String())
	if err := write(out, "programs/index.html", shell(base, "مسیرهای یادگیری", "کاتالوگ مسیرهای یادگیری SACE", programBody)); err != nil { return err }

	quizBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">QUIZ / FIND YOUR PATH</p><h1>مسیرم را<br><em>پیدا کن.</em></h1><p class="hero-lead">هشت پرسش کوتاه درباره سطح فعلی و سلیقه‌ات. در پایان بر اساس سطح و علاقه‌ات دو سه مسیر پیشنهاد می‌دهیم تا از همان نقطه امن وارد شوی و در جریان بمانی. بدون ثبت‌نام، بدون ذخیره پاسخ؛<br>همه‌چیز فقط در مرورگر خودت محاسبه می‌شود و با بستن صفحه پاک می‌شود.</p><p><a class="button ghost" href="%s/programs/">کاتالوگ همه مسیرها ←</a></p></section><section class="section"><form id="quiz-form"><fieldset><legend>۱. تجربه‌ات با برنامه‌نویسی تا امروز چقدر بوده؟</legend><label><input type="radio" name="q1" value="beginner" required> تقریباً هیچ؛ تازه می‌خواهم شروع کنم</label><label><input type="radio" name="q1" value="beginner"> کمی خودآموز دیده‌ام یا ویدیو تماشا کرده‌ام</label><label><input type="radio" name="q1" value="mid"> یک دوره کامل یا پروژه کوچک را تمام کرده‌ام</label><label><input type="radio" name="q1" value="advanced"> پروژه جدی ساخته‌ام یا حرفه‌ای کار می‌کنم</label></fieldset><fieldset><legend>۲. با کامپیوتر چطور راحتی؟</legend><label><input type="radio" name="q2" value="beginner" required> بیشتر کاربر معمولی‌ام؛ نصب و ابزارها برایم تازه است</label><label><input type="radio" name="q2" value="beginner"> فایل، پوشه و جست‌وجو را بلدم ولی فنی نشده‌ام</label><label><input type="radio" name="q2" value="mid"> ترمینال یا ابزار توسعه را تا حدی دیده‌ام</label><label><input type="radio" name="q2" value="advanced"> سیستمم را خودم تنظیم و عیب‌یابی می‌کنم</label></fieldset><fieldset><legend>۳. وقتی یک مسئله فنی پیش می‌آید، بیشتر دوست داری چه کار کنی؟</legend><label><input type="radio" name="q3" data-cat="sys" required> بفهمم سیستم زیر دستم چطور کار می‌کند و آن را راه بیندازم</label><label><input type="radio" name="q3" data-cat="web"> سریع یک چیز قابل استفاده بسازم و ببینمش کار می‌کند</label><label><input type="radio" name="q3" data-cat="ai"> امتحان کنم ماشین خودش از داده یاد بگیرد</label><label><input type="radio" name="q3" data-cat="sec"> کشف کنم چه چیزی ممکن است خراب یا سوءاستفاده شود</label></fieldset><fieldset><legend>۴. کدام جمله بیشتر شبیه توست؟</legend><label><input type="radio" name="q4" data-cat="fin" required> دوست دارم بفهمم پول و بازار چطور حرکت می‌کنند</label><label><input type="radio" name="q4" data-cat="res"> دوست دارم سؤال دقیق بپرسم و جوابش را با شواهد پیدا کنم</label><label><input type="radio" name="q4" data-cat="sys"> محیط تمیز و مرتب برای ساختن و اجراکردن دوست دارم</label><label><input type="radio" name="q4" data-cat="web"> دوست دارم چیزی بسازم که آدم‌ها واقعاً از آن استفاده کنند</label></fieldset><fieldset><legend>۵. با آدم‌ها و رفتارشان چقدر دست‌وپنجه نرم می‌کنی؟</legend><label><input type="radio" name="q5" data-cat="res" required> برایم مهم است تجربه کاربر و رفتار انسان در محصول</label><label><input type="radio" name="q5" data-cat="web"> دوست دارم ابزار آموزشی و تجربه یادگیری طراحی کنم</label><label><input type="radio" name="q5" data-cat="ai"> دوست دارم مدل‌ها از رفتار و داده انسان یاد بگیرند</label><label><input type="radio" name="q5" data-cat="sec"> به حریم خصوصی و اعتماد دیجیتال حساس‌ام</label></fieldset><fieldset><legend>۶. اگر یک هفته کامل وقت آزاد داشتی، سراغ کدام می‌رفتی؟</legend><label><input type="radio" name="q6" data-cat="sys" required> ساختن سرور خانگی و خودکارکردن کارهای تکراری</label><label><input type="radio" name="q6" data-cat="ai"> ساختن دستیار یا ابزار هوشمند کوچک خودم</label><label><input type="radio" name="q6" data-cat="fin"> تحلیل داده واقعی بازار و تست یک ایده</label><label><input type="radio" name="q6" data-cat="sec"> حل چالش و پیدا‌کردن راه نفوذ در محیط مجاز</label></fieldset><fieldset><legend>۷. ریاضی و آمار برایت چطور است؟</legend><label><input type="radio" name="q7" data-cat="fin" required> از عدد، نمودار و احتمال خوشم می‌آید</label><label><input type="radio" name="q7" data-cat="ai"> اگر لازم باشد یاد می‌گیرم؛ بیشتر به نتیجه عملی فکر می‌کنم</label><label><input type="radio" name="q7" data-cat="res"> آمار را ابزار پژوهش می‌دانم، نه هدف</label><label><input type="radio" name="q7" data-cat="sys"> ترجیح می‌دهم کمتر فرمول و بیشتر ساختن باشد</label></fieldset><fieldset><legend>۸. نتیجه‌ای که دوست داری اول ببینی چیست؟</legend><label><input type="radio" name="q8" data-cat="web" required> یک برنامه یا بازی کوچک که روی گوشی یا وب اجرا شود</label><label><input type="radio" name="q8" data-cat="sys"> یک ماشین یا سرویس که خودم راه انداخته‌ام بالا بیاید</label><label><input type="radio" name="q8" data-cat="res"> یک نوشته یا پژوهش کوچک با نتیجه روشن</label><label><input type="radio" name="q8" data-cat="ai"> یک ابزار هوشمند که کار تکراری‌ام را انجام دهد</label></fieldset><button class="button primary" type="submit">پیدا کن مسیرم را ←</button></form><div id="quiz-result" class="quiz-result" hidden></div><script>var QUIZ_PROGRAMS="%s/programs/";var CAT_LABEL={"ai":"هوش مصنوعی","sys":"سیستم و عملیات","sec":"امنیت","fin":"مالی و وب۳","web":"نرم‌افزار و بازی","res":"پژوهش و مهارت"};var CAT_PATHS={"ai":[["کارگاه صفر · Everyday AI","everyday-ai"],["Special Ops · عملیات ویژه","special-ops-roadmap"]],"sys":[["لینوکس · مالکیت ماشین","linux-roadmap"],["شبکه و زیرساخت","networking"],["Special Ops · عملیات ویژه","special-ops-roadmap"]],"sec":[["امنیت سایبری","cybersecurity"],["فتح پرچم · CTF","ctf"]],"fin":[["FinTech · محصول مالی","fintech-roadmap"],["Quant · مالی کمی","quant-roadmap"],["Web3 و DeFi","web3-roadmap"]],"web":[["مهندسی نرم‌افزار","software-engineering"],["بازی‌سازی","game-development"]],"res":[["Researcher · مهارت پژوهش","zand-researcher"],["CE English · انگلیسی مهندسی","ce-english"],["روان‌شناسی سایبری و UX","cyberpsychology"]]};document.getElementById("quiz-form").addEventListener("submit",function(e){e.preventDefault();var scores={"ai":0,"sys":0,"sec":0,"fin":0,"web":0,"res":0};var bandVotes={"beginner":0,"mid":0,"advanced":0};["q3","q4","q5","q6","q7","q8"].forEach(function(n){var el=document.querySelector("input[name="+n+"]:checked");if(el&&scores[el.dataset.cat]!==undefined){scores[el.dataset.cat]+=1;}});["q1","q2"].forEach(function(n){var el=document.querySelector("input[name="+n+"]:checked");if(el&&bandVotes[el.value]!==undefined){bandVotes[el.value]+=1;}});var ranked=Object.keys(scores).sort(function(a,b){return scores[b]-scores[a];});var band="beginner";if(bandVotes.mid>=bandVotes.beginner&&bandVotes.mid>=bandVotes.advanced){band="mid";}if(bandVotes.advanced>bandVotes.beginner&&bandVotes.advanced>bandVotes.mid){band="advanced";}var bandLabel={"beginner":"مبتدی؛ از مسیرهای بدون پیش‌فرض شروع کن","mid":"میانی؛ چند مسیر پایه را می‌توانی کنار بگذاری","advanced":"پیشرفته؛ مستقیم سراغ چالش و پروژه برو"}[band];var out=document.getElementById("quiz-result");var html="<h2>پیشنهاد مسیر برای تو</h2><p>سطح ورود پیشنهادی: <b>"+bandLabel+"</b></p>";ranked.slice(0,2).forEach(function(cat){html+="<h3>"+CAT_LABEL[cat]+"</h3><ul>";CAT_PATHS[cat].forEach(function(p){html+="<li><a href=\""+QUIZ_PROGRAMS+p[1]+"/\">"+p[0]+"</a></li>";});html+="</ul>";});html+="<p class='muted'>این پیشنهاد فقط نقطه شروع است؛ هر مسیر ماژولار است و می‌توانی بعد از چند گام بین خوشه‌ها پل بزنی. پاسخ‌هایت ذخیره نشدند.</p>";out.innerHTML=html;out.hidden=false;out.scrollIntoView({behavior:"smooth"});});</script></section>`, base, base)
	if err := write(out, "quiz/index.html", shell(base, "آزمون مسیر‌یابی", "آزمون پیدا کردن مسیر یادگیری بر اساس سطح و علاقه", quizBody)); err != nil { return err }

	// Keep stable URLs from the previous Next.js portal working after the migration.
	for _, p := range Paths {
		target := href(base, p.Href)
		label := "مطالعه مسیر"
		if p.External { label = "ورود به پروژه مستقل" }
		compatBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">PROGRAM / %s</p><h1>%s</h1><p class="hero-lead">%s</p><a class="button primary" href="%s" rel="noopener noreferrer">%s ↗</a></section><section class="section"><a class="text-link" href="%s/programs/">بازگشت به کاتالوگ ←</a></section>`, esc(p.Code), esc(p.Title), esc(p.Description), esc(target), label, base)
		if err := write(out, "programs/"+p.Slug+"/index.html", shell(base, p.Title, p.Description, compatBody)); err != nil { return err }
		if !p.External {
			legacyBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">LEGACY DOCUMENT ROUTE</p><h1>%s</h1><p class="hero-lead">این نشانی برای سازگاری با پیوندهای قدیمی نگه داشته شده است.</p><a class="button primary" href="%s">باز کردن سند اصلی ←</a></section>`, esc(p.Title), esc(target))
			if err := write(out, "docs/workshops/"+p.Slug+"/index.html", shell(base, p.Title, p.Description, legacyBody)); err != nil { return err }
		}
	}

	terminalBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">DOCUMENT EXPLORER</p><h1>مرورگر <em>اسناد</em></h1><p class="hero-lead">مرورگر قدیمی اسناد با کتابخانه یکپارچه جایگزین شده است. همه ۲۸ سند از منبع Markdown ساخته می‌شوند.</p><a class="button primary" href="%s/docs/">رفتن به کتابخانه اسناد ←</a></section>`, base)
	if err := write(out, "terminal/index.html", shell(base, "مرورگر اسناد", "مرورگر اسناد انجمن", terminalBody)); err != nil { return err }

	docsCards := ""
	for _, group := range groups {
		dir := filepath.Join(root, group)
		entries, err := os.ReadDir(dir); if err != nil { continue }
		var items strings.Builder
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") { continue }
			slug := strings.TrimSuffix(entry.Name(), ".md")
			raw, err := os.ReadFile(filepath.Join(dir, entry.Name())); if err != nil { continue }
			title := slug
			for _, line := range strings.Split(string(raw), "\n") { if strings.HasPrefix(line, "# ") { title = strings.TrimSpace(strings.TrimPrefix(line, "# ")); break } }
			route := "/docs/"+group+"/"+slug+"/"
			items.WriteString(fmt.Sprintf(`<a class="doc-link" href="%s"><span>%s</span><b>%s</b><i>باز کردن ←</i></a>`, esc(href(base,route)), esc(group), esc(title)))
			docHTML := markdown(string(raw))
			docBody := fmt.Sprintf(`<section class="doc-hero"><a class="back" href="%s/docs/">← بازگشت به کتابخانه</a><p class="eyebrow mono">%s / DOCUMENT</p><h1>%s</h1></section><article class="prose">%s</article>`, base, esc(group), esc(title), docHTML)
			if err := write(out, strings.TrimPrefix(route,"/") + "index.html", shell(base,title,title,docBody)); err != nil { return err }
		}
		if items.Len() > 0 {
			docsCards += fmt.Sprintf(`<section class="doc-group"><h2>%s</h2><div class="doc-list">%s</div></section>`, esc(group), items.String())
		}
	}
	docsBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">KNOWLEDGE BASE / DOCUMENTS</p><h1>کتابخانه <em>اسناد</em></h1><p class="hero-lead">منشور، نقشه راه، طرح کارگاه‌ها، عملیات، پژوهش و مستندات اجرایی. هر سند از فایل اصلی مخزن تولید می‌شود.</p></section><section class="section">%s</section>`, docsCards)
	if err := write(out,"docs/index.html",shell(base,"کتابخانه اسناد","کتابخانه اسناد SACE",docsBody)); err != nil { return err }

	// /roadmap/ is the four-year spine first (primary), sideways second
	// (secondary layer), and the 90-day operations plan last. Reading the spine
	// from Markdown keeps one source of truth with 07-roadmap/README.md.
	spine, err := os.ReadFile(filepath.Join(root, "07-roadmap", "README.md")); if err != nil { return err }
	sideways, err := os.ReadFile(filepath.Join(root, "07-roadmap", "sideways.md")); if err != nil { return err }
	roadmap, err := os.ReadFile(filepath.Join(root, "00-governance", "90-day-roadmap.md")); if err != nil { return err }
	roadmapBody := fmt.Sprintf(`<section class="doc-hero"><p class="eyebrow mono">ROADMAP / FOUR YEARS</p><h1>نقشهٔ <em>چهارساله</em></h1><p class="hero-lead">مسیر اصلی چهار سال است: هر سال یک تعهد و یک خروجی قابل نمایش. مسیرهای فرعی، لایهٔ دوم و اختیاری همین نقشه‌اند — حداکثر یکی در هر سال.</p></section><article class="prose">%s</article><section class="section"><div class="section-head"><div><p class="eyebrow mono">SECONDARY LAYER / SIDEWAYS</p><h2>مسیرهای فرعی</h2></div></div><article class="prose">%s</article></section><section class="section"><div class="section-head"><div><p class="eyebrow mono">OPERATIONS / 90 DAYS</p><h2>نقشهٔ مرحله‌ای عملیات</h2></div></div><article class="prose">%s</article></section>`, markdown(string(spine)), markdown(string(sideways)), markdown(string(roadmap)))
	if err := write(out,"roadmap/index.html",shell(base,"نقشه راه","نقشهٔ چهارساله و مسیرهای فرعی",roadmapBody)); err != nil { return err }


	// /workshops/ — vote-ready catalogue: paths x workshops x proposed events.
	var newPathCards strings.Builder
	for _, p := range Paths {
		if p.Code == "QPU" || p.Code == "BIO" || p.Code == "BME" || p.Code == "ELE" { newPathCards.WriteString(card(p, base)) }
	}
	var workshopDocs strings.Builder
	if entries, err := os.ReadDir(filepath.Join(root, "02-workshops")); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") { continue }
			slug := strings.TrimSuffix(e.Name(), ".md")
			raw, rerr := os.ReadFile(filepath.Join(root, "02-workshops", e.Name()))
			if rerr != nil { continue }
			title := slug
			for _, line := range strings.Split(string(raw), "\n") { if strings.HasPrefix(line, "# ") { title = strings.TrimSpace(strings.TrimPrefix(line, "# ")); break } }
			workshopDocs.WriteString(fmt.Sprintf(`<a class="doc-link" href="%s"><span>02-workshops</span><b>%s</b><i>خواندن ←</i></a>`, esc(href(base, "/docs/02-workshops/"+slug+"/")), esc(title)))
		}
	}
	type idea struct{ Title, Format, Band, Why string }
	ideas := []idea{
		{"کارگاه ساخت عامل هوش مصنوعی", "کارگاه ۲ روزه", "میانی", "عامل با ابزار، مرز ایمنی و گزارش خطا؛ خروجی: عامل کوچک با ارزیابی."},
		{"بوت‌کمپ خودمیزبانی سرویس", "بوت‌کمپ ۲ روزه", "مبتدی تا میانی", "سرویس خودمیزبان با پایش و یک restore واقعی؛ بکاپ بدون تمرین معتبر نیست."},
		{"بوتکمپ کوانتوم با شبیه‌ساز", "بوتکمپ ۳ روزه", "مبتدی با ریاضی پایه", "بدون QPU و بدون هزینه؛ خروجی هر تیم یک نوت‌بوک بازتولیدپذیر."},
		{"پل نمونه تا داده", "سری کارگاه مشترک", "مبتدی تا میانی", "آزمایشگاه زیست‌فناوری + کامپیوتر: یک نمونهٔ واقعی تا گزارش تحلیل."},
		{"لابراتوار سیگنال زیستی", "کارگاه ۲ روزه", "میانی", "ECG/EMG با AD8232 و دادهٔ PhysioNet؛ ایمنی و اعتبارسنجی."},
		{"الکترونیک بدون آزمایشگاه", "سری ۴ جلسه‌ای", "مبتدی", "Wokwi/Tinkercad تا KiCad؛ ساخت گرهٔ IoT با قطعات کم‌هزینه."},
		{"AI برای گردش‌کار پژوهش", "کارگاه یک‌روزه", "همه سطوح", "از جست‌وجوی ادبیات تا ارزیابی خروجی؛ با ابزارهای آزاد."},
		{"امنیت خط لوله و زنجیرهٔ تأمین", "کارگاه ۲ روزه", "میانی تا پیشرفته", "SBOM، امضای بسته، CI امن؛ روی مخزن واقعی."},
		{"دادهٔ شهر و محیط", "رویداد داده‌باز", "میانی", "دادهٔ آزاد شهری شیراز؛ تحلیل و داشبورد عمومی."},
		{"وب مقاوم و آفلاین", "کارگاه یک‌روزه", "مبتدی", "سایت/سرویس مستقل، کش و کار بدون اینترنت پایدار."},
		{"حاکمیت دادهٔ سلامت", "نشست تخصصی", "پیشرفته", "رضایت، گمنام‌سازی و مرز پژوهش/بالین با همکاری مهندسی پزشکی."},
		{"شبکهٔ کوچک واقعی", "کارگاه عملی", "مبتدی تا میانی", "از شبیه‌ساز تا روتر خانه/خوابگاه با مجوز."},
		{"انگلیسی فنی در کار واقعی", "سری ۶ جلسه‌ای", "همه سطوح", "Issue، review و ارائه؛ خروجی: یک PR مستندشده."},
		{"مهارت مطالعهٔ مقاله", "کارگاه ۳ جلسه‌ای", "مبتدی", "خواندن ساختاریافته، ارزیابی شواهد و خلاصهٔ یک‌صفحه‌ای."},
	}
	var ideaRows strings.Builder
	for i, it := range ideas {
		ideaRows.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`, faNum(i+1), esc(it.Title), esc(it.Format), esc(it.Band), esc(it.Why)))
	}
	workshopBody := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">WORKSHOPS / VOTE-READY CATALOGUE</p><h1>کارگاه‌ها و رویدادها<br><em>برای رأی‌گیری شما.</em></h1><p class="hero-lead">این صفحه فهرست چیزهایی است که <b>می‌توانیم</b> برگزار کنیم، نه چیزهایی که تصویب شده‌اند. هر مورد با قالب، سطح ورود و ابزار آزادش نوشته شده تا انتخاب آگاهانه باشد. رأی‌گیری در issue مخزن انجام می‌شود؛ واکنش 👍 روی هر مورد = تقاضا.</p><p><a class="button primary" href="https://github.com/Shaiinarab/sace-hub/issues">رأی‌دادن در GitHub ←</a> <a class="button ghost" href="%s/programs/">کاتالوگ مسیرها</a></p></section>
<section class="section"><div class="section-head"><div><p class="eyebrow mono">NEW PATHS / 04</p><h2>مسیرهای تازه اضافه‌شده</h2></div></div><p class="muted">این چهار مسیر تازه با همان استاندارد ساخته شده‌اند: کارت شروع، آزمون تشخیصی مرحله‌ای و مسیر ادامه. هر کدام روی ابزار آزاد و بدون هزینه بنا شده‌اند.</p><div class="path-grid">%s</div></section>
<section class="section"><div class="section-head"><div><p class="eyebrow mono">PROPOSED EVENTS / %s</p><h2>رویدادهای پیشنهادی</h2></div></div><p class="muted">هیچ‌کدام قطعی نیست. ترتیب اجرا را رأی شما تعیین می‌کند؛ موارد با پیش‌نیاز کمتر اولویت اجرایی بالاتری دارند.</p><div class="tablewrap"><table><thead><tr><th>#</th><th>عنوان</th><th>قالب</th><th>سطح ورود</th><th>چرا این رویداد</th></tr></thead><tbody>%s</tbody></table></div></section>
<section class="section"><div class="section-head"><div><p class="eyebrow mono">WORKSHOP DOCUMENTS</p><h2>طرح‌های کارگاهی موجود</h2></div></div><div class="doc-list">%s</div></section>
<section class="section"><div class="section-head"><div><p class="eyebrow mono">HOW VOTING WORKS</p><h2>رأی‌گیری چطور کار می‌کند</h2></div></div><div class="sace-links"><div class="sace-link"><b>۱. یک issue برای هر رویداد</b><span>هر رویداد یک issue جدا دارد؛ 👍 یعنی «این را می‌خواهم».</span></div><div class="sace-link"><b>۲. آستانهٔ اجرا</b><span>رویدادی که رأی کافی بگیرد، وارد تقویم می‌شود؛ بقیه در فهرست انتظار می‌مانند.</span></div><div class="sace-link"><b>۳. شفافیت کامل</b><span>نتیجه و ظرفیت هر رویداد عمومی اعلام می‌شود؛ رأی شما ذخیرهٔ شخصی ندارد.</span></div></div></section>`, base, newPathCards.String(), faNum(len(ideas)), ideaRows.String(), workshopDocs.String())
	if err := write(out, "workshops/index.html", shell(base, "کارگاه‌ها و رأی‌گیری", "کاتالوگ آمادهٔ رأی‌گیری کارگاه‌ها، رویدادها و مسیرهای تازهٔ SACE", workshopBody)); err != nil { return err }

	notFound := fmt.Sprintf(`<section class="page-hero"><p class="eyebrow mono">404 / NOT FOUND</p><h1>این مسیر پیدا نشد.</h1><p class="hero-lead">احتمالاً لینک قدیمی است یا آدرس را اشتباه وارد کرده‌اید.</p><a class="button primary" href="%s">بازگشت به خانه</a></section>`, href(base, ""))
	if err := write(out,"404.html",shell(base,"صفحه پیدا نشد","صفحه موردنظر پیدا نشد",notFound)); err != nil { return err }

	var urls []string
	urls = append(urls, siteURL+"/", siteURL+"/programs/", siteURL+"/docs/", siteURL+"/roadmap/", siteURL+"/quiz/", siteURL+"/workshops/")
	for _, group := range groups {
		entries,_ := os.ReadDir(filepath.Join(root,group))
		for _, e := range entries { if !e.IsDir() && strings.HasSuffix(e.Name(),".md") { urls=append(urls,siteURL+"/docs/"+group+"/"+strings.TrimSuffix(e.Name(),".md")+"/") } }
	}
	sort.Strings(urls)
	var sm strings.Builder
	sm.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, u := range urls { sm.WriteString("<url><loc>"+esc(u)+"</loc></url>") }
	sm.WriteString("</urlset>")
	if err := write(out,"sitemap.xml",sm.String()); err != nil { return err }
	if err := write(out,"robots.txt","User-agent: *\nAllow: /\nSitemap: "+strings.TrimRight(siteURL,"/")+"/sitemap.xml\n"); err != nil { return err }
	return nil
}

func SearchHTML(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	var b strings.Builder
	for _, p := range Paths {
		bk, bl := band(p)
		haystack := strings.ToLower(strings.Join([]string{p.Code,p.Category,p.Title,p.Description,p.Level,bk,bl,catOf[p.Code]}, " "))
		if q != "" && !strings.Contains(haystack,q) { continue }
		b.WriteString(card(p,""))
	}
	if b.Len()==0 { return `<p class="empty">نتیجه‌ای پیدا نشد. عبارت دیگری را امتحان کنید.</p>` }
	return b.String()
}
