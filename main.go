package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var indexHTML []byte

//go:embed data/countries.json
var countriesJSON []byte

//go:embed data/names.json
var namesJSON []byte

//go:embed data/i18n.json
var i18nJSON []byte

//go:embed data/ui-i18n.json
var uiI18nJSON []byte

//go:embed data
var dataFS embed.FS

// ---- data types ----

type Country struct {
	Code         string   `json:"code"`
	NameCn       string   `json:"nameCn"`
	NameEn       string   `json:"nameEn"`
	Region       string   `json:"region"`
	RegionEn     string   `json:"regionEn"`
	PhoneCode    string   `json:"phoneCode"`
	PhonePattern string   `json:"phonePattern"`
	HasStates    bool     `json:"hasStates"`
	States       []string `json:"states"`
	Source       string   `json:"source"` // "real" | "template"
	Names        string   `json:"names"`  // names.json group key
}

// i18n.json: 洲/州/城市的中文译名（只收有把握的标准译名，没有的留空）。
// key 是原文（洲中文 / 州全名 / 城市名），按国家区分，避免同名异地撞车。
type i18nData struct {
	Regions  map[string]string            `json:"regions"`
	States   map[string]map[string]string `json:"states"`
	StatesEn map[string]map[string]string `json:"statesEn"`
	Cities   map[string]map[string]string `json:"cities"`
}

type AddressRecord struct {
	Street    string  `json:"street"`
	Number    string  `json:"number"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	StateName string  `json:"stateName"`
	Zip       string  `json:"zip"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
}

type TemplateCity struct {
	Name    string   `json:"name"`
	State   string   `json:"state"`
	Zip     string   `json:"zip"`
	Streets []string `json:"streets"`
}

type Template struct {
	Cities    []TemplateCity `json:"cities"`
	ZipFormat string         `json:"zipFormat"`
}

type Names struct {
	M    []string `json:"m"`
	F    []string `json:"f"`
	Last []string `json:"last"`
}

// ---- in-memory store ----

var (
	countries    []Country
	countryBy    map[string]*Country
	namesByGroup map[string]Names
	realAddrs    map[string][]AddressRecord // code -> records
	templates    map[string]*Template       // code -> template
	postal       map[string]map[string][]string // code -> city -> GeoNames real postcodes (cap 20/city)
	missing      map[string]string          // code -> missing data file description
	regionEn     map[string]string          // 洲中文 -> 英文
	stateCn      map[string]map[string]string
	stateEn      map[string]map[string]string
	cityCn       map[string]map[string]string
)

// cnOf: 取某国某州/城市的中文译名，没有返回 ""。
func cnOf(m map[string]map[string]string, code, name string) string {
	if sub, ok := m[code]; ok {
		return sub[name]
	}
	return ""
}

// squashSpace collapses runs of whitespace to a single space and trims.
func squashSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func loadData() error {
	if err := json.Unmarshal(countriesJSON, &countries); err != nil {
		return fmt.Errorf("countries.json: %w", err)
	}
	var i18n i18nData
	if err := json.Unmarshal(i18nJSON, &i18n); err != nil {
		return fmt.Errorf("i18n.json: %w", err)
	}
	regionEn, stateCn, cityCn = i18n.Regions, i18n.States, i18n.Cities
	stateEn = i18n.StatesEn
	for i := range countries {
		countries[i].RegionEn = regionEn[countries[i].Region]
	}
	countryBy = make(map[string]*Country, len(countries))
	for i := range countries {
		countryBy[countries[i].Code] = &countries[i]
	}
	var names map[string]Names
	if err := json.Unmarshal(namesJSON, &names); err != nil {
		return fmt.Errorf("names.json: %w", err)
	}
	namesByGroup = names

	// GeoNames real postcodes per template city (data/postal.json).
	// Missing file is not fatal: generation falls back to the template
	// example postcode, then to zipFormat generation.
	postal = map[string]map[string][]string{}
	if b, err := dataFS.ReadFile("data/postal.json"); err != nil {
		log.Printf("WARN: postal data missing: %v", err)
	} else if err := json.Unmarshal(b, &postal); err != nil {
		return fmt.Errorf("postal.json: %w", err)
	}

	realAddrs = map[string][]AddressRecord{}
	templates = map[string]*Template{}
	missing = map[string]string{}
	for _, c := range countries {
		if c.Source == "real" {
			b, err := dataFS.ReadFile("data/addresses/" + c.Code + ".json")
			if err != nil {
				missing[c.Code] = "data/addresses/" + c.Code + ".json"
				log.Printf("WARN: real data missing for %s: %v", c.Code, err)
				continue
			}
			var recs []AddressRecord
			if err := json.Unmarshal(b, &recs); err != nil {
				missing[c.Code] = "data/addresses/" + c.Code + ".json (invalid JSON)"
				log.Printf("WARN: real data invalid for %s: %v", c.Code, err)
				continue
			}
			// Guard against upstream records whose street already repeats the
			// house number (e.g. "246 246 National St"): drop the duplicate.
			// Also collapse stray double spaces from upstream data.
			for i := range recs {
				recs[i].Street = squashSpace(recs[i].Street)
				recs[i].City = squashSpace(recs[i].City)
				recs[i].State = squashSpace(recs[i].State)
				recs[i].StateName = squashSpace(recs[i].StateName)
				recs[i].Zip = squashSpace(recs[i].Zip)
				if n := recs[i].Number; n != "" && strings.HasPrefix(recs[i].Street, n+" "+n) {
					recs[i].Street = recs[i].Street[len(n)+1:]
				}
			}
			realAddrs[c.Code] = recs
		} else {
			b, err := dataFS.ReadFile("data/templates/" + c.Code + ".json")
			if err != nil {
				missing[c.Code] = "data/templates/" + c.Code + ".json"
				log.Printf("WARN: template data missing for %s: %v", c.Code, err)
				continue
			}
			var t Template
			if err := json.Unmarshal(b, &t); err != nil {
				missing[c.Code] = "data/templates/" + c.Code + ".json (invalid JSON)"
				log.Printf("WARN: template data invalid for %s: %v", c.Code, err)
				continue
			}
			for i := range t.Cities {
				t.Cities[i].Name = squashSpace(t.Cities[i].Name)
				t.Cities[i].State = squashSpace(t.Cities[i].State)
				t.Cities[i].Zip = squashSpace(t.Cities[i].Zip)
				for j := range t.Cities[i].Streets {
					t.Cities[i].Streets[j] = squashSpace(t.Cities[i].Streets[j])
				}
			}
			templates[c.Code] = &t
		}
	}
	return nil
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

var rngMu sync.Mutex

func pick[T any](items []T) T {
	rngMu.Lock()
	defer rngMu.Unlock()
	return items[rand.Intn(len(items))]
}

func randDigits(n int) string {
	rngMu.Lock()
	defer rngMu.Unlock()
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + rand.Intn(10)))
	}
	return b.String()
}

func randLetter() byte {
	rngMu.Lock()
	defer rngMu.Unlock()
	return byte('A' + rand.Intn(26))
}

// genZip: '#' -> random digit, 'A' -> random uppercase letter, others kept.
func genZip(format, example string) string {
	if format == "" {
		return example
	}
	var b strings.Builder
	for _, ch := range format {
		switch ch {
		case '#':
			b.WriteString(randDigits(1))
		case 'A':
			b.WriteByte(randLetter())
		default:
			b.WriteRune(ch)
		}
	}
	return b.String()
}

// genPhone: phoneCode + groups from phonePattern joined with '-'.
func genPhone(code, pattern string) string {
	if pattern == "" {
		return code
	}
	parts := strings.Split(pattern, ",")
	groups := make([]string, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n <= 0 {
			continue
		}
		groups = append(groups, randDigits(n))
	}
	if len(groups) == 0 {
		return code
	}
	// NANP (+1) area codes cannot start with 0 or 1.
	if code == "+1" && len(groups[0]) > 0 && (groups[0][0] == '0' || groups[0][0] == '1') {
		rngMu.Lock()
		groups[0] = string(byte('2'+rand.Intn(8))) + groups[0][1:]
		rngMu.Unlock()
	}
	return code + " " + strings.Join(groups, "-")
}

// genderWords: gender label in the country's own language, by name-pool group.
// "other" (PH/MM/MN/LK/BT) has no single language; falls back to English.
var genderWords = map[string][2]string{
	"zh": {"男", "女"},
	"en": {"Male", "Female"},
	"ja": {"男", "女"},
	"ko": {"남", "여"},
	"ru": {"Мужской", "Женский"},
	"fr": {"Homme", "Femme"},
	"de": {"Männlich", "Weiblich"},
	"es": {"Hombre", "Mujer"},
	"it": {"Uomo", "Donna"},
	"pt": {"Homem", "Mulher"},
	"ar": {"ذكر", "أنثى"},
	"nl": {"Man", "Vrouw"},
	"sv": {"Man", "Kvinna"},
	"vi": {"Nam", "Nữ"},
	"th": {"ชาย", "หญิง"},
	"id": {"Laki-laki", "Perempuan"},
	"hi": {"पुरुष", "महिला"},
	"tr": {"Erkek", "Kadın"},
}

func genderWord(group string, female bool) string {
	w, ok := genderWords[group]
	if !ok {
		w = genderWords["en"]
	}
	if female {
		return w[1]
	}
	return w[0]
}

// genName: first name from the pool matching genderSel ("male"/"female"/"any"),
// last name; returns name and gender (gender word in the country's own language).
func genName(group, genderSel string) (name, gender string) {
	ns, ok := namesByGroup[group]
	if !ok || len(ns.Last) == 0 {
		ns = namesByGroup["other"]
	}
	var female bool
	switch genderSel {
	case "male":
		female = false
	case "female":
		female = true
	default: // "any": keep the previous behaviour (random gender).
		rngMu.Lock()
		female = rand.Intn(2) == 0
		rngMu.Unlock()
	}
	pool := ns.M
	if female {
		pool = ns.F
	}
	if len(pool) == 0 { // defensive: fall back to the other pool.
		if female {
			pool = ns.M
		} else {
			pool = ns.F
		}
	}
	first := pick(pool)
	gender = genderWord(group, female)
	// Chinese / Japanese / Korean names: surname first.
	if group == "zh" || group == "ja" || group == "ko" {
		name = pick(ns.Last) + first
	} else {
		name = first + " " + pick(ns.Last)
	}
	return name, gender
}

// ageOn returns the age of someone born on `born` as of `now`.
func ageOn(born, now time.Time) int {
	age := now.Year() - born.Year()
	if now.Month() < born.Month() || (now.Month() == born.Month() && now.Day() < born.Day()) {
		age--
	}
	return age
}

// genAgeDOB picks a uniform random age in [ageMin, ageMax] and a random date
// of birth (YYYY-MM-DD) such that the age as of today equals the picked age.
func genAgeDOB(ageMin, ageMax int) (int, string) {
	rngMu.Lock()
	age := ageMin
	if ageMax > ageMin {
		age = ageMin + rand.Intn(ageMax-ageMin+1)
	}
	off := rand.Intn(365)
	rngMu.Unlock()
	now := time.Now()
	// Latest DOB that is still exactly `age` today.
	latest := time.Date(now.Year()-age, now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	dob := latest.AddDate(0, 0, -off)
	// Guard the Feb-29 normalisation edge: nudge until DOB really is `age`.
	for i := 0; i < 3 && ageOn(dob, now) != age; i++ {
		dob = dob.AddDate(0, 0, -1)
	}
	return age, dob.Format("2006-01-02")
}

// ---- handlers ----


// ---- 访问/生成计数 ----
// 存在 /data/stats.json（compose 挂了 ./data 卷），容器重建、镜像更新都不丢。
// /data 不可写时只记内存、不报错。
type siteStats struct {
	Visits      int64 `json:"visits"`      // 首页打开次数
	Generations int64 `json:"generations"` // 调生成接口次数
	Addresses   int64 `json:"addresses"`   // 累计生成地址条数
}

var (
	statsMu sync.Mutex
	stats   siteStats
)

func statsPath() string {
	if p := os.Getenv("STATS_PATH"); p != "" {
		return p
	}
	return "/data/stats.json"
}

func loadStats() {
	b, err := os.ReadFile(statsPath())
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, &stats)
}

func saveStatsLocked() {
	b, err := json.Marshal(stats)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(statsPath()), 0755); err != nil {
		log.Printf("WARN: save stats: %v", err)
		return
	}
	tmp := statsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		log.Printf("WARN: save stats: %v", err)
		return
	}
	if err := os.Rename(tmp, statsPath()); err != nil {
		log.Printf("WARN: save stats: %v", err)
	}
}

func bumpStats(visits, generations, addresses int64) {
	statsMu.Lock()
	defer statsMu.Unlock()
	stats.Visits += visits
	stats.Generations += generations
	stats.Addresses += addresses
	saveStatsLocked()
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	statsMu.Lock()
	snap := stats
	statsMu.Unlock()
	writeJSON(w, http.StatusOK, snap)
}


// ---- 来访者信息 ----
// 反代已传 X-Forwarded-For（dzsc vhost 有 proxy_set_header），取第一个即真实 IP。
// 归属地查 ipwho.is（免费、无需 key），按 IP 缓存 24 小时；查不到只返回 IP。
type visitorGeo struct {
	IP      string `json:"ip"`
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
	ISP     string `json:"isp"`
}

var (
	geoMu    sync.Mutex
	geoCache = map[string]struct {
		geo visitorGeo
		at  time.Time
	}{}
)

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for _, p := range strings.Split(xff, ",") {
			if ip := strings.TrimSpace(p); ip != "" {
				return ip
			}
		}
	}
	if rip := strings.TrimSpace(r.Header.Get("X-Real-IP")); rip != "" {
		return rip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func lookupGeo(ip string) visitorGeo {
	geo := visitorGeo{IP: ip}
	pip := net.ParseIP(ip)
	if pip == nil || pip.IsPrivate() || pip.IsLoopback() || !pip.IsGlobalUnicast() {
		return geo
	}
	geoMu.Lock()
	if e, ok := geoCache[ip]; ok && time.Since(e.at) < 24*time.Hour {
		geoMu.Unlock()
		return e.geo
	}
	geoMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://ipwho.is/"+ip, nil)
	if err != nil {
		return geo
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return geo
	}
	defer resp.Body.Close()
	var d struct {
		Success bool   `json:"success"`
		City    string `json:"city"`
		Region  string `json:"region"`
		Country string `json:"country"`
		Conn    struct {
			ISP string `json:"isp"`
		} `json:"connection"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil || !d.Success {
		return geo
	}
	geo.City, geo.Region, geo.Country, geo.ISP = d.City, d.Region, d.Country, d.Conn.ISP
	geoMu.Lock()
	geoCache[ip] = struct {
		geo visitorGeo
		at  time.Time
	}{geo: geo, at: time.Now()}
	geoMu.Unlock()
	return geo
}

func handleVisitor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, lookupGeo(clientIP(r)))
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	bumpStats(1, 0, 0)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(indexHTML)
}

type stateOut struct {
	Name   string `json:"name"`
	NameCn string `json:"nameCn,omitempty"`
	NameEn string `json:"nameEn,omitempty"`
}

type countryOut struct {
	Code         string     `json:"code"`
	NameCn       string     `json:"nameCn"`
	NameEn       string     `json:"nameEn"`
	Region       string     `json:"region"`
	RegionEn     string     `json:"regionEn"`
	PhoneCode    string     `json:"phoneCode"`
	PhonePattern string     `json:"phonePattern"`
	HasStates    bool       `json:"hasStates"`
	States       []stateOut `json:"states"`
	Source       string     `json:"source"`
	Names        string     `json:"names"`
}

func handleCountries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	out := make([]countryOut, 0, len(countries))
	for _, c := range countries {
		states := make([]stateOut, 0, len(c.States))
		for _, s := range c.States {
			states = append(states, stateOut{Name: s, NameCn: cnOf(stateCn, c.Code, s), NameEn: cnOf(stateEn, c.Code, s)})
		}
		out = append(out, countryOut{
			Code: c.Code, NameCn: c.NameCn, NameEn: c.NameEn,
			Region: c.Region, RegionEn: c.RegionEn,
			PhoneCode: c.PhoneCode, PhonePattern: c.PhonePattern,
			HasStates: c.HasStates, States: states,
			Source: c.Source, Names: c.Names,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type cityOut struct {
	Name    string `json:"name"`
	NameCn  string `json:"nameCn,omitempty"`
	State   string `json:"state"`
	StateCn string `json:"stateCn,omitempty"`
	StateEn string `json:"stateEn,omitempty"`
	Zip     string `json:"zip"`
}

func handleCities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	c, ok := countryBy[code]
	if !ok {
		writeErr(w, http.StatusBadRequest, "unknown country: "+code)
		return
	}
	if miss, bad := missing[code]; bad {
		writeErr(w, http.StatusServiceUnavailable, "data missing for "+code+": "+miss)
		return
	}
	matchState := func(s, sName string) bool {
		if state == "" {
			return true
		}
		return strings.EqualFold(state, s) || strings.EqualFold(state, sName)
	}
	var out []cityOut
	if c.Source == "real" {
		seen := map[string]bool{}
		for _, rec := range realAddrs[code] {
			if !matchState(rec.State, rec.StateName) {
				continue
			}
			key := rec.City + "|" + rec.State
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, cityOut{Name: rec.City, NameCn: cnOf(cityCn, code, rec.City), State: rec.StateName, StateCn: cnOf(stateCn, code, rec.StateName), StateEn: cnOf(stateEn, code, rec.StateName), Zip: rec.Zip})
		}
	} else {
		t := templates[code]
		for _, city := range t.Cities {
			if !matchState(city.State, city.State) {
				continue
			}
			out = append(out, cityOut{Name: city.Name, NameCn: cnOf(cityCn, code, city.Name), State: city.State, StateCn: cnOf(stateCn, code, city.State), StateEn: cnOf(stateEn, code, city.State), Zip: city.Zip})
		}
	}
	if out == nil {
		out = []cityOut{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"cities": out})
}

type addressOut struct {
	Name       string  `json:"name"`
	Gender     string  `json:"gender"`
	GenderLang string  `json:"genderLang,omitempty"`
	Age         int     `json:"age"`
	Dob         string  `json:"dob"`
	Phone       string  `json:"phone"`
	Street      string  `json:"street"`
	Number      string  `json:"number"`
	City        string  `json:"city"`
	CityCn      string  `json:"cityCn,omitempty"`
	State       string  `json:"state"`
	StateName   string  `json:"stateName"`
	StateCn     string  `json:"stateCn,omitempty"`
	StateEn     string  `json:"stateEn,omitempty"`
	Zip         string  `json:"zip"`
	FullAddress string  `json:"fullAddress"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Source      string  `json:"source"`
}

func handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query()
	code := strings.ToUpper(strings.TrimSpace(q.Get("country")))
	state := strings.TrimSpace(q.Get("state"))
	city := strings.TrimSpace(q.Get("city"))
	count := 1
	if s := q.Get("count"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 5 {
			writeErr(w, http.StatusBadRequest, "count must be 1..5")
			return
		}
		count = n
	}
	requireNumber := q.Get("requireNumber") == "1"
	genderSel := strings.ToLower(strings.TrimSpace(q.Get("gender")))
	if genderSel == "" {
		genderSel = "any"
	}
	if genderSel != "any" && genderSel != "male" && genderSel != "female" {
		writeErr(w, http.StatusBadRequest, "gender must be any, male or female")
		return
	}
	ageMin, ageMax := 18, 65
	if s := q.Get("ageMin"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 18 || n > 120 {
			writeErr(w, http.StatusBadRequest, "ageMin must be 18..120")
			return
		}
		ageMin = n
	}
	if s := q.Get("ageMax"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 120 {
			writeErr(w, http.StatusBadRequest, "ageMax must be 0..120")
			return
		}
		ageMax = n
	}
	if ageMin > ageMax {
		writeErr(w, http.StatusBadRequest, "ageMin must not exceed ageMax")
		return
	}
	c, ok := countryBy[code]
	if !ok {
		writeErr(w, http.StatusBadRequest, "unknown country: "+code)
		return
	}
	if miss, bad := missing[code]; bad {
		writeErr(w, http.StatusServiceUnavailable, "data missing for "+code+": "+miss)
		return
	}

	out := make([]addressOut, 0, count)
	if c.Source == "real" {
		var pool []AddressRecord
		for _, rec := range realAddrs[code] {
			if state != "" && !strings.EqualFold(state, rec.State) && !strings.EqualFold(state, rec.StateName) {
				continue
			}
			if city != "" && !strings.EqualFold(city, rec.City) {
				continue
			}
			if requireNumber && rec.Number == "" {
				continue
			}
			pool = append(pool, rec)
		}
		if len(pool) == 0 {
			writeErr(w, http.StatusNotFound, "no matching address for the selected filters")
			return
		}
		for i := 0; i < count; i++ {
			rec := pick(pool)
			name, gender := genName(c.Names, genderSel)
			age, dob := genAgeDOB(ageMin, ageMax)
			stateZip := rec.StateName
			if rec.Zip != "" {
				stateZip += " " + rec.Zip
			}
			full := rec.Street + ", " + rec.City + ", " + stateZip + ", " + c.NameEn
			// Street usually already contains the number (e.g. "1607 S Childs Rd",
			// "河西路115號"); only prepend it when it is not already in the street.
			if rec.Number != "" && !strings.Contains(rec.Street, rec.Number) {
				full = rec.Number + " " + full
			}
			out = append(out, addressOut{
				Name: name, Gender: gender, GenderLang: c.Names, Age: age, Dob: dob, Phone: genPhone(c.PhoneCode, c.PhonePattern),
				Street: rec.Street, Number: rec.Number, City: rec.City, CityCn: cnOf(cityCn, code, rec.City),
				State: rec.State, StateName: rec.StateName, StateCn: cnOf(stateCn, code, rec.StateName), StateEn: cnOf(stateEn, code, rec.StateName), Zip: rec.Zip,
				FullAddress: full, Lat: rec.Lat, Lng: rec.Lng, Source: "real",
			})
		}
	} else {
		t := templates[code]
		var pool []TemplateCity
		for _, ct := range t.Cities {
			if state != "" && !strings.EqualFold(state, ct.State) {
				continue
			}
			if city != "" && !strings.EqualFold(city, ct.Name) {
				continue
			}
			pool = append(pool, ct)
		}
		if len(pool) == 0 {
			writeErr(w, http.StatusNotFound, "no matching city for the selected filters")
			return
		}
		for i := 0; i < count; i++ {
			ct := pick(pool)
			street := pick(ct.Streets)
			number := strconv.Itoa(1 + rand.Intn(9999))
			// Postcode priority: 1. GeoNames real postcodes for this city;
			// 2. the template's example postcode for this city (a real
			// postcode that city has used); 3. generate from the country's
			// zipFormat — last resort only, never the first choice.
			zip := ""
			if zips, ok := postal[code][ct.Name]; ok && len(zips) > 0 {
				zip = pick(zips)
			} else if ct.Zip != "" {
				zip = ct.Zip
			} else {
				zip = genZip(t.ZipFormat, ct.Zip)
			}
			name, gender := genName(c.Names, genderSel)
			age, dob := genAgeDOB(ageMin, ageMax)
			stateZip := ct.State
			if zip != "" {
				stateZip += " " + zip
			}
			full := number + " " + street + ", " + ct.Name + ", " + stateZip + ", " + c.NameEn
			full = strings.ReplaceAll(full, "  ", " ")
			out = append(out, addressOut{
				Name: name, Gender: gender, GenderLang: c.Names, Age: age, Dob: dob, Phone: genPhone(c.PhoneCode, c.PhonePattern),
				Street: street, Number: number, City: ct.Name, CityCn: cnOf(cityCn, code, ct.Name),
				State: ct.State, StateName: ct.State, StateCn: cnOf(stateCn, code, ct.State), StateEn: cnOf(stateEn, code, ct.State), Zip: zip,
				FullAddress: strings.TrimSpace(full), Lat: 0, Lng: 0, Source: "template",
			})
		}
	}
	bumpStats(0, 1, int64(len(out)))
	writeJSON(w, http.StatusOK, map[string]any{"addresses": out})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}


// /api/place-i18n?lang=xx：返回该界面语言的地名译表（country:/region:/state:/city: 键）。
// zh 不走这里（前端直接用中英双语）；lang 只允许两位小写字母，防止路径穿越。
var placeI18nCache sync.Map // lang -> []byte

func handlePlaceI18n(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	lang := r.URL.Query().Get("lang")
	if len(lang) != 2 {
		writeErr(w, http.StatusBadRequest, "bad lang")
		return
	}
	for _, c := range lang {
		if c < 'a' || c > 'z' {
			writeErr(w, http.StatusBadRequest, "bad lang")
			return
		}
	}
	if b, ok := placeI18nCache.Load(lang); ok {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(b.([]byte))
		return
	}
	b, err := dataFS.ReadFile("data/place-i18n/" + lang + ".json")
	if err != nil {
		writeErr(w, http.StatusNotFound, "unknown lang")
		return
	}
	placeI18nCache.Store(lang, b)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(b)
}

func handleUiI18n(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(uiI18nJSON)
}

func main() {
	if err := loadData(); err != nil {
		log.Fatalf("load data: %v", err)
	}
	loadStats()
	log.Printf("loaded %d countries (%d real, %d template), %d missing, GeoNames postcodes for %d template countries",
		len(countries), len(realAddrs), len(templates), len(missing), len(postal))

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/countries", handleCountries)
	mux.HandleFunc("/api/cities", handleCities)
	mux.HandleFunc("/api/generate", handleGenerate)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/ui-i18n", handleUiI18n)
	mux.HandleFunc("/api/place-i18n", handlePlaceI18n)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/visitor", handleVisitor)

	port := os.Getenv("PORT")
	if port == "" {
		port = "6700"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
