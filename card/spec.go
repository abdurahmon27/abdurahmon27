package main

import (
	"embed"
	"encoding/base64"
	"fmt"
	"math"
	"strings"
	"time"
)

// The fonts travel inside the SVG. GitHub shows the card as an <img>, which
// cannot load anything from outside, and system fonts differ per machine.
//
//go:embed fonts/*.woff2
var fontFS embed.FS

func fontFace(family, file string, weight int) string {
	b, err := fontFS.ReadFile("fonts/" + file)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("@font-face{font-family:'%s';font-weight:%d;src:url(data:font/woff2;base64,%s) format('woff2')}",
		family, weight, base64.StdEncoding.EncodeToString(b))
}

var specStack = "Go,TypeScript,PostgreSQL,Docker,NixOS"

const (
	gro = `'SG',` + sans
	jb  = `'JB',` + mono
	L   = 32 // outer margin
	R   = W - 32
)

type pal struct{ bg, bg1, bg2, line, grid, fg, mut, dim, orange, yellow, green, aqua, blue, purple string }

func gruvbox(dark bool) pal {
	if dark {
		return pal{"#1d2021", "#282828", "#32302f", "#504945", "#32302f", "#ebdbb2", "#a89984", "#7c6f64",
			"#fe8019", "#fabd2f", "#b8bb26", "#8ec07c", "#83a598", "#d3869b"}
	}
	return pal{"#fbf1c7", "#f2e5bc", "#ebdbb2", "#bdae93", "#ebdbb2", "#3c3836", "#665c54", "#928374",
		"#af3a03", "#b57614", "#79740e", "#427b58", "#076678", "#8f3f71"}
}

// spec: the profile as one engineering sheet. Few words, numbers first.
// It is static: no animation, so it reads the same the moment it loads.
func spec(d *Data, dark bool) string {
	p := gruvbox(dark)
	const H = 1018
	var s svg
	s.f(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s — GitHub profile">`, W, H, W, H, esc(d.Name))
	s.f(`<style>%s%s%s%s
text{fill:%s;font-family:%s}
.mut{fill:%s}.dim{fill:%s}
.lbl{font-size:11px;letter-spacing:.14em;fill:%s}
.h{font-family:%s}
</style>`,
		fontFace("SG", "space-grotesk-latin-500-normal.woff2", 500), fontFace("SG", "space-grotesk-latin-700-normal.woff2", 700),
		fontFace("JB", "jetbrains-mono-latin-400-normal.woff2", 400), fontFace("JB", "jetbrains-mono-latin-700-normal.woff2", 700),
		p.fg, jb, p.mut, p.dim, p.mut, gro)

	// ── sheet
	s.f(`<defs>
<pattern id="g" width="40" height="40" patternUnits="userSpaceOnUse"><path d="M40 0H0V40" fill="none" stroke="%s" stroke-width=".7"/></pattern>
<clipPath id="sheet"><rect x="16" y="16" width="%d" height="%d" rx="10"/></clipPath>
</defs>`, p.grid, W-32, H-32)
	s.f(`<rect width="%d" height="%d" rx="20" fill="%s"/>`, W, H, p.bg)
	s.f(`<g clip-path="url(#sheet)"><rect x="16" y="16" width="%d" height="%d" fill="url(#g)"/></g>`, W-32, H-32)
	// ── login
	s.f(`<text x="%d" y="44" class="lbl">%s</text>`, L, d.Login)

	// ── identity
	as := 128
	avatar(&s, d, "av", L+8, 84, as, false, "")
	ix := L + as + 44
	s.f(`<text x="%d" y="146" class="h" font-size="50" font-weight="700" letter-spacing="-1">%s</text>`, ix, esc(d.Name))
	rl := roles(d.Company)
	for i := range rl {
		rl[i] = strings.ReplaceAll(strings.ReplaceAll(rl[i], " at ", " @ "), "@ @", "@ ")
	}
	if len(rl) > 2 { // "… chair @ floss-uz" & "@gofer-uz" → one line
		rl = []string{rl[0], rl[1] + ", " + strings.TrimPrefix(strings.Join(rl[2:], ", "), "@")}
	}
	s.f(`<text x="%d" y="184" font-size="14.5">%s</text>`, ix+2, esc(strings.Join(rl, "  ·  ")))
	s.f(`<text x="%d" y="208" font-size="13.5" class="mut">%s  <tspan class="dim">·</tspan>  <tspan style="fill:%s">%s</tspan></text>`,
		ix+2, esc(strings.ReplaceAll(d.Location, " / ", ", ")), p.aqua, esc(d.Website))

	// ── four readouts
	ry, rh := 252, 104
	rw := (R - L - 3*12) / 4
	_, months, weeks := grid(d.Days)
	type readout struct {
		label, value, unit, note, color string
		viz                             func(x, y int)
	}
	ro := []readout{
		{"CONTRIBUTIONS", num(d.YearTotal), "", "past year", p.orange, func(x, y int) {
			spark(&s, weeks[max(0, len(weeks)-12):], x, y, 70, 26, p.orange)
		}},
		{"STREAK", fmt.Sprint(d.CurrentStreak), "days", fmt.Sprintf("best %d", d.LongestStreak), p.green, func(x, y int) {
			gauge(&s, float64(d.CurrentStreak)/float64(max(1, d.LongestStreak)), x, y+10, 70, p.green, p.bg2)
		}},
		{"COMMITS", num(d.YearCommits), "", "past year", p.yellow, nil},
		{"PULL REQUESTS", num(d.PRs), "", fmt.Sprintf("%d merged", d.MergedPRs), p.purple, nil},
	}
	for i, r := range ro {
		x := L + i*(rw+12)
		s.f(`<g>`)
		s.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="14" fill="%s"/>`, x, ry, rw, rh, p.bg1)
		s.f(`<text x="%d" y="%d" class="lbl">%s</text>`, x+18, ry+26, r.label)
		s.f(`<text x="%d" y="%d" class="h" font-size="38" font-weight="700" style="fill:%s">%s<tspan class="mut" font-size="15" font-weight="500"> %s</tspan></text>`, x+17, ry+70, r.color, r.value, r.unit)
		s.f(`<text x="%d" y="%d" font-size="11.5" class="dim">%s</text>`, x+18, ry+92, r.note)
		if r.viz != nil {
			r.viz(x+rw-88, ry+48)
		}
		s.f(`</g>`)
	}

	// ── weekly throughput
	fy := 384
	panel(&s, L, fy, R-L, 232, "WEEKLY THROUGHPUT", p.bg1, p.line, p.orange)
	cx0, cx1 := L+20, R-20
	base, hmax := fy+192, 124
	peak, pi := 1, 0
	for i, w := range weeks {
		if w > peak {
			peak, pi = w, i
		}
	}
	// √ scale: one huge week should not flatten the other 52
	yOf := func(v float64) float64 { return float64(base) - math.Sqrt(v/float64(peak))*float64(hmax) }
	for _, f := range []float64{.5, 1} {
		y := float64(base) - f*float64(hmax)
		s.f(`<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="%s" stroke-dasharray="2 5"/>`, cx0, y, cx1, y, p.line)
	}
	bw := float64(cx1-cx0) / float64(len(weeks))
	for i, w := range weeks {
		h := float64(base) - yOf(float64(w))
		if w > 0 && h < 2 {
			h = 2
		}
		col, op := p.yellow, ".7"
		if i == pi {
			col, op = p.orange, "1"
		}
		s.f(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s" opacity="%s"><title>%d</title></rect>`,
			float64(cx0)+float64(i)*bw+1.5, float64(base)-h, bw-3, h, col, op, w)
	}
	for c, m := range months {
		if c >= len(weeks)-2 {
			continue
		}
		s.f(`<text x="%.1f" y="%d" font-size="10.5" class="dim">%s</text>`, float64(cx0)+float64(c)*bw+2, base+20, strings.ToUpper(m))
	}

	// ── weekday + languages
	by, ph := 644, 196
	w2 := 372
	panel(&s, L, by, w2, ph, "BY WEEKDAY", p.bg1, p.line, p.orange)
	var wd [7]int
	for _, day := range d.Days[max(0, len(d.Days)-365):] {
		t, _ := time.Parse("2006-01-02", day.Date)
		wd[t.Weekday()] += day.Count
	}
	wmax := 1
	for _, v := range wd {
		wmax = max(wmax, v)
	}
	gx, gw := L+20, (w2-40)/7
	for i, k := range []int{1, 2, 3, 4, 5, 6, 0} {
		h := float64(wd[k]) / float64(wmax) * 104
		x := gx + i*gw
		col, op := p.blue, ".75"
		if wd[k] == wmax {
			col, op = p.orange, "1"
		}
		s.f(`<rect x="%d" y="%.1f" width="%d" height="%.1f" rx="4" fill="%s" opacity="%s"><title>%d</title></rect>`, x+7, float64(by+160)-h, gw-14, h, col, op, wd[k])
		s.f(`<text x="%d" y="%d" font-size="10.5" class="dim" text-anchor="middle">%s</text>`, x+gw/2, by+180, "SMTWTFS"[k:k+1])
	}

	lx := L + w2 + 12
	lw := R - lx
	panel(&s, lx, by, lw, ph, "LANGUAGES", p.bg1, p.line, p.orange)
	langs := d.Languages
	if len(langs) > 5 {
		langs = langs[:5]
	}
	for i, l := range langs {
		y := by + 70 + i*26
		bar := float64(lw - 220)
		s.f(`<text x="%d" y="%d" font-size="13">%s</text>`, lx+20, y, esc(l.Name))
		s.f(`<rect x="%d" y="%d" width="%.0f" height="6" rx="3" fill="%s"/>`, lx+130, y-7, bar, p.bg2)
		s.f(`<rect x="%d" y="%d" width="%.1f" height="6" rx="3" fill="%s"/>`, lx+130, y-7, l.Share/langs[0].Share*bar, l.Color)
		s.f(`<text x="%d" y="%d" font-size="12" class="mut" text-anchor="end">%.0f%%</text>`, R-20, y, l.Share*100)
	}

	// ── selected builds: name, language, stars — nothing else
	ty := 868
	rows := min(len(d.Projects), 4)
	cw := (R - L - 3*12) / 4
	for i, pr := range d.Projects[:rows] {
		x := L + i*(cw+12)
		s.f(`<g><rect x="%d" y="%d" width="%d" height="64" rx="14" fill="%s"/>`, x, ty, cw, p.bg1)
		s.f(`<text x="%d" y="%d" font-size="13.5" font-weight="700" style="fill:%s">%s</text>`, x+16, ty+27, p.yellow, esc(trunc(pr.Name, 22)))
		if pr.Lang != "" {
			s.f(`<circle cx="%d" cy="%d" r="4" fill="%s"/><text x="%d" y="%d" font-size="11.5" class="mut">%s</text>`, x+20, ty+45, pr.LangColor, x+30, ty+49, esc(pr.Lang))
		}
		if pr.Stars > 0 {
			s.f(`<text x="%d" y="%d" font-size="11.5" text-anchor="end" style="fill:%s">★ %d</text>`, x+cw-16, ty+49, p.yellow, pr.Stars)
		}
		s.f(`</g>`)
	}

	// ── footer
	fy2 := H - 40
	x := L
	for _, t := range strings.Split(specStack, ",") {
		w := len(t)*8 + 18
		s.f(`<rect x="%d" y="%d" width="%d" height="22" rx="11" fill="%s"/><text x="%d" y="%d" font-size="11.5" class="mut">%s</text>`, x, fy2-15, w, p.bg1, x+9, fy2, esc(t))
		x += w + 6
	}
	s.f(`<text x="%d" y="%d" font-size="11" class="dim" text-anchor="end">updated %s</text>`, R, fy2, strings.ToLower(stamp(d)))
	s.f(`</svg>`)
	return s.String()
}

func panel(s *svg, x, y, w, h int, title, bg, line, accent string) {
	s.f(`<rect x="%d" y="%d" width="%d" height="%d" rx="14" fill="%s"/>`, x, y, w, h, bg)
	s.f(`<text x="%d" y="%d" class="lbl" font-weight="700" style="fill:%s">%s</text>`, x+20, y+29, accent, title)
}

// bracket draws viewfinder corners around a box.
func bracket(s *svg, x, y, w, h, l int, c string) {
	o := 7
	x, y, w, h = x-o, y-o, w+2*o, h+2*o
	s.f(`<path d="M%d %dv-%dh%d M%d %dh%dv%d M%d %dv%dh-%d M%d %dh-%dv-%d" fill="none" stroke="%s" stroke-width="2"/>`,
		x, y+l, l, l, x+w-l, y, l, l, x+w, y+h-l, l, l, x+l, y+h, l, l, c)
}

func spark(s *svg, v []int, x, y, w, h int, c string) {
	m := 1
	for _, n := range v {
		m = max(m, n)
	}
	var lx, ly float64
	var pts []string
	for i, n := range v {
		lx = float64(x) + float64(i)*float64(w)/float64(max(1, len(v)-1))
		ly = float64(y+h) - math.Sqrt(float64(n)/float64(m))*float64(h)
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", lx, ly))
	}
	s.f(`<polyline points="%s" fill="none" stroke="%s" stroke-width="1.6" stroke-linejoin="round"/><circle cx="%.1f" cy="%.1f" r="2.5" fill="%s"/>`, strings.Join(pts, " "), c, lx, ly, c)
}

func gauge(s *svg, f float64, x, y, w int, c, bg string) {
	f = math.Min(1, math.Max(0, f))
	s.f(`<rect x="%d" y="%d" width="%d" height="6" rx="3" fill="%s"/><rect x="%d" y="%d" width="%.1f" height="6" rx="3" fill="%s"/>`, x, y, w, bg, x, y, f*float64(w), c)
}
