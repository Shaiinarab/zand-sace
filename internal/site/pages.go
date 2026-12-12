package site

import (
	"bytes"
	"html/template"
	"path"
	"regexp"
	"strings"
)

// Page copy lives here, not inside Export.
//
// Two rules for anything written in this file:
//  1. No hardcoded counts. Numbers arrive as arguments so the site cannot claim
//     "28 documents" while the repository holds 53.
//  2. No labels that exist only to decorate a heading. A section is introduced
//     by saying what it is, in the same language as the rest of the page.

func yearsPanel(base string) string {
	return `<div class="years">` +
		`<p class="years-title">نقشه چهارساله</p>` +
		`<ol>` +
		`<li><span>سال ۱</span><b>پایه</b><i>یک ابزار کوچک که نفر بعد هم بتواند اجرا کند</i></li>` +
		`<li><span>سال ۲</span><b>عمق</b><i>یک پروژه با اندازه‌گیری و فهرست چیزهایی که شکست خورد</i></li>` +
		`<li><span>سال ۳</span><b>تیم</b><i>یک سرویس یا دستگاه که بدون تو هم جلو می‌رود</i></li>` +
		`<li><span>سال ۴</span><b>تحویل</b><i>یک اثر عمومی و یک جلسه آموزش برای نفر بعد</i></li>` +
		`</ol>` +
		`<a class="text-link" href="` + base + `/roadmap/">نقشه کامل و مسیرهای فرعی ←</a>` +
		`</div>`
}

func homePage(base, cards, chips, eco, search string) string {
	return `<section class="hero">` +
		`<div class="hero-copy">` +
		`<h1>هر سال یک مسیر.<br>هر سال <em>یک خروجی</em>.</h1>` +
		`<p class="hero-lead">` + faNum(len(Paths)) + ` مسیر یادگیری برای دانشجوی مهندسی کامپیوتر، از خط فرمان تا رباتیک. هر مسیر می‌گوید از کجا شروع کنی، چه بسازی و کار کِی تمام است. ثبت‌نام ندارد و همه محتوا آزاد است.</p>` +
		`<div class="hero-actions"><a class="button primary" href="` + base + `/programs/">مسیرها را ببین <span>←</span></a><a class="button ghost" href="` + base + `/quiz/">نمی‌دانم از کجا شروع کنم</a></div>` +
		`</div>` +
		yearsPanel(base) +
		`</section>` +

		`<section class="section" id="paths">` +
		`<div class="section-head"><h2>مسیرها</h2><a class="text-link" href="` + base + `/programs/">همه ` + faNum(len(Paths)) + ` مسیر ←</a></div>` +
		`<p class="section-note">برچسب هر کارت می‌گوید از چه سطحی وارد شوی تا وسط راه گیر نکنی. «طرح آموزشی» یعنی محتوا نوشته شده؛ به معنی تصویب یا زمان‌بندی نیست.</p>` +
		search + chips +
		`<div class="eco-wrap">` + eco + `</div>` +
		`<div class="path-grid" id="path-results">` + cards + `</div>` +
		`<noscript><p class="section-note">برای جست‌وجوی زنده JavaScript لازم است. همه مسیرها در همین صفحه فهرست شده‌اند.</p></noscript>` +
		`</section>` +

		`<section class="section loop-section">` +
		`<div class="section-head"><h2>مسیر چطور جلو می‌رود</h2></div>` +
		`<div class="loop">` +
		`<article><b>۰۱</b><h3>یاد بگیر</h3><p>یک مفهوم، از منبع اصلی. نه از خلاصه‌های دست‌چندم.</p></article>` +
		`<article><b>۰۲</b><h3>بساز</h3><p>تمرینی که روی ماشین خودت اجرا می‌شود. خواندن بدون اجرا حساب نیست.</p></article>` +
		`<article><b>۰۳</b><h3>بسنج</h3><p>تست کن، محدودیت‌ها را بنویس، و بگو چه چیزی کار نکرد.</p></article>` +
		`<article><b>۰۴</b><h3>منتشر کن</h3><p>یک مستند کوتاه تا نفر بعد بدون تو هم بتواند ادامه بدهد.</p></article>` +
		`</div>` +
		`</section>` +

		`<section class="section">` +
		`<div class="section-head"><h2>جامعه‌هایی که می‌شود عضو شد</h2><a class="text-link" href="` + base + `/docs/08-communities/README/">توضیح کامل ←</a></div>` +
		`<p class="section-note">هیچ‌کدام مال SACE نیست و هیچ‌کدام با نام ما عضو نمی‌گیرد. دانشجو به‌عنوان فرد عضو می‌شود؛ این‌ها مقصد پیشنهادی‌اند، نه بیانیه همکاری.</p>` +
		`<ul class="community-list">` +
		`<li><a href="` + base + `/docs/08-communities/startup-fintech/"><b>استارتاپ و فین‌تک</b><span>YC Startup School، Stripe Atlas</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/networking-security/"><b>شبکه و امنیت</b><span>OWASP، PortSwigger Academy</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/ai-agents/"><b>هوش مصنوعی و عامل‌ها</b><span>Hugging Face، MLOps Community</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/research-technology/"><b>پژوهش و فناوری</b><span>arXiv، OpenAlex، Papers with Code</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/iot-robotics/"><b>اینترنت اشیا و رباتیک</b><span>Arduino، ROS Discourse، Hackaday</span></a></li>` +
		`</ul>` +
		`</section>` +

		`<section class="band">` +
		`<div class="band-inner">` +
		`<h2>۲۴ مسیر را نمی‌شود همه را تمام کرد. چهار سال را می‌شود.</h2>` +
		`<p>این درگاه یک فهرست نیست که آدم را سرگردان کند. یک ترتیب است: هر سال یک تعهد اصلی، حداکثر یک مسیر فرعی، و یک خروجی که می‌شود نشانش داد. اگر عقب افتادی، خروجی را کوچک می‌کنیم، نه سال را.</p>` +
		`<a class="button primary" href="` + base + `/roadmap/">نقشه چهارساله <span>←</span></a>` +
		`</div>` +
		`</section>` +

		`<section class="section resources">` +
		`<div class="section-head"><h2>منابع آزاد برای عمیق‌تر شدن</h2></div>` +
		`<p class="section-note">این‌ها مرجع مطالعه‌اند، نه محتوای کپی‌شده. مجوز هر منبع را جدا رعایت کن.</p>` +
		`<div class="resource-list">` +
		`<a href="https://github.com/ossu/computer-science"><b>OSSU Computer Science</b><span>برنامه کامل علوم کامپیوتر ↗</span></a>` +
		`<a href="https://teachyourselfcs.com/"><b>Teach Yourself CS</b><span>راهنمای خودآموزی مبانی ↗</span></a>` +
		`<a href="https://missing.csail.mit.edu/"><b>MIT Missing Semester</b><span>ابزارهایی که هیچ درسی یاد نمی‌دهد ↗</span></a>` +
		`<a href="https://github.com/sindresorhus/awesome"><b>Awesome Lists</b><span>فهرست منابع منتخب متن‌باز ↗</span></a>` +
		`<a href="https://www.open.edu/openlearn/"><b>OpenLearn</b><span>دوره‌های رایگان Open University ↗</span></a>` +
		`</div>` +
		`</section>`
}

func programsPage(base, cards, chips, search string) string {
	return `<section class="page-hero">` +
		`<h1>مسیرها</h1>` +
		`<p class="hero-lead">` + faNum(len(Paths)) + ` مسیر مستقل. بعضی‌ها مخزن و سایت خودشان را دارند، بعضی‌ها طرح آموزشی همین درگاه‌اند. برچسب سطح روی هر کارت نقطه ورود امن را می‌گوید.</p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>کاتالوگ</h2><a class="text-link" href="` + base + `/docs/">اسناد هر مسیر ←</a></div>` +
		search + chips +
		`<div class="path-grid" id="path-results">` + cards + `</div>` +
		`</section>`
}

func workshopsPage(base, newPaths, rows, docs, count string) string {
	return `<section class="page-hero">` +
		`<h1>کارگاه‌هایی که می‌توانیم برگزار کنیم</h1>` +
		`<p class="hero-lead">این فهرست چیزهایی است که ظرفیتش را داریم، نه چیزهایی که تصویب شده. هر مورد یک issue در GitHub دارد و 👍 روی آن یعنی «این را برگزار کن». ` + count + ` پیشنهاد روی میز است و ترتیب اجرا را رأی تعیین می‌کند.</p>` +
		`<p><a class="button primary" href="https://github.com/Shaiinarab/sace-hub/issues">رأی دادن در GitHub <span>←</span></a> <a class="button ghost" href="` + base + `/programs/">دیدن مسیرها</a></p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>مسیرهای تازه</h2></div>` +
		`<p class="section-note">چهار مسیری که تازه اضافه شده‌اند و هر چهارتایشان روی ابزار آزاد و بدون هزینه بنا شده‌اند.</p>` +
		`<div class="path-grid">` + newPaths + `</div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>پیشنهادها</h2></div>` +
		`<p class="section-note">هیچ‌کدام قطعی نیست. مواردی که پیش‌نیاز کمتری دارند زودتر اجرا می‌شوند.</p>` +
		`<div class="tablewrap"><table><thead><tr><th>#</th><th>عنوان</th><th>قالب</th><th>سطح ورود</th><th>چرا این رویداد</th></tr></thead><tbody>` + rows + `</tbody></table></div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>طرح‌های نوشته‌شده</h2></div>` +
		`<div class="doc-list">` + docs + `</div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>رأی‌گیری چطور کار می‌کند</h2></div>` +
		`<div class="sace-links">` +
		`<div class="sace-link"><b>یک issue برای هر رویداد</b><span>هر پیشنهاد issue جدا دارد؛ 👍 یعنی «این را می‌خواهم».</span></div>` +
		`<div class="sace-link"><b>آستانه اجرا</b><span>رویدادی که رأی کافی بگیرد وارد تقویم می‌شود؛ بقیه در فهرست انتظار می‌مانند.</span></div>` +
		`<div class="sace-link"><b>بدون داده شخصی</b><span>رأی در GitHub ثبت می‌شود، نه در فرم این سایت. نتیجه و ظرفیت هر رویداد عمومی اعلام می‌شود.</span></div>` +
		`</div>` +
		`</section>`
}

func docsPage(cards string) string {
	return `<section class="page-hero">` +
		`<h1>اسناد</h1>` +
		`<p class="hero-lead">منشور، نقشه راه، طرح کارگاه‌ها، عملیات، پژوهش و مسیرها. هر صفحه از همان فایل Markdown مخزن ساخته می‌شود؛ اگر جایی این سایت و مخزن با هم فرق داشتند، مخزن درست است.</p>` +
		`</section>` +
		`<section class="section">` + cards + `</section>`
}

func roadmapPage(spine, sideways, ops template.HTML) string {
	return `<section class="doc-hero">` +
		`<h1>نقشه چهارساله</h1>` +
		`<p class="hero-lead">یک تعهد در سال، یک خروجی در سال. مسیر فرعی لایه دوم و اختیاری است: حداکثر یکی در هر سال، و اگر وقت کم شد حذف می‌شود، نه مسیر اصلی.</p>` +
		`</section>` +
		`<article class="prose">` + string(spine) + `</article>` +
		`<section class="section"><div class="section-head"><h2>مسیرهای فرعی</h2></div><article class="prose">` + string(sideways) + `</article></section>` +
		`<section class="section"><div class="section-head"><h2>ترتیب اجرا در ۹۰ روز اول</h2></div><article class="prose">` + string(ops) + `</article></section>`
}

func docPage(base, group, title, body string) string {
	return `<section class="doc-hero">` +
		`<a class="back" href="` + base + `/docs/">← کتابخانه اسناد</a>` +
		`<p class="doc-meta">` + esc(group) + `</p>` +
		`<h1>` + esc(title) + `</h1>` +
		`</section>` +
		`<article class="prose">` + body + `</article>`
}

func terminalPage(base string) string {
	return `<section class="page-hero">` +
		`<h1>این نشانی جابه‌جا شده</h1>` +
		`<p class="hero-lead">مرورگر قدیمی اسناد بازنشسته شد. کتابخانه اسناد جایش را گرفته و همان محتوا را با فهرست گروه‌بندی‌شده نشان می‌دهد.</p>` +
		`<a class="button primary" href="` + base + `/docs/">رفتن به کتابخانه اسناد <span>←</span></a>` +
		`</section>`
}

func notFoundPage(base string) string {
	return `<section class="page-hero">` +
		`<h1>این نشانی وجود ندارد</h1>` +
		`<p class="hero-lead">یا پیوند قدیمی است یا آدرس اشتباه تایپ شده. از فهرست مسیرها شروع کن.</p>` +
		`<a class="button primary" href="` + base + `/programs/">دیدن مسیرها <span>←</span></a>` +
		`</section>`
}

// categoryFa is the display name of a card's field. The English category stays
// in the data so filters and search keep matching it; only the label a student
// reads is translated, because letter-spaced Latin capitals on Persian type
// break the shaping.
var catFa = map[string]string{
	"AI & INTELLIGENCE":                 "هوش مصنوعی",
	"DEVOPS & OPERATIONS":               "دواپس و عملیات",
	"BLOCKCHAIN & DEFI":                 "بلاکچین و دیفای",
	"QUANTITATIVE FINANCE":              "مالی کمی",
	"FINTECH & STARTUPS":                "فین‌تک و استارتاپ",
	"RESEARCH & ACADEMIC SKILLS":        "پژوهش و مهارت آکادمیک",
	"CYBERPSYCHOLOGY & UX":              "روان‌شناسی سایبری و تجربه کاربر",
	"RESEARCH & TECHNOLOGY DEVELOPMENT": "پژوهش و توسعه فناوری",
	"TECHNICAL ENGLISH":                 "انگلیسی تخصصی",
	"QUANTUM COMPUTING":                 "محاسبات کوانتومی",
	"BIOINFORMATICS":                    "بیوانفورماتیک",
	"BIOMEDICAL ENGINEERING":            "مهندسی پزشکی",
	"ELECTRONICS & EMBEDDED":            "الکترونیک و سیستم نهفته",
	"AI & MACHINE LEARNING":             "هوش مصنوعی و یادگیری ماشین",
	"CLOUD & INFRASTRUCTURE":            "ابر و زیرساخت",
	"SOFTWARE":                          "مهندسی نرم‌افزار",
	"INTERACTIVE MEDIA":                 "رسانه تعاملی",
	"EMBEDDED & CONNECTED":              "نهفته و متصل",
	"ROBOTICS":                          "روباتیک",
	"CYBER DEFENSE":                     "دفاع سایبری",
	"SECURITY CHALLENGES":               "چالش‌های امنیتی",
	"NETWORKS & INFRA":                  "شبکه و زیرساخت",
	"OPERATING SYSTEMS":                 "سیستم عامل",
}

func categoryFa(category string) string {
	if fa, ok := catFa[category]; ok {
		return fa
	}
	return category
}

// Documents live as siblings inside a group directory, but are served at
// /docs/<group>/<slug>/. A relative Markdown link therefore has to be rewritten
// at render time or it points at a file that the exporter never publishes.
var relMD = regexp.MustCompile(`href="([^"]+\.md)(#[^"]*)?"`)

func docMarkdown(source, group, slug, base string) template.HTML {
	var buf bytes.Buffer
	if err := md.Convert([]byte(source), &buf); err != nil {
		return template.HTML(`<p>این سند رندر نشد. فایل Markdown را در مخزن ببینید.</p>`)
	}
	html := buf.String()
	html = relMD.ReplaceAllStringFunc(html, func(match string) string {
		parts := relMD.FindStringSubmatch(match)
		target, frag := parts[1], parts[2]
		route, ok := docRoute(group, target)
		if !ok {
			return match
		}
		return `href="` + href(base, route) + frag + `"`
	})
	_ = slug
	return template.HTML(html)
}

// docRoute maps a repo-relative .md link onto the route the exporter writes.
// It returns false for anything outside a known content group, so an external
// path is never silently turned into a 404.
func docRoute(group, target string) (string, bool) {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "/") {
		return "", false
	}
	name := strings.TrimSuffix(path.Base(target), ".md")
	if name == "" || name == "." || name == ".." {
		return "", false
	}
	owner := group
	if strings.Contains(target, "/") {
		segments := strings.Split(path.Clean(target), "/")
		if len(segments) < 2 {
			return "", false
		}
		owner = segments[len(segments)-2]
	}
	for _, known := range groups {
		if known == owner {
			return "/docs/" + owner + "/" + name + "/", true
		}
	}
	return "", false
}
