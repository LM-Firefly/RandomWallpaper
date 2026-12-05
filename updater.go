package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const repo = "LM-Firefly/RandomWallpaper"

type updateResult struct {
	UpToDate      bool
	LatestVersion string
	ReleaseURL    string
	Prerelease    bool
}

func checkUpdate() (updateResult, error) {
	if v, u, p, err := checkAPI(); err == nil {
		logDebug("update", "api latest=%s", v)
		return updateResult{UpToDate: !isNewer(v, version), LatestVersion: v, ReleaseURL: u, Prerelease: p}, nil
	}
	logDebug("update", "api unavailable, falling back to atom")
	v, u, err := checkAtom()
	if err != nil {
		logWarn("update", "atom: %v", err)
		return updateResult{}, err
	}
	logDebug("update", "atom latest=%s", v)
	return updateResult{UpToDate: v == "" || !isNewer(v, version), LatestVersion: v, ReleaseURL: u}, nil
}

func checkAPI() (string, string, bool, error) {
	var rels []struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		Name        string `json:"name"`
		Prerelease  bool   `json:"prerelease"`
		Draft       bool   `json:"draft"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	err := getJSON("https://api.github.com/repos/"+repo+"/releases?per_page=10",
		map[string]string{"Accept": "application/vnd.github+json"}, &rels)
	if err != nil {
		return "", "", false, err
	}
	var best *int
	for i := range rels {
		if rels[i].Draft {
			continue
		}
		if best == nil || rels[i].PublishedAt > rels[*best].PublishedAt {
			best = &i
		}
	}
	if best == nil {
		return "", "", false, fmt.Errorf("no releases")
	}
	r := rels[*best]
	v := extractVersion(r.TagName)
	if v == "" {
		for _, a := range r.Assets {
			if v = extractVersion(a.Name); v != "" {
				break
			}
		}
	}
	if v == "" {
		v = extractVersion(r.Name)
	}
	u := r.HTMLURL
	if u == "" {
		u = "https://github.com/" + repo + "/releases"
	}
	return v, u, r.Prerelease, nil
}

func checkAtom() (string, string, error) {
	b, err := httpGet("https://github.com/"+repo+"/releases.atom", nil)
	if err != nil {
		return "", "", err
	}
	xml := string(b)
	entry := regexp.MustCompile(`(?s)<entry>.*?</entry>`).FindString(xml)
	if entry == "" {
		return "", "", fmt.Errorf("no releases")
	}
	href := ""
	if m := regexp.MustCompile(`<link[^>]*rel="alternate"[^>]*href="([^"]+)"`).FindStringSubmatch(entry); m != nil {
		href = m[1]
	}
	tag := ""
	if m := regexp.MustCompile(`/releases/tag/([^/?#]+)`).FindStringSubmatch(href); m != nil {
		tag = m[1]
	}
	title := ""
	if m := regexp.MustCompile(`<title>([^<]*)</title>`).FindStringSubmatch(entry); m != nil {
		title = m[1]
	}
	v := extractVersion(tag)
	if v == "" {
		v = extractVersion(title)
	}
	if v == "" && tag != "" {
		if ab, err := httpGet("https://github.com/"+repo+"/releases/expanded_assets/"+tag, nil); err == nil {
			for _, m := range regexp.MustCompile(`[A-Za-z0-9._-]+\.(?:zip|exe|msi)`).FindAllString(string(ab), -1) {
				if v = extractVersion(m); v != "" {
					break
				}
			}
		}
	}
	u := href
	if u == "" {
		u = "https://github.com/" + repo + "/releases"
	}
	return v, u, nil
}

func extractVersion(s string) string {
	if m := regexp.MustCompile(`\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?`).FindString(s); m != "" {
		return m
	}
	return ""
}

func isNewer(latest, current string) bool {
	a := parseVer(latest)
	b := parseVer(current)
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func parseVer(v string) []int {
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	var out []int
	for _, p := range strings.FieldsFunc(v, func(r rune) bool { return r == '.' || r == '-' || r == '+' || r == '_' }) {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}
