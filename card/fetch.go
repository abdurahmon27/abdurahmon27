package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// Data is everything the card draws. It is fetched once, can be saved as
// JSON, and every variant renders from it — so a design change never needs
// the network.
type Data struct {
	GeneratedAt time.Time `json:"generatedAt"`
	Login       string    `json:"login"`
	Name        string    `json:"name"`
	Company     string    `json:"company"`
	Location    string    `json:"location"`
	Website     string    `json:"website"`
	Avatar      string    `json:"avatar"` // data: URI
	Followers   int       `json:"followers"`
	Since       int       `json:"since"` // year the account was made

	YearTotal     int `json:"yearTotal"`    // contributions, last 365 days
	AllTimeTotal  int `json:"allTimeTotal"` // every year summed
	YearCommits   int `json:"yearCommits"`  // public + private commits, last 365 days
	PRs           int `json:"prs"`          // pull requests opened, all time
	Reviews       int `json:"reviews"`      // PR reviews, last 365 days
	Stars         int `json:"stars"`        // stars on owned repos
	PublicRepos   int `json:"publicRepos"`
	CurrentStreak int `json:"currentStreak"`
	LongestStreak int `json:"longestStreak"`
	BusiestDay    Day `json:"busiestDay"`

	Days      []Day      `json:"days"`      // last-year calendar, oldest first, Sunday-aligned
	Languages []Language `json:"languages"` // weighted by what was committed this year

	Music *Music `json:"music,omitempty"`

	MergedPRs    int       `json:"mergedPRs"`
	ReposTouched int       `json:"reposTouched"` // repos committed to, last 365 days
	Orgs         []string  `json:"orgs"`
	Projects     []Project `json:"projects"`
	Years        []Year    `json:"years"` // contributions per calendar year, oldest first
}

type Year struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

type Project struct {
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Lang      string `json:"lang"`
	LangColor string `json:"langColor"`
	Stars     int    `json:"stars"`
	Forks     int    `json:"forks"`
	Pushed    string `json:"pushed"` // YYYY-MM-DD
}

type Day struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
	Level int    `json:"level"` // 0..4, GitHub's own quartiles
}

type Language struct {
	Name  string  `json:"name"`
	Color string  `json:"color"`
	Share float64 `json:"share"` // 0..1
}

type Music struct {
	Title      string  `json:"title"`
	URL        string  `json:"url"`
	TrackCount int     `json:"trackCount"`
	Tracks     []Track `json:"tracks"`
}

type Track struct {
	Title    string `json:"title"`
	Artists  string `json:"artists"`
	Duration string `json:"duration"`
	Cover    string `json:"cover"` // data: URI
}

const gql = "https://api.github.com/graphql"

func query(token, q string, vars map[string]any, out any) error {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	req, _ := http.NewRequest("POST", gql, bytes.NewReader(body))
	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("User-Agent", "profile-card")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		return fmt.Errorf("github %d: %s", res.StatusCode, raw)
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	if len(env.Errors) > 0 {
		return fmt.Errorf("github: %s", env.Errors[0].Message)
	}
	return json.Unmarshal(env.Data, out)
}

type calendar struct {
	TotalContributions int `json:"totalContributions"`
	Weeks              []struct {
		ContributionDays []struct {
			Date              string `json:"date"`
			ContributionCount int    `json:"contributionCount"`
			ContributionLevel string `json:"contributionLevel"`
		} `json:"contributionDays"`
	} `json:"weeks"`
}

func (c calendar) days() []Day {
	levels := map[string]int{"NONE": 0, "FIRST_QUARTILE": 1, "SECOND_QUARTILE": 2, "THIRD_QUARTILE": 3, "FOURTH_QUARTILE": 4}
	var out []Day
	for _, w := range c.Weeks {
		for _, d := range w.ContributionDays {
			out = append(out, Day{d.Date, d.ContributionCount, levels[d.ContributionLevel]})
		}
	}
	return out
}

const mainQuery = `query($login:String!){
  user(login:$login){
    login name company location websiteUrl avatarUrl(size:256) createdAt
    followers{totalCount}
    pullRequests{totalCount}
    merged:pullRequests(states:MERGED){totalCount}
    organizations(first:10){nodes{login}}
    repositories(first:100, ownerAffiliations:OWNER, isFork:false, privacy:PUBLIC){
      totalCount nodes{stargazerCount}
    }
    contributionsCollection{
      contributionYears
      totalCommitContributions restrictedContributionsCount
      totalPullRequestReviewContributions
      contributionCalendar{totalContributions weeks{contributionDays{date contributionCount contributionLevel}}}
      commitContributionsByRepository(maxRepositories:100){
        contributions{totalCount}
        repository{languages(first:8, orderBy:{field:SIZE, direction:DESC}){totalSize edges{size node{name color}}}}
      }
    }
  }
}`

func fetchGitHub(token, login string) (*Data, error) {
	var r struct {
		User struct {
			Login, Name, Company, Location, WebsiteUrl, AvatarUrl string
			CreatedAt                                             time.Time
			Followers, PullRequests, Merged                       struct{ TotalCount int }
			Organizations                                         struct{ Nodes []struct{ Login string } }
			Repositories                                          struct {
				TotalCount int
				Nodes      []struct{ StargazerCount int }
			}
			ContributionsCollection struct {
				ContributionYears                   []int
				TotalCommitContributions            int
				RestrictedContributionsCount        int
				TotalPullRequestReviewContributions int
				ContributionCalendar                calendar
				CommitContributionsByRepository     []struct {
					Contributions struct{ TotalCount int }
					Repository    struct {
						Languages struct {
							TotalSize int
							Edges     []struct {
								Size int
								Node struct{ Name, Color string }
							}
						}
					}
				}
			}
		}
	}
	if err := query(token, mainQuery, map[string]any{"login": login}, &r); err != nil {
		return nil, err
	}
	u := r.User
	cc := u.ContributionsCollection
	d := &Data{
		GeneratedAt: time.Now(),
		Login:       u.Login, Name: u.Name, Company: u.Company, Location: u.Location,
		Website: u.WebsiteUrl, Followers: u.Followers.TotalCount, Since: u.CreatedAt.Year(),
		YearTotal:   cc.ContributionCalendar.TotalContributions,
		YearCommits: cc.TotalCommitContributions + cc.RestrictedContributionsCount,
		PRs:         u.PullRequests.TotalCount,
		Reviews:     cc.TotalPullRequestReviewContributions,
		PublicRepos: u.Repositories.TotalCount,
		Days:        cc.ContributionCalendar.days(),
	}
	d.MergedPRs = u.Merged.TotalCount
	d.ReposTouched = len(cc.CommitContributionsByRepository)
	for _, o := range u.Organizations.Nodes {
		d.Orgs = append(d.Orgs, o.Login)
	}
	for _, n := range u.Repositories.Nodes {
		d.Stars += n.StargazerCount
	}

	// Languages: each repo's byte split, weighted by how many commits went
	// into it this year — so it shows what is being written now, private work
	// included, not what happens to be biggest on disk.
	weight := map[string]float64{}
	color := map[string]string{}
	for _, c := range cc.CommitContributionsByRepository {
		l := c.Repository.Languages
		if l.TotalSize == 0 {
			continue
		}
		for _, e := range l.Edges {
			weight[e.Node.Name] += float64(c.Contributions.TotalCount) * float64(e.Size) / float64(l.TotalSize)
			color[e.Node.Name] = e.Node.Color
		}
	}
	var sum float64
	for _, w := range weight {
		sum += w
	}
	for n, w := range weight {
		if w/sum >= 0.01 {
			d.Languages = append(d.Languages, Language{n, color[n], w / sum})
		}
	}
	sort.Slice(d.Languages, func(i, j int) bool { return d.Languages[i].Share > d.Languages[j].Share })

	// Every year's calendar, for the all-time total and the streaks.
	var all []Day
	for _, y := range cc.ContributionYears {
		var yr struct {
			User struct {
				ContributionsCollection struct{ ContributionCalendar calendar }
			}
		}
		from := fmt.Sprintf("%d-01-01T00:00:00Z", y)
		to := fmt.Sprintf("%d-12-31T23:59:59Z", y)
		q := `query($login:String!,$from:DateTime!,$to:DateTime!){user(login:$login){contributionsCollection(from:$from,to:$to){contributionCalendar{totalContributions weeks{contributionDays{date contributionCount contributionLevel}}}}}}`
		if err := query(token, q, map[string]any{"login": login, "from": from, "to": to}, &yr); err != nil {
			return nil, err
		}
		c := yr.User.ContributionsCollection.ContributionCalendar
		d.AllTimeTotal += c.TotalContributions
		d.Years = append([]Year{{y, c.TotalContributions}}, d.Years...)
		all = append(all, c.days()...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Date < all[j].Date })
	d.CurrentStreak, d.LongestStreak = streaks(all, time.Now().Format("2006-01-02"))
	for _, day := range d.Days {
		if day.Count > d.BusiestDay.Count {
			d.BusiestDay = day
		}
	}

	if av, err := dataURI(u.AvatarUrl); err == nil {
		d.Avatar = av
	}
	return d, nil
}

// streaks counts runs of days with at least one contribution. Today not
// having one yet does not break the current streak — the day is not over.
func streaks(days []Day, today string) (current, longest int) {
	run := 0
	for _, d := range days {
		if d.Date > today {
			break
		}
		if d.Count > 0 {
			run++
			longest = max(longest, run)
		} else if d.Date != today {
			run = 0
		}
	}
	return run, longest
}

func dataURI(url string) (string, error) {
	res, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("%s: %d", url, res.StatusCode)
	}
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	ct := res.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		ct = http.DetectContentType(b)
	}
	return "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}

// readMusic takes the JSON yamu writes. Covers come down at 100x100 — they
// are drawn at 40px, and each one is inlined into the SVG.
func readMusic(path string, limit int) (*Music, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var y struct {
		Playlist struct {
			Title      string
			URL        string
			TrackCount int
			Tracks     []struct {
				Title, Artists, Cover string
				DurationMs            int
			}
		}
	}
	if err := json.Unmarshal(b, &y); err != nil {
		return nil, err
	}
	m := &Music{Title: y.Playlist.Title, URL: y.Playlist.URL, TrackCount: y.Playlist.TrackCount}
	for i, t := range y.Playlist.Tracks {
		if i == limit {
			break
		}
		s := t.DurationMs / 1000
		tr := Track{Title: t.Title, Artists: t.Artists, Duration: fmt.Sprintf("%d:%02d", s/60, s%60)}
		if t.Cover != "" {
			if c, err := dataURI(strings.Replace(t.Cover, "400x400", "100x100", 1)); err == nil {
				tr.Cover = c
			}
		}
		m.Tracks = append(m.Tracks, tr)
	}
	return m, nil
}

// fetchProjects reads the repos to feature, in the order given.
func fetchProjects(token, login string, names []string) ([]Project, error) {
	var out []Project
	for _, n := range names {
		var r struct {
			Repository *struct {
				Name, Description string
				StargazerCount    int
				ForkCount         int
				PushedAt          time.Time
				PrimaryLanguage   *struct{ Name, Color string }
			}
		}
		q := `query($o:String!,$n:String!){repository(owner:$o,name:$n){name description stargazerCount forkCount pushedAt primaryLanguage{name color}}}`
		if err := query(token, q, map[string]any{"o": login, "n": n}, &r); err != nil {
			return nil, err
		}
		if r.Repository == nil {
			continue
		}
		p := Project{Name: r.Repository.Name, Desc: r.Repository.Description, Stars: r.Repository.StargazerCount,
			Forks: r.Repository.ForkCount, Pushed: r.Repository.PushedAt.Format("2006-01-02")}
		if l := r.Repository.PrimaryLanguage; l != nil {
			p.Lang, p.LangColor = l.Name, l.Color
		}
		out = append(out, p)
	}
	return out, nil
}
