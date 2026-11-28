// Command card draws the whole GitHub profile as one SVG.
//
//	GITHUB_TOKEN=… card -music ../music.json -out ../card   # fetch + render
//	card -data data.json -variant terminal -out preview      # re-render, no network
//
// It writes <out>-dark.svg and <out>-light.svg; the README picks one with
// <picture> and prefers-color-scheme.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // the box may not have Asia/Tashkent
)

func main() {
	login := flag.String("login", "abdurahmon27", "GitHub login")
	musicPath := flag.String("music", "", "yamu music.json (optional)")
	projects := flag.String("projects", "yamu,ios-on-nixos,go-backend-uz,haywan-nix", "repos to feature, in order")
	tracks := flag.Int("tracks", 4, "tracks to show")
	dataIn := flag.String("data", "", "render from a saved data.json instead of fetching")
	dataOut := flag.String("save-data", "", "also write the fetched data here")
	variant := flag.String("variant", "dashboard", "dashboard | terminal | poster")
	name := flag.String("name", "Abdurahmon Mamadiyorov", "display name (GitHub's is just the first name)")
	skip := flag.String("skip-langs", "MDX,Markdown,HTML,CSS,SCSS", "languages left out of the bar: content, not code")
	out := flag.String("out", "card", "output: <out>.svg, or <out>-dark.svg + <out>-light.svg with -theme both")
	themeMode := flag.String("theme", "tashkent", "tashkent: one card, light by day and dark by night in Tashkent | both | dark | light")
	dayFrom := flag.Int("day-from", 7, "Tashkent hour the light card starts")
	dayTo := flag.Int("day-to", 19, "Tashkent hour the dark card starts")
	flag.BoolVar(&still, "still", false, "no animation (for previews)")
	flag.Parse()

	var d *Data
	if *dataIn != "" {
		b, err := os.ReadFile(*dataIn)
		if err != nil {
			log.Fatal(err)
		}
		d = new(Data)
		if err := json.Unmarshal(b, d); err != nil {
			log.Fatal(err)
		}
	} else {
		token := os.Getenv("GITHUB_TOKEN")
		if token == "" {
			log.Fatal("GITHUB_TOKEN is not set")
		}
		var err error
		if d, err = fetchGitHub(token, *login); err != nil {
			log.Fatal(err)
		}
		if d.Projects, err = fetchProjects(token, *login, strings.Split(*projects, ",")); err != nil {
			log.Fatal(err)
		}
		if *musicPath != "" {
			if m, err := readMusic(*musicPath, *tracks); err != nil {
				log.Printf("music skipped: %v", err) // a card without music beats no card
			} else {
				d.Music = m
			}
		}
	}
	if *dataOut != "" {
		b, _ := json.MarshalIndent(d, "", "  ")
		if err := os.WriteFile(*dataOut, b, 0o644); err != nil {
			log.Fatal(err)
		}
	}

	if *name != "" {
		d.Name = *name
	}
	d.Languages = dropLanguages(d.Languages, strings.Split(*skip, ","))

	render, ok := variants[*variant]
	if !ok {
		log.Fatalf("unknown variant %q", *variant)
	}
	write := func(name string, dark bool) {
		svg := render(d, dark)
		if err := os.WriteFile(name, []byte(svg), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s  %s  %d KB\n", name, map[bool]string{true: "dark", false: "light"}[dark], len(svg)/1024)
	}
	switch *themeMode {
	case "tashkent":
		// The card follows the sun in Tashkent, not the viewer's settings:
		// whoever opens the profile sees what time it is here.
		h := time.Now().In(tashkent()).Hour()
		write(*out+".svg", h < *dayFrom || h >= *dayTo)
	case "dark", "light":
		write(*out+".svg", *themeMode == "dark")
	case "both":
		write(*out+"-dark.svg", true)
		write(*out+"-light.svg", false)
	default:
		log.Fatalf("unknown -theme %q", *themeMode)
	}
}

func tashkent() *time.Location {
	if loc, err := time.LoadLocation("Asia/Tashkent"); err == nil {
		return loc
	}
	return time.FixedZone("UZT", 5*3600) // no tzdata on the box: Uzbekistan has no DST
}

var variants = map[string]func(*Data, bool) string{
	"dashboard": dashboard,
	"terminal":  terminal,
	"spec":      spec,
	"poster":    poster,
}

// shortCompany turns "SWE at dona.uz & Gopher Uzbekistan chair at @floss-uz & @gofer-uz"
// into its parts, so each variant can lay them out its own way.
func roles(company string) []string {
	var out []string
	for _, p := range strings.Split(company, "&") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// dropLanguages removes the skipped ones and spreads their share over the rest.
func dropLanguages(ls []Language, skip []string) []Language {
	var out []Language
	var sum float64
	for _, l := range ls {
		drop := false
		for _, s := range skip {
			drop = drop || strings.EqualFold(strings.TrimSpace(s), l.Name)
		}
		if !drop {
			out = append(out, l)
			sum += l.Share
		}
	}
	for i := range out {
		out[i].Share /= sum
	}
	return out
}
