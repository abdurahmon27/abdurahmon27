package main

import (
	"fmt"
	"html"
	"math"
	"strings"
	"time"
)

const (
	W    = 1000
	sans = `-apple-system,BlinkMacSystemFont,'Segoe UI',Ubuntu,'Helvetica Neue',sans-serif`
	mono = `'JetBrains Mono','SF Mono',Menlo,Consolas,'Liberation Mono',monospace`
)

type theme struct {
	Bg, Panel, Border, Fg, Muted, Accent, Accent2, Accent3 string
	Heat                                                   [5]string
}

type svg struct{ strings.Builder }

func (s *svg) f(format string, a ...any) { fmt.Fprintf(s, format, a...); s.WriteByte('\n') }

func esc(s string) string { return html.EscapeString(s) }

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

func num(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// still is set by -still: every animation drawn at its last frame, for
// screenshots and previews.
var still bool

func open(s *svg, h int, t theme, css string) {
	if still {
		css += "\n*{animation:none!important;opacity:1!important;transform:none!important}"
	}
	s.f(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Abdurahmon's GitHub profile">`, W, h, W, h)
	s.f(`<style>
text{fill:%s}
.m{fill:%s}
@keyframes in{from{opacity:0;transform:translateY(6px)}to{opacity:1;transform:none}}
@keyframes cell{from{opacity:0}to{opacity:1}}
@keyframes blink{50%%{opacity:0}}
@keyframes grow{from{transform:scaleY(0)}to{transform:scaleY(1)}}
.in{opacity:0;animation:in .6s ease-out forwards}
.cur{animation:blink 1s step-end infinite}
%s
@media (prefers-reduced-motion:reduce){*{animation:none!important;opacity:1!important;transform:none!important}}
</style>`, t.Fg, t.Muted, css)
}

// grid places the last-year calendar: one column per week, Sunday on top.
type cellPos struct {
	Day      Day
	Col, Row int
}

func grid(days []Day) (cells []cellPos, months map[int]string, weeks []int) {
	months = map[int]string{}
	col := 0
	for i, d := range days {
		t, _ := time.Parse("2006-01-02", d.Date)
		row := int(t.Weekday())
		if row == 0 && i > 0 {
			col++
		}
		cells = append(cells, cellPos{d, col, row})
		if t.Day() <= 7 && row == 0 {
			months[col] = t.Format("Jan")
		}
		for len(weeks) <= col {
			weeks = append(weeks, 0)
		}
		weeks[col] += d.Count
	}
	return
}

func heatmap(s *svg, d *Data, x, y, cell, gap int, heat [5]string, rx float64, labels bool) int {
	cells, months, weeks := grid(d.Days)
	step := cell + gap
	if labels {
		for c, m := range months {
			if c < len(weeks)-1 {
				s.f(`<text x="%d" y="%d" font-size="11" class="m" font-family="%s">%s</text>`, x+c*step, y-8, sans, m)
			}
		}
	}
	for _, c := range cells {
		s.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="%.1f" fill="%s" style="opacity:0;animation:cell .4s ease-out %dms forwards"><title>%s: %d</title></rect>`,
			x+c.Col*step, y+c.Row*step, cell, cell, rx, heat[c.Day.Level], c.Col*14, c.Day.Date, c.Day.Count)
	}
	return len(weeks) * step
}

func avatar(s *svg, d *Data, id string, x, y, size int, circle bool, stroke string) {
	if d.Avatar == "" {
		return
	}
	r := size / 2
	if circle {
		s.f(`<clipPath id="%s"><circle cx="%d" cy="%d" r="%d"/></clipPath>`, id, x+r, y+r, r)
	} else {
		s.f(`<clipPath id="%s"><rect x="%d" y="%d" width="%d" height="%d" rx="18"/></clipPath>`, id, x, y, size, size)
	}
	s.f(`<image x="%d" y="%d" width="%d" height="%d" href="%s" clip-path="url(#%s)" preserveAspectRatio="xMidYMid slice"/>`, x, y, size, size, d.Avatar, id)
	if stroke != "" {
		if circle {
			s.f(`<circle cx="%d" cy="%d" r="%d" fill="none" stroke="%s" stroke-width="3"/>`, x+r, y+r, r+3, stroke)
		} else {
			s.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="12" fill="none" stroke="%s" stroke-width="2"/>`, x, y, size, size, stroke)
		}
	}
}

func cover(s *svg, t Track, id string, x, y, size int, rx int, fallback string) {
	if t.Cover == "" {
		s.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s"/>`, x, y, size, size, rx, fallback)
		return
	}
	s.f(`<clipPath id="%s"><rect x="%d" y="%d" width="%d" height="%d" rx="%d"/></clipPath>`, id, x, y, size, size, rx)
	s.f(`<image x="%d" y="%d" width="%d" height="%d" href="%s" clip-path="url(#%s)" preserveAspectRatio="xMidYMid slice"/>`, x, y, size, size, t.Cover, id)
}

func stamp(d *Data) string {
	loc, err := time.LoadLocation("Asia/Tashkent")
	if err != nil {
		loc = time.FixedZone("UZT", 5*3600)
	}
	return d.GeneratedAt.In(loc).Format("2 Jan 2006, 15:04") + " Tashkent"
}

// ─────────────────────────────── A · dashboard ───────────────────────────────

func dashboard(d *Data, dark bool) string {
	t := theme{"#1a1b27", "#1f2335", "#2f3350", "#c0caf5", "#737aa2", "#7aa2f7", "#bb9af7", "#9ece6a",
		[5]string{"#24283b", "#2d4a7a", "#3d6bb3", "#5a8de0", "#7aa2f7"}}
	if !dark {
		t = theme{"#ffffff", "#f6f8fa", "#d0d7de", "#1f2328", "#656d76", "#0969da", "#8250df", "#1a7f37",
			[5]string{"#ebedf0", "#b6d5f7", "#6cacef", "#2f81e0", "#0b5cc4"}}
	}
	H := 740
	if d.Music == nil {
		H = 560
	}
	var s svg
	open(&s, H, t, "")
	s.f(`<rect x=".5" y=".5" width="%d" height="%d" rx="16" fill="%s" stroke="%s"/>`, W-1, H-1, t.Bg, t.Border)

	// header
	avatar(&s, d, "av", 40, 36, 96, true, t.Accent)
	s.f(`<g class="in" style="animation-delay:.05s"><text x="164" y="78" font-size="32" font-weight="700" font-family="%s">%s</text>`, sans, esc(d.Name))
	r := roles(d.Company)
	if len(r) > 0 {
		s.f(`<text x="164" y="108" font-size="16" font-family="%s">%s</text>`, sans, esc(r[0]))
	}
	if len(r) > 1 {
		s.f(`<text x="164" y="132" font-size="14" class="m" font-family="%s">%s</text>`, sans, esc(strings.Join(r[1:], " · ")))
	}
	s.f(`</g>`)
	// chips on the right
	chips := []string{"📍 " + d.Location, "🌐 " + d.Website, fmt.Sprintf("👥 %d followers", d.Followers)}
	for i, c := range chips {
		w := len([]rune(c))*7 + 22
		s.f(`<g class="in" style="animation-delay:%.2fs"><rect x="%d" y="%d" width="%d" height="26" rx="13" fill="%s" stroke="%s"/><text x="%d" y="%d" font-size="12.5" font-family="%s" text-anchor="end">%s</text></g>`,
			.1+float64(i)*.08, W-40-w, 40+i*34, w, t.Panel, t.Border, W-40-11, 40+i*34+17, sans, esc(c))
	}

	// stat tiles
	type tile struct {
		v, l, c string
	}
	tiles := []tile{
		{num(d.YearTotal), "contributions · 1 yr", t.Accent},
		{num(d.AllTimeTotal), "all-time contributions", t.Accent2},
		{fmt.Sprintf("%dd", d.CurrentStreak), "current streak", t.Accent3},
		{fmt.Sprintf("%dd", d.LongestStreak), "longest streak", t.Accent3},
		{num(d.YearCommits), "commits · 1 yr", t.Accent},
		{num(d.PRs), "pull requests", t.Accent2},
	}
	tw, gap := 145, 10
	for i, tl := range tiles {
		x := 40 + i*(tw+gap)
		s.f(`<g class="in" style="animation-delay:%.2fs"><rect x="%d" y="172" width="%d" height="78" rx="12" fill="%s" stroke="%s"/>`, .2+float64(i)*.06, x, tw, t.Panel, t.Border)
		s.f(`<text x="%d" y="212" font-size="26" font-weight="700" font-family="%s" style="fill:%s">%s</text>`, x+16, sans, tl.c, tl.v)
		s.f(`<text x="%d" y="234" font-size="12" class="m" font-family="%s">%s</text></g>`, x+16, sans, tl.l)
	}

	// heatmap
	s.f(`<text x="40" y="292" font-size="15" font-weight="600" font-family="%s">%s contributions in the last year</text>`, sans, num(d.YearTotal))
	if d.BusiestDay.Count > 0 {
		bd, _ := time.Parse("2006-01-02", d.BusiestDay.Date)
		s.f(`<text x="%d" y="292" font-size="12.5" class="m" font-family="%s" text-anchor="end">busiest day · %s · %d</text>`, W-40, sans, bd.Format("2 Jan"), d.BusiestDay.Count)
	}
	heatmap(&s, d, 42, 326, 14, 3, t.Heat, 3, true)
	// legend
	lx := W - 40 - 5*17 - 70
	s.f(`<text x="%d" y="466" font-size="11" class="m" font-family="%s">less</text>`, lx, sans)
	for i, c := range t.Heat {
		s.f(`<rect x="%d" y="456" width="12" height="12" rx="3" fill="%s"/>`, lx+30+i*16, c)
	}
	s.f(`<text x="%d" y="466" font-size="11" class="m" font-family="%s">more</text>`, lx+30+5*16+4, sans)

	// languages
	y := 500
	if d.Music != nil {
		s.f(`<line x1="40" y1="%d" x2="%d" y2="%d" stroke="%s"/>`, y-14, W-40, y-14, t.Border)
	}
	s.f(`<text x="40" y="%d" font-size="15" font-weight="600" font-family="%s">What I write · by commits this year</text>`, y+18, sans)
	bx, bw := 40, 420
	if d.Music == nil {
		bw = W - 80
	}
	s.f(`<clipPath id="bar"><rect x="%d" y="%d" width="%d" height="12" rx="6"/></clipPath><g clip-path="url(#bar)">`, bx, y+36, bw)
	x := float64(bx)
	langs := d.Languages
	if len(langs) > 8 {
		langs = langs[:8]
	}
	for _, l := range langs {
		w := l.Share * float64(bw)
		s.f(`<rect x="%.1f" y="%d" width="%.1f" height="12" fill="%s"/>`, x, y+36, w+.5, l.Color)
		x += w
	}
	s.f(`</g>`)
	for i, l := range langs {
		cx := bx + (i%2)*(bw/2)
		cy := y + 76 + (i/2)*26
		s.f(`<g class="in" style="animation-delay:%.2fs"><circle cx="%d" cy="%d" r="5" fill="%s"/><text x="%d" y="%d" font-size="13" font-family="%s">%s</text><text x="%d" y="%d" font-size="13" class="m" font-family="%s" text-anchor="end">%.1f%%</text></g>`,
			.5+float64(i)*.05, cx+5, cy-4, l.Color, cx+18, cy, sans, esc(l.Name), cx+bw/2-24, cy, sans, l.Share*100)
	}

	// music
	if m := d.Music; m != nil {
		mx := 520
		s.f(`<text x="%d" y="%d" font-size="15" font-weight="600" font-family="%s">On repeat · %s</text>`, mx, y+18, sans, esc(trunc(m.Title, 26)))
		s.f(`<text x="%d" y="%d" font-size="12" class="m" font-family="%s" text-anchor="end">%s tracks · Yandex Music</text>`, W-40, y+18, sans, num(m.TrackCount))
		for i, tr := range m.Tracks {
			ty := y + 36 + i*44
			s.f(`<g class="in" style="animation-delay:%.2fs">`, .6+float64(i)*.07)
			cover(&s, tr, fmt.Sprintf("cv%d", i), mx, ty, 36, 6, t.Panel)
			s.f(`<text x="%d" y="%d" font-size="13.5" font-weight="600" font-family="%s">%s</text>`, mx+48, ty+15, sans, esc(trunc(tr.Title, 38)))
			s.f(`<text x="%d" y="%d" font-size="12" class="m" font-family="%s">%s</text>`, mx+48, ty+32, sans, esc(trunc(tr.Artists, 44)))
			s.f(`<text x="%d" y="%d" font-size="12" class="m" font-family="%s" text-anchor="end">%s</text></g>`, W-40, ty+24, mono, tr.Duration)
		}
	}
	s.f(`<text x="%d" y="%d" font-size="10.5" class="m" font-family="%s" text-anchor="middle" opacity=".7">drawn on my own server · %s</text>`, W/2, H-16, sans, stamp(d))
	s.f(`</svg>`)
	return s.String()
}

// ─────────────────────────────── B · terminal ────────────────────────────────

func terminal(d *Data, dark bool) string {
	t := theme{"#0d1117", "#161b22", "#30363d", "#e6edf3", "#7d8590", "#3fb950", "#d2a8ff", "#79c0ff",
		[5]string{"#161b22", "#0e4429", "#006d32", "#26a641", "#39d353"}}
	if !dark {
		t = theme{"#fbfaf6", "#efede6", "#d6d3c7", "#24292f", "#6e7781", "#1a7f37", "#8250df", "#0969da",
			[5]string{"#ebe9e1", "#aceebb", "#4ac26b", "#2da44e", "#116329"}}
	}
	H := 760
	if d.Music == nil {
		H = 600
	}
	var s svg
	open(&s, H, t, `.ln{font-family:`+mono+`;font-size:14px}`)
	s.f(`<rect x=".5" y=".5" width="%d" height="%d" rx="12" fill="%s" stroke="%s"/>`, W-1, H-1, t.Bg, t.Border)
	// window chrome
	s.f(`<path d="M.5 12.5a12 12 0 0 1 12-12h%d a12 12 0 0 1 12 12v24h-%dz" fill="%s"/>`, W-25, W-1, t.Panel)
	s.f(`<line x1="0" y1="36.5" x2="%d" y2="36.5" stroke="%s"/>`, W, t.Border)
	for i, c := range []string{"#ff5f57", "#febc2e", "#28c840"} {
		s.f(`<circle cx="%d" cy="18" r="6" fill="%s"/>`, 22+i*20, c)
	}
	s.f(`<text x="%d" y="23" font-size="12.5" class="m" text-anchor="middle" font-family="%s">%s@github: ~ — zsh</text>`, W/2, mono, d.Login)

	// neofetch block
	avatar(&s, d, "av", 36, 66, 200, false, "")
	prompt := func(x, y int, cmd string, delay float64) {
		s.f(`<text x="%d" y="%d" class="ln in" style="animation-delay:%.2fs"><tspan style="fill:%s">➜</tspan> <tspan style="fill:%s">~</tspan> %s</text>`, x, y, delay, t.Accent, t.Accent3, esc(cmd))
	}
	x := 270
	s.f(`<text x="%d" y="78" class="ln in" font-weight="700"><tspan style="fill:%s">%s</tspan>@<tspan style="fill:%s">github</tspan></text>`, x, t.Accent, d.Login, t.Accent)
	s.f(`<text x="%d" y="98" class="ln m">%s</text>`, x, strings.Repeat("─", len(d.Login)+7))
	r := roles(d.Company)
	langs := []string{}
	for i, l := range d.Languages {
		if i == 4 {
			break
		}
		langs = append(langs, fmt.Sprintf("%s %.0f%%", l.Name, l.Share*100))
	}
	rows := [][2]string{
		{"Name", d.Name},
		{"Work", strings.Join(r[:min(1, len(r))], "")},
		{"Community", strings.Join(r[min(1, len(r)):], " · ")},
		{"Location", d.Location},
		{"Uptime", fmt.Sprintf("%d years on GitHub (since %d)", d.GeneratedAt.Year()-d.Since, d.Since)},
		{"Commits", fmt.Sprintf("%s this year · %s PRs all time", num(d.YearCommits), num(d.PRs))},
		{"Streak", fmt.Sprintf("%d days now · best %d", d.CurrentStreak, d.LongestStreak)},
		{"Languages", strings.Join(langs, " · ")},
		{"OS", "NixOS + Hyprland · zsh"},
		{"Site", d.Website},
	}
	for i, kv := range rows {
		s.f(`<text x="%d" y="%d" class="ln in" style="animation-delay:%.2fs"><tspan style="fill:%s" font-weight="700">%s</tspan><tspan class="m">:</tspan> %s</text>`,
			x, 122+i*21, .1+float64(i)*.06, t.Accent2, kv[0], esc(trunc(kv[1], 76)))
	}
	pal := []string{"#f85149", "#f0883e", "#d29922", "#3fb950", "#58a6ff", "#bc8cff", "#ff7b72", t.Fg}
	for i, c := range pal {
		s.f(`<rect x="%d" y="340" width="28" height="14" fill="%s" class="in" style="animation-delay:.8s"/>`, x+i*28, c)
	}

	// contributions
	prompt(36, 398, fmt.Sprintf("gh contributions --last-year   # %s · all time %s", num(d.YearTotal), num(d.AllTimeTotal)), .9)
	heatmap(&s, d, 38, 432, 13, 4, t.Heat, 2, true)

	if m := d.Music; m != nil {
		prompt(36, 576, fmt.Sprintf("yamu ls %q --top %d", m.Title, len(m.Tracks)), 1.1)
		for i, tr := range m.Tracks {
			y := 604 + i*24
			s.f(`<text x="36" y="%d" class="ln in" style="animation-delay:%.2fs"><tspan style="fill:%s">%s</tspan>  <tspan class="m">%s</tspan>  %s <tspan class="m">— %s</tspan></text>`,
				y, 1.2+float64(i)*.08, t.Accent, map[bool]string{true: "▶", false: " "}[i == 0], tr.Duration, esc(trunc(tr.Title, 40)), esc(trunc(tr.Artists, 36)))
		}
	}
	cy := H - 30
	s.f(`<text x="36" y="%d" class="ln"><tspan style="fill:%s">➜</tspan> <tspan style="fill:%s">~</tspan> <tspan class="cur" style="fill:%s">▋</tspan></text>`, cy, t.Accent, t.Accent3, t.Fg)
	s.f(`<text x="%d" y="%d" font-size="11" class="m" text-anchor="end" font-family="%s">rendered %s</text>`, W-30, cy, mono, stamp(d))
	s.f(`</svg>`)
	return s.String()
}

// ──────────────────────────────── C · poster ─────────────────────────────────

func poster(d *Data, dark bool) string {
	// gruvbox
	t := theme{"#282828", "#32302f", "#504945", "#ebdbb2", "#a89984", "#fe8019", "#fabd2f", "#b8bb26",
		[5]string{"#3c3836", "#79740e", "#98971a", "#b8bb26", "#fabd2f"}}
	if !dark {
		t = theme{"#fbf1c7", "#f2e5bc", "#d5c4a1", "#3c3836", "#7c6f64", "#af3a03", "#b57614", "#79740e",
			[5]string{"#ebdbb2", "#d5c4a1", "#b57614", "#d65d0e", "#af3a03"}}
	}
	H := 660
	var s svg
	open(&s, H, t, `.bar{transform-box:fill-box;transform-origin:bottom;transform:scaleY(0);animation:grow .7s cubic-bezier(.2,.8,.2,1) forwards}`)
	s.f(`<rect width="%d" height="%d" rx="18" fill="%s"/>`, W, H, t.Bg)
	serif := `Georgia,'Iowan Old Style','Times New Roman',serif`

	// masthead
	s.f(`<text x="48" y="64" font-size="13" letter-spacing="4" style="fill:%s" font-family="%s" font-weight="700">%s · SINCE %d</text>`, t.Accent, sans, strings.ToUpper(d.Location), d.Since)
	first, rest, _ := strings.Cut(d.Name, " ")
	s.f(`<text x="44" y="138" font-size="72" font-weight="700" font-family="%s" class="in">%s</text>`, serif, esc(first))
	s.f(`<text x="46" y="184" font-size="34" font-style="italic" class="m in" style="animation-delay:.1s" font-family="%s">%s</text>`, serif, esc(rest))
	rl := roles(d.Company)
	if len(rl) > 2 {
		rl = []string{rl[0], strings.Join(rl[1:], " & ")}
	}
	for i, ro := range rl {
		s.f(`<text x="48" y="%d" font-size="15" font-family="%s" class="in" style="animation-delay:%.2fs">%s</text>`, 222+i*22, sans, .2+float64(i)*.06, esc(ro))
	}
	avatar(&s, d, "av", W-48-150, 44, 150, true, t.Accent2)

	// big numbers
	big := []struct{ v, l string }{
		{num(d.YearTotal), "contributions this year"},
		{num(d.AllTimeTotal), "since " + fmt.Sprint(d.Since)},
		{fmt.Sprint(d.LongestStreak), "day longest streak"},
		{fmt.Sprint(d.CurrentStreak), "day streak right now"},
	}
	for i, b := range big {
		x := 48 + i*228
		s.f(`<g class="in" style="animation-delay:%.2fs"><text x="%d" y="324" font-size="44" font-weight="700" font-family="%s" style="fill:%s">%s</text><text x="%d" y="348" font-size="13" class="m" font-family="%s">%s</text></g>`,
			.3+float64(i)*.08, x, serif, []string{t.Accent, t.Accent2, t.Accent3, t.Fg}[i], b.v, x, sans, b.l)
	}

	// weekly skyline
	_, months, weeks := grid(d.Days)
	peak := 1
	for _, w := range weeks {
		peak = max(peak, w)
	}
	// square-root scale: one huge week should not flatten the other 52
	base, hmax := 506, 110
	bw := float64(W-96) / float64(len(weeks))
	s.f(`<line x1="48" y1="%d.5" x2="%d" y2="%d.5" stroke="%s"/>`, base, W-48, base, t.Border)
	for i, w := range weeks {
		h := math.Sqrt(float64(w)/float64(peak)) * float64(hmax)
		if w > 0 && h < 2 {
			h = 2
		}
		lvl := 1 + int(math.Sqrt(float64(w)/float64(peak))*3.99)
		if w == 0 {
			lvl = 0
		}
		s.f(`<rect class="bar" style="animation-delay:%dms" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s"><title>week %d: %d</title></rect>`,
			400+i*12, 48+float64(i)*bw+1, float64(base)-h, bw-3, h, t.Heat[max(lvl, 1)], i+1, w)
	}
	for c, m := range months {
		s.f(`<text x="%.1f" y="%d" font-size="11" class="m" font-family="%s">%s</text>`, 48+float64(c)*bw, base+18, sans, m)
	}
	s.f(`<text x="%d" y="%d" font-size="11" class="m" text-anchor="end" font-family="%s">contributions per week · peak %d</text>`, W-48, base-hmax-10, sans, peak)

	// languages + music footer row
	fy := 568
	x := 48.0
	lw := 400.0
	for _, l := range d.Languages {
		if l.Share < .03 {
			continue
		}
		w := l.Share * lw
		s.f(`<rect x="%.1f" y="%d" width="%.1f" height="8" fill="%s"/>`, x, fy, w-2, l.Color)
		if w > 46 {
			s.f(`<text x="%.1f" y="%d" font-size="12" font-family="%s">%s</text><text x="%.1f" y="%d" font-size="11" class="m" font-family="%s">%.0f%%</text>`, x, fy+26, sans, esc(l.Name), x, fy+42, sans, l.Share*100)
		}
		x += w
	}
	if m := d.Music; m != nil {
		mx := 500
		s.f(`<text x="%d" y="%d" font-size="11" letter-spacing="2" style="fill:%s" font-weight="700" font-family="%s">ON REPEAT</text>`, mx, fy-8, t.Accent, sans)
		for i, tr := range m.Tracks {
			if i == 4 {
				break
			}
			cx := mx + i*116
			cover(&s, tr, fmt.Sprintf("cv%d", i), cx, fy+4, 34, 4, t.Panel)
			s.f(`<text x="%d" y="%d" font-size="11.5" font-weight="600" font-family="%s">%s</text>`, cx+40, fy+18, sans, esc(trunc(tr.Title, 10)))
			s.f(`<text x="%d" y="%d" font-size="10.5" class="m" font-family="%s">%s</text>`, cx+40, fy+34, sans, esc(trunc(tr.Artists, 11)))
		}
	}
	s.f(`<text x="%d" y="%d" font-size="10.5" class="m" text-anchor="end" font-family="%s" opacity=".8">printed %s</text>`, W-48, H-18, sans, stamp(d))
	s.f(`</svg>`)
	return s.String()
}
