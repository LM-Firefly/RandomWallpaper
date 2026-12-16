package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const ua = "RandomWallpaperWindows/0.3.2"

func httpGet(u string, hdr map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 120 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logDebug("http", "GET %s: %v", u, err)
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		logDebug("http", "GET %s: HTTP %d", u, res.StatusCode)
		return nil, fmt.Errorf("HTTP %d for %s", res.StatusCode, u)
	}
	return io.ReadAll(res.Body)
}

func getJSON(u string, hdr map[string]string, v interface{}) error {
	b, err := httpGet(u, hdr)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func absURL(raw, base string) string {
	n := strings.Trim(strings.TrimSpace(raw), "'\"")
	n = strings.ReplaceAll(n, "\\/", "/")
	if n == "" {
		return ""
	}
	if strings.HasPrefix(n, "//") {
		return "https:" + n
	}
	if strings.HasPrefix(n, "http://") || strings.HasPrefix(n, "https://") {
		return n
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	r, err := b.Parse(n)
	if err != nil {
		return ""
	}
	return r.String()
}

func fileName(u string) string {
	clean := strings.SplitN(u, "?", 2)[0]
	parts := strings.Split(clean, "/")
	name := parts[len(parts)-1]
	if name == "" {
		return "image"
	}
	return name
}

func makeEntry(author *string, sourceName, u string) HistoryEntry {
	ts := time.Now().UnixMilli()
	name := fileName(u)
	safe := strings.Map(func(r rune) rune {
		if strings.ContainsRune("<>:\"/\\|?*", r) {
			return '_'
		}
		return r
	}, name)
	src := sourceName
	link := u
	return HistoryEntry{
		Timestamp: ts,
		ID:        fmt.Sprintf("%d_%s", ts, name),
		Name:      &name,
		Path:      filepath.Join(cacheDir(), fmt.Sprintf("%d_%s", ts, safe)),
		Source: SourceInfo{
			Author: author, Source: &src,
			ImageDownloadURL: u, ImageLinkURL: &link,
		},
	}
}

func pushUnique(out *[]HistoryEntry, blocked []string, e HistoryEntry, count int) {
	if len(*out) >= count {
		return
	}
	for _, b := range blocked {
		if b == fileName(e.Source.ImageDownloadURL) {
			return
		}
	}
	for _, x := range *out {
		if x.Source.ImageDownloadURL == e.Source.ImageDownloadURL {
			return
		}
	}
	*out = append(*out, e)
}

func shuffleStr(s []string) {
	rand.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
}

func requestSources(src SourceMeta, count int) ([]HistoryEntry, error) {
	cfg := src.Config
	if cfg == nil {
		cfg = map[string]interface{}{}
	}
	blocked := src.BlockedImages
	name := src.Name
	if name == "" {
		name = src.Type.Label()
	}
	switch src.Type {
	case SrcWallhaven:
		return wallhaven(cfg, blocked, name, count)
	case SrcUnsplash:
		return unsplash(cfg, blocked, name, count)
	case SrcPexels:
		return pexels(cfg, blocked, name, count)
	case SrcReddit:
		return reddit(cfg, blocked, name, count)
	case SrcLocalFolder:
		return localFolder(cfg, blocked, name, count)
	case SrcStaticURL:
		return staticURL(cfg, name, count)
	case SrcPalaceMuseum:
		return palace(cfg, blocked, name, count)
	case SrcWallHere:
		return wallhere(cfg, blocked, name, count)
	case SrcWallhalla:
		return wallhalla(cfg, blocked, name, count)
	case SrcGenericJSON:
		return genericJSON(cfg, blocked, name, count)
	}
	return nil, fmt.Errorf("unknown source type")
}

func wallhaven(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	kw := cfgStr(cfg, "keyword", "")
	q := ""
	if kw != "" {
		ks := strings.Split(kw, ",")
		q = strings.TrimSpace(ks[rand.Intn(len(ks))])
	}
	cats := fmt.Sprintf("%d%d%d", b2i(cfgBool(cfg, "category-general", true)), b2i(cfgBool(cfg, "category-anime", false)), b2i(cfgBool(cfg, "category-people", false)))
	purity := fmt.Sprintf("%d%d%d", b2i(cfgBool(cfg, "allow-sfw", true)), b2i(cfgBool(cfg, "allow-sketchy", false)), b2i(cfgBool(cfg, "allow-nsfw", false)))
	ai := "1"
	if cfgBool(cfg, "ai-art", false) {
		ai = "0"
	}
	ratios := cfgStr(cfg, "aspect-ratios", "16x9")
	u := fmt.Sprintf("https://wallhaven.cc/api/v1/search?sorting=random&categories=%s&purity=%s&ai_art_filter=%s&ratios=%s", cats, purity, ai, ratios)
	if q != "" {
		u += "&q=" + url.QueryEscape(q)
	}
	if v := cfgStr(cfg, "minimal-resolution", ""); v != "" {
		u += "&atleast=" + v
	}
	if v := cfgStr(cfg, "color", ""); v != "" {
		u += "&colors=" + v
	}
	hdr := map[string]string{}
	if k := cfgStr(cfg, "api-key", ""); k != "" {
		hdr["X-API-Key"] = k
	}
	var resp struct {
		Data []struct {
			Path string `json:"path"`
			URL  string `json:"url"`
		} `json:"data"`
	}
	if err := getJSON(u, hdr, &resp); err != nil {
		return nil, err
	}
	var out []HistoryEntry
	for _, it := range resp.Data {
		if len(out) >= count {
			break
		}
		if it.Path == "" {
			continue
		}
		e := makeEntry(nil, name, it.Path)
		su := "https://wallhaven.cc/"
		e.Source.SourceURL = &su
		l := it.URL
		e.Source.ImageLinkURL = &l
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func finish(out []HistoryEntry, count int) ([]HistoryEntry, error) {
	if len(out) < count {
		return out, fmt.Errorf("returning fewer images than requested")
	}
	return out, nil
}

func unsplash(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	var out []HistoryEntry
	for i := 0; i < 5+count && len(out) < count; i++ {
		u := "https://api.unsplash.com/photos/random?count=1"
		if k := cfgStr(cfg, "api-key", ""); k != "" {
			u += "&client_id=" + url.QueryEscape(k)
		}
		for _, key := range []string{"username", "orientation", "content-filter", "collections", "topics", "query"} {
			if v := cfgStr(cfg, key, ""); v != "" {
				u += "&" + strings.ReplaceAll(key, "-", "_") + "=" + url.QueryEscape(v)
			}
		}
		var items []struct {
			URLs struct {
				Raw string `json:"raw"`
			} `json:"urls"`
			Links struct {
				HTML string `json:"html"`
			} `json:"links"`
			User struct {
				Name  string `json:"name"`
				Links struct {
					HTML string `json:"html"`
				} `json:"links"`
			} `json:"user"`
		}
		if err := getJSON(u, nil, &items); err != nil || len(items) == 0 {
			continue
		}
		it := items[0]
		if it.URLs.Raw == "" {
			continue
		}
		author := it.User.Name
		e := makeEntry(&author, name, it.URLs.Raw)
		au := it.User.Links.HTML
		e.Source.AuthorURL = &au
		l := it.Links.HTML
		e.Source.ImageLinkURL = &l
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func pexels(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	key := cfgStr(cfg, "api-key", "")
	if key == "" {
		return nil, fmt.Errorf("Pexels API key required")
	}
	page := 1 + rand.Intn(max(1, cfgInt(cfg, "max-page", 20)))
	per := cfgInt(cfg, "per-page", 40)
	u := fmt.Sprintf("https://api.pexels.com/v1/search?query=%s&per_page=%d&page=%d", url.QueryEscape(cfgStr(cfg, "query", "wallpaper")), per, page)
	if cfgBool(cfg, "use-curated", false) {
		u = fmt.Sprintf("https://api.pexels.com/v1/curated?per_page=%d&page=%d", per, page)
	}
	if v := cfgStr(cfg, "orientation", ""); v != "" {
		u += "&orientation=" + v
	}
	var resp struct {
		Photos []struct {
			URL          string `json:"url"`
			Photographer string `json:"photographer"`
			Src          struct {
				Original string `json:"original"`
			} `json:"src"`
		} `json:"photos"`
	}
	if err := getJSON(u, map[string]string{"Authorization": key}, &resp); err != nil {
		return nil, err
	}
	rand.Shuffle(len(resp.Photos), func(i, j int) { resp.Photos[i], resp.Photos[j] = resp.Photos[j], resp.Photos[i] })
	var out []HistoryEntry
	for _, p := range resp.Photos {
		if len(out) >= count {
			break
		}
		if p.Src.Original == "" {
			continue
		}
		author := p.Photographer
		e := makeEntry(&author, name, p.Src.Original)
		l := p.URL
		e.Source.ImageLinkURL = &l
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func reddit(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	subs := strings.Join(strings.FieldsFunc(cfgStr(cfg, "subreddits", ""), func(r rune) bool { return r == ',' || r == ' ' }), "+")
	if subs == "" {
		return nil, fmt.Errorf("no subreddits configured")
	}
	var resp struct {
		Data struct {
			Children []struct {
				Data struct {
					PostHint  string `json:"post_hint"`
					Over18    bool   `json:"over_18"`
					Permalink string `json:"permalink"`
					Preview   struct {
						Images []struct {
							Source struct {
								URL    string  `json:"url"`
								Width  float64 `json:"width"`
								Height float64 `json:"height"`
							} `json:"source"`
						} `json:"images"`
					} `json:"preview"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := getJSON("https://www.reddit.com/r/"+subs+".json", nil, &resp); err != nil {
		return nil, err
	}
	minW := float64(cfgInt(cfg, "min-width", 1920))
	minH := float64(cfgInt(cfg, "min-height", 1080))
	var filtered []int
	for i, ch := range resp.Data.Children {
		d := ch.Data
		if d.PostHint != "image" {
			continue
		}
		if cfgBool(cfg, "allow-sfw", false) && d.Over18 {
			continue
		}
		if len(d.Preview.Images) == 0 {
			continue
		}
		s := d.Preview.Images[0].Source
		if s.Width < minW || s.Height < minH {
			continue
		}
		filtered = append(filtered, i)
	}
	rand.Shuffle(len(filtered), func(i, j int) { filtered[i], filtered[j] = filtered[j], filtered[i] })
	var out []HistoryEntry
	for _, idx := range filtered {
		if len(out) >= count {
			break
		}
		d := resp.Data.Children[idx].Data
		u := strings.ReplaceAll(d.Preview.Images[0].Source.URL, "&amp;", "&")
		e := makeEntry(nil, name, u)
		l := "https://www.reddit.com" + d.Permalink
		e.Source.ImageLinkURL = &l
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func localFolder(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	root := cfgStr(cfg, "folder", "")
	if root == "" {
		return nil, fmt.Errorf("no folder configured")
	}
	exts := map[string]bool{"jpg": true, "jpeg": true, "png": true, "webp": true, "bmp": true, "gif": true, "tif": true, "tiff": true, "avif": true, "heic": true}
	var files []string
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(p), "."))
		if !exts[ext] {
			return nil
		}
		for _, b := range blocked {
			if b == filepath.Base(p) {
				return nil
			}
		}
		files = append(files, p)
		return nil
	})
	if len(files) == 0 {
		return nil, fmt.Errorf("no images found in folder")
	}
	shuffleStr(files)
	var out []HistoryEntry
	for _, f := range files {
		if len(out) >= count {
			break
		}
		e := makeEntry(nil, name, f)
		su := f
		e.Source.SourceURL = &su
		out = append(out, e)
	}
	return finish(out, count)
}

func staticURL(cfg map[string]interface{}, name string, count int) ([]HistoryEntry, error) {
	u := cfgStr(cfg, "image-url", "")
	if u == "" {
		return nil, fmt.Errorf("missing download URL")
	}
	n := 1
	if cfgBool(cfg, "different-images", false) {
		n = count
	}
	var out []HistoryEntry
	for i := 0; i < n; i++ {
		var author *string
		if a := cfgStr(cfg, "author-name", ""); a != "" {
			author = &a
		}
		e := makeEntry(author, name, u)
		if v := cfgStr(cfg, "author-url", ""); v != "" {
			e.Source.AuthorURL = &v
		}
		if v := cfgStr(cfg, "post-url", ""); v != "" {
			e.Source.ImageLinkURL = &v
		}
		if v := cfgStr(cfg, "domain", ""); v != "" {
			e.Source.SourceURL = &v
		}
		e.ID = fmt.Sprintf("%d_%d_%s", e.Timestamp, i, fileName(u))
		out = append(out, e)
	}
	return out, nil
}

var reImgExt = regexp.MustCompile(`(?i)\.(jpg|jpeg|png|webp)(\?|$)`)

func palace(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	pageURL := cfgStr(cfg, "page-url", "https://www.dpm.org.cn/lights/royal.html")
	endpoint := "https://www.dpm.org.cn/searchs/royalb.html"
	if u, err := url.Parse(pageURL); err == nil {
		if m := regexp.MustCompile(`(?i)^/lights/([^/]+?)\.html?$`).FindStringSubmatch(u.Path); m != nil {
			u.Path = "/searchs/" + m[1] + "b.html"
			u.RawQuery = ""
			endpoint = u.String()
		}
	}
	cat := cfgInt(cfg, "category-id", 624)
	// device is the 电脑/手机 tag: the search's is_pc / is_wap filter, and the shape of the size picked from each artwork's download list.
	device := cfgStr(cfg, "device", "pc")
	if device != "wap" {
		device = "pc"
	}
	fetchPage := func(p int) string {
		q := fmt.Sprintf("%s?category_id=%d&p=%d&pagesize=24&_=%d", endpoint, cat, p, time.Now().UnixMilli())
		if device == "wap" {
			q += "&is_wap=1"
		} else {
			q += "&is_pc=1"
		}
		b, err := httpGet(q, map[string]string{"X-Requested-With": "XMLHttpRequest", "Referer": pageURL})
		if err != nil {
			return ""
		}
		return string(b)
	}
	first := fetchPage(1)
	total := 1
	for _, m := range regexp.MustCompile(`(?i)data-key="(\d+)"`).FindAllStringSubmatch(first, -1) {
		if n, _ := strconv.Atoi(m[1]); n > total {
			total = n
		}
	}
	rp := 1
	if total > 1 {
		rp = 1 + rand.Intn(total)
	}
	pages := []int{rp}
	if rp != 1 {
		pages = append(pages, 1)
	}
	var details []string
	seen := map[string]bool{}
	for _, p := range pages {
		html := fetchPage(p)
		for _, m := range regexp.MustCompile(`(?i)/light/\d+\.html`).FindAllString(html, -1) {
			a := absURL(m, pageURL)
			if a != "" && !seen[a] {
				seen[a] = true
				details = append(details, a)
			}
		}
		if len(details) > 0 {
			break
		}
	}
	if len(details) == 0 {
		return nil, fmt.Errorf("no detail links from Palace Museum")
	}
	shuffleStr(details)
	budget := min(len(details), max(count*2, cfgInt(cfg, "max-detail-pages", 12)))
	cand := map[string]string{}
	var order []string
	for _, d := range details[:budget] {
		b, err := httpGet(d, nil)
		if err != nil {
			continue
		}
		html := string(b)
		best := palaceVariant(palaceVariants(html, d), device)
		if best != "" {
			if _, ok := cand[best]; !ok {
				cand[best] = d
				order = append(order, best)
			}
		}
		if len(order) >= count {
			break
		}
	}
	shuffleStr(order)
	author := cfgStr(cfg, "author-name", "故宫博物院")
	var out []HistoryEntry
	for _, u := range order {
		if len(out) >= count {
			break
		}
		e := makeEntry(&author, name, u)
		d := cand[u]
		e.Source.SourceURL = &d
		e.Source.ImageLinkURL = &d
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func matchImages(html, base, pattern string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(pattern).FindAllString(html, -1) {
		a := absURL(m, base)
		if a == "" || !reImgExt.MatchString(a) {
			continue
		}
		if u, err := url.Parse(a); err != nil || strings.Contains(strings.ToLower(u.Path), "/static/") {
			continue
		}
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	return out
}

var reSize = regexp.MustCompile(`(?i)_(\d+)-(\d+)-[^./]+`)

func bestVariant(urls []string) string {
	best, bw, bl := "", -1, false
	for _, u := range urls {
		w, landscape := 0, false
		if m := reSize.FindStringSubmatch(u); m != nil {
			w, _ = strconv.Atoi(m[1])
			h, _ := strconv.Atoi(m[2])
			landscape = w > h
			w = w * h
		}
		if w > bw || (w == bw && landscape && !bl) {
			best, bw, bl = u, w, landscape
		}
	}
	return best
}

// palaceCand is one downloadable size of a Palace Museum artwork, with the dimensions that say its shape: the size the page states beside the link, or one the file name carries.
type palaceCand struct {
	url  string
	w, h int
}

// rePalaceVariant matches a download link and the size label that follows it, as in <a data-urls="URL">1280 X 800</a> or >1080*1920</a>.
var rePalaceVariant = regexp.MustCompile(`(?is)data-urls=["']([^"']+)["'][^>]*>\s*(\d+)\s*[x*×]\s*(\d+)`)

// reNameSize reads a size out of a file name: a `_2560-1440-` segment, or the `19201080-` run the newer uploads carry at the front of the name.
var reNameSize = regexp.MustCompile(`_(\d{3,5})-(\d{3,5})-`)
var reNameSquash = regexp.MustCompile(`^(\d{4})(\d{3,4})`)

// palaceVariants lists the sizes a detail page offers, skipping the UI chrome the site serves from /static/ paths.
// The size labels of the download list are the truth; when a page carries none to parse, only the file names that state a size stand in.
// An image of unknown size is left out: a pick must be the largest of the device's direction, which an unknown size cannot claim.
func palaceVariants(html, base string) []palaceCand {
	var out []palaceCand
	seen := map[string]bool{}
	add := func(a string, w, h int) {
		if a == "" || !reImgExt.MatchString(a) || seen[a] {
			return
		}
		if u, err := url.Parse(a); err != nil || strings.Contains(strings.ToLower(u.Path), "/static/") {
			return
		}
		seen[a] = true
		out = append(out, palaceCand{url: a, w: w, h: h})
	}
	for _, m := range rePalaceVariant.FindAllStringSubmatch(html, -1) {
		w, _ := strconv.Atoi(m[2])
		h, _ := strconv.Atoi(m[3])
		add(absURL(m[1], base), w, h)
	}
	if len(out) > 0 {
		return out
	}
	for _, u := range matchImages(html, base, `(?i)https?://[\w.-]*dpm\.org\.cn/[^\s"'<>]+?\.(?:jpg|jpeg|png|webp)`) {
		name := u
		if i := strings.LastIndexAny(name, "/?"); i >= 0 {
			name = name[i+1:]
		}
		var w, h int
		if m := reNameSize.FindStringSubmatch(name); m != nil {
			w, _ = strconv.Atoi(m[1])
			h, _ = strconv.Atoi(m[2])
		} else if m := reNameSquash.FindStringSubmatch(name); m != nil {
			w, _ = strconv.Atoi(m[1])
			h, _ = strconv.Atoi(m[2])
		}
		add(u, w, h)
	}
	return out
}

// palaceVariant picks the largest of the sizes the device tag wants: landscape for 电脑, portrait for 手机.
// Nothing else qualifies — a page with no size of that direction yields no wallpaper — so what comes back is always the largest resolution of its direction.
func palaceVariant(cands []palaceCand, device string) string {
	best, bestArea := "", -1
	for _, c := range cands {
		match := c.w > c.h
		if device == "wap" {
			match = c.h > c.w
		}
		if !match {
			continue
		}
		if area := c.w * c.h; area > bestArea {
			best, bestArea = c.url, area
		}
	}
	return best
}

func wallhere(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	kw := cfgStr(cfg, "keyword", "wallpaper")
	su := cfgStr(cfg, "search-url", "")
	if su == "" {
		tpl := cfgStr(cfg, "search-url-template", "https://wallhere.com/zh/search?q={q}")
		su = strings.ReplaceAll(tpl, "{q}", url.QueryEscape(kw))
	}
	b, err := httpGet(su, nil)
	if err != nil {
		return nil, err
	}
	var details []string
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?i)/(?:[a-z]{2}/)?wallpaper/\d+`).FindAllString(string(b), -1) {
		a := absURL(m, su)
		if a != "" && !seen[a] {
			seen[a] = true
			details = append(details, a)
		}
	}
	if len(details) == 0 {
		return nil, fmt.Errorf("no WallHere detail links")
	}
	shuffleStr(details)
	budget := min(len(details), max(count*2, cfgInt(cfg, "max-detail-pages", 12)))
	cand := map[string]string{}
	var order []string
	for _, d := range details[:budget] {
		b, err := httpGet(d, nil)
		if err != nil {
			continue
		}
		for _, m := range regexp.MustCompile(`(?i)https?://get\.wallhere\.com/photo/[^\s"'<>]+?\.(?:jpg|jpeg|png|webp)`).FindAllString(string(b), -1) {
			if _, ok := cand[m]; !ok {
				cand[m] = d
				order = append(order, m)
			}
		}
		if len(order) >= count {
			break
		}
	}
	shuffleStr(order)
	author := cfgStr(cfg, "author-name", "WallHere")
	var out []HistoryEntry
	for _, u := range order {
		if len(out) >= count {
			break
		}
		e := makeEntry(&author, name, u)
		d := cand[u]
		e.Source.SourceURL = &d
		e.Source.ImageLinkURL = &d
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func wallhalla(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	kw := cfgStr(cfg, "keyword", "abstract")
	su := cfgStr(cfg, "search-url", "")
	if su == "" {
		tpl := cfgStr(cfg, "search-url-template", "https://wallhalla.com/search?q={q}")
		su = strings.ReplaceAll(tpl, "{q}", url.QueryEscape(kw))
	}
	b, err := httpGet(su, nil)
	if err != nil {
		return nil, err
	}
	uuidRe := `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`
	var details []string
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?i)/wallpaper/`+uuidRe).FindAllString(string(b), -1) {
		a := absURL(m, su)
		if a != "" && !seen[a] {
			seen[a] = true
			details = append(details, a)
		}
	}
	if len(details) == 0 {
		return nil, fmt.Errorf("no Wallhalla detail links")
	}
	shuffleStr(details)
	budget := min(len(details), max(count*2, cfgInt(cfg, "max-detail-pages", 12)))
	cand := map[string]string{}
	var order []string
	for _, d := range details[:budget] {
		b, err := httpGet(d, nil)
		if err != nil {
			continue
		}
		html := strings.ReplaceAll(string(b), "\\/", "/")
		id := ""
		if m := regexp.MustCompile(`(?i)(` + uuidRe + `)`).FindStringSubmatch(d); m != nil {
			id = strings.ToLower(m[1])
		}
		var urls []string
		for _, m := range regexp.MustCompile(`(?i)(?:https?://wallhalla\.com)?/storage/wallpapers/[^\s"'<>]+?\.(?:jpg|jpeg|png|webp)`).FindAllString(html, -1) {
			a := absURL(m, d)
			if a != "" && (id == "" || strings.Contains(strings.ToLower(a), id)) {
				urls = append(urls, a)
			}
		}
		if best := bestVariant(urls); best != "" {
			if _, ok := cand[best]; !ok {
				cand[best] = d
				order = append(order, best)
			}
		}
		if len(order) >= count {
			break
		}
	}
	shuffleStr(order)
	author := cfgStr(cfg, "author-name", "Wallhalla")
	var out []HistoryEntry
	for _, u := range order {
		if len(out) >= count {
			break
		}
		e := makeEntry(&author, name, u)
		d := cand[u]
		e.Source.SourceURL = &d
		e.Source.ImageLinkURL = &d
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func genericJSON(cfg map[string]interface{}, blocked []string, name string, count int) ([]HistoryEntry, error) {
	u := cfgStr(cfg, "request-url", "")
	if u == "" {
		return nil, fmt.Errorf("request-url is empty")
	}
	var body interface{}
	if err := getJSON(u, nil, &body); err != nil {
		return nil, err
	}
	var out []HistoryEntry
	for i := 0; i < 5+count && len(out) < count; i++ {
		target, resolved := jsonTarget(body, cfgStr(cfg, "image-path", ""))
		s, ok := target.(string)
		if !ok || s == "" {
			break
		}
		dl := cfgStr(cfg, "image-prefix", "") + s
		blockedHit := false
		for _, b := range blocked {
			if b == fileName(dl) {
				blockedHit = true
			}
		}
		if blockedHit {
			if !strings.Contains(cfgStr(cfg, "image-path", ""), "@random") {
				break
			}
			continue
		}
		var author *string
		if av, _ := jsonTarget(body, replaceRandom(cfgStr(cfg, "author-name-path", ""), resolved)); av != nil {
			if a, ok := av.(string); ok && a != "" {
				author = &a
			}
		}
		e := makeEntry(author, name, dl)
		if pv, _ := jsonTarget(body, replaceRandom(cfgStr(cfg, "post-path", ""), resolved)); pv != nil {
			if p, ok := pv.(string); ok && p != "" {
				l := cfgStr(cfg, "post-prefix", "") + p
				e.Source.ImageLinkURL = &l
			}
		}
		if d := cfgStr(cfg, "domain", ""); d != "" {
			e.Source.SourceURL = &d
		}
		pushUnique(&out, blocked, e, count)
	}
	return finish(out, count)
}

func jsonTarget(obj interface{}, path string) (interface{}, string) {
	if path == "" {
		return obj, path
	}
	dot := strings.Index(path, ".")
	if dot == -1 {
		dot = len(path)
	}
	key := path[:dot]
	tail := ""
	if dot < len(path) {
		tail = path[dot+1:]
	}
	prefix := path[:len(path)-len(tail)]
	if paren := strings.Index(key, "["); paren != -1 {
		idxStr := key[paren+1 : len(key)-1]
		mkey := key[:paren]
		arr, ok := jsonMember(obj, mkey).([]interface{})
		if !ok || len(arr) == 0 {
			return nil, ""
		}
		idx := 0
		if idxStr == "@random" {
			idx = rand.Intn(len(arr))
		} else {
			idx, _ = strconv.Atoi(idxStr)
		}
		if idx >= len(arr) {
			return nil, ""
		}
		v, sub := jsonTarget(arr[idx], tail)
		p := prefix
		if idxStr == "@random" {
			p = strings.Replace(p, "@random", strconv.Itoa(idx), 1)
		}
		return v, p + sub
	}
	m := jsonMember(obj, key)
	if m == nil {
		return nil, ""
	}
	v, sub := jsonTarget(m, tail)
	return v, prefix + sub
}

func jsonMember(obj interface{}, key string) interface{} {
	if key == "$" {
		return obj
	}
	if m, ok := obj.(map[string]interface{}); ok {
		return m[key]
	}
	return nil
}

func replaceRandom(randomPath, resolved string) string {
	for strings.Contains(randomPath, "@random") {
		start := strings.Index(randomPath, "@random")
		if start > len(resolved) || randomPath[:start] != resolved[:start] {
			break
		}
		end := strings.Index(resolved[start:], "]")
		if end == -1 {
			break
		}
		randomPath = strings.Replace(randomPath, "@random", resolved[start:start+end], 1)
	}
	return randomPath
}
