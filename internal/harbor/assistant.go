package harbor

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Suggestion is data only. It cannot contain an executable, client path, RPC
// method, approval, arbitrary tool name or installation token.
type Suggestion struct {
	Intent string `json:"intent"`
	Target string `json:"target"`
	Query  string `json:"query"`
	Answer string `json:"answer"`
}
type Guidance struct {
	Reason  string   `json:"reason,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Suggestion
	IDs     []string `json:"ids"`
	Clients []string `json:"clients"`
	Tool    string   `json:"tool,omitempty"`
	Input   string   `json:"input,omitempty"`
}

var intents = []string{"status", "doctor", "offline", "builtin", "search", "wishlist", "downloads", "updates", "start", "stop", "restart", "check", "rollback", "sync", "backups", "export", "import", "logs", "playground", "time", "stats", "format", "encode", "help"}
var safeSearch = regexp.MustCompile(`^[\pL\pN][_ ./@+\pL\pN-]{0,89}$`)
var identifier = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9_+.-]{1,70}`)
var zoneName = regexp.MustCompile(`[A-Za-z]+/[A-Za-z_]+(?:/[A-Za-z_]+)?`)
var negative = regexp.MustCompile(`(?i)不要|不用|禁止|别再|请勿|切勿|先不|暂不|停止不了|不要再|别(给我|帮我|去|再)?(启动|运行|停止|打开|更新|安装|重启|关|开|动|回滚)|不想|无需|不允许|\b(do not|don['’]?t|never|avoid|without|not|no need|mustn['’]t|shouldn['’]t|should not|cannot)\b`)
var destructive = regexp.MustCompile(`(?i)卸载|删除|清空|格式化硬盘|执行命令|\b(uninstall|delete|erase|remove|shell|powershell|cmd\.exe)\b`)
var actionWords = regexp.MustCompile(`(?i)重新启动|重启|启动|停掉|停止|关闭|开启|回滚|回退|还原|同步|更新|升级|安装|导出|导入|诊断|测试连接|\b(start|launch|stop|shut down|restart|relaunch|roll ?back|turn on|turn off|sync|configure|install|update|upgrade|export|import|diagnose|check connection)\b`)
var dependentAction = regexp.MustCompile(`(?i)如果|假如|除非|要是|然后|之后再|再帮我|否则|一旦|\b(if|unless|afterwards|then|otherwise|once it)\b`)
var focusReference = regexp.MustCompile(`(?i)这个服务|这个工具|它|\b(this server|this tool|it|that server|that tool)\b`)
var latinLabel = regexp.MustCompile(`^[a-zA-Z0-9_. +@-]+$`)
var vsCodeName = regexp.MustCompile(`(?i)\b(vs ?code|visual studio code)\b`)
var clientNames = []struct {
	id   string
	keys []string
}{
	{"desktop", []string{"claude desktop", "claude 桌面"}},
	{"claude", []string{"claude code", "claude-code"}},
	{"codex", []string{"codex"}}, {"cursor", []string{"cursor"}},
	{"gemini", []string{"gemini"}}, {"vscode-local", []string{"vs code local", "vscode local", "vs code 本地", "vscode 本地"}},
	{"vscode", []string{"copilot"}},
}

func hasTerm(s string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(s, term) {
			return true
		}
	}
	return false
}

var topics = []struct {
	term    string
	matches []string
}{
	{"pdf", []string{"pdf"}}, {"filesystem", []string{"文件夹", "文件管理", "整理文件", "本地文件", "文件系统", "filesystem", "file system", "my files", "folders"}},
	{"playwright", []string{"浏览器", "网页自动", "browser", "playwright"}},
	{"context7", []string{"开发文档", "技术文档", "library docs", "context7"}},
	{"github", []string{"github", "代码仓库"}}, {"postgres", []string{"postgres", "pg数据库"}},
	{"sqlite", []string{"sqlite"}}, {"excel", []string{"excel", "电子表格", "spreadsheet"}},
	{"search", []string{"搜索网页", "搜索引擎", "web search", "search the web", "联网搜索"}},
	{"database", []string{"数据库", "database"}}, {"calendar", []string{"日历", "日程", "calendar"}},
	{"image", []string{"图片", "图像", "image"}}, {"memory", []string{"记忆", "memory"}},
	{"markdown", []string{"markdown"}}, {"notion", []string{"notion"}}, {"maps", []string{"地图", "maps"}},
}

func topic(s string) string {
	for _, t := range topics {
		if hasTerm(s, t.matches...) {
			return t.term
		}
	}
	return ""
}
func searchPhrase(s string) string {
	if q := topic(s); q != "" {
		return q
	}
	for _, v := range identifier.FindAllString(s, -1) {
		if !slices.Contains([]string{"can", "could", "help", "me", "my", "please", "for", "search", "find", "install", "add", "tool", "tools", "to", "the", "this", "that", "with", "use", "need", "want", "like", "recommend", "an", "mcp", "server", "servers", "you", "get", "look", "up", "show", "app", "in", "registry", "download", "ai", "harbor", "using", "some", "read", "edit", "and", "on"}, v) {
			return v
		}
	}
	return ""
}
func timeZone(input string) string {
	if v := zoneName.FindString(input); v != "" {
		return v
	}
	s := strings.ToLower(input)
	for _, a := range []struct {
		name  string
		terms []string
	}{
		{"Asia/Shanghai", []string{"上海", "北京", "中国", "shanghai", "beijing", "china"}},
		{"Asia/Tokyo", []string{"东京", "日本", "tokyo", "japan"}}, {"Asia/Singapore", []string{"新加坡", "singapore"}},
		{"Asia/Hong_Kong", []string{"香港", "hong kong"}}, {"Asia/Taipei", []string{"台北", "台湾", "taipei"}},
		{"Europe/London", []string{"伦敦", "英国", "london"}}, {"America/New_York", []string{"纽约", "new york"}},
		{"America/Los_Angeles", []string{"旧金山", "洛杉矶", "san francisco", "los angeles"}},
		{"Europe/Paris", []string{"巴黎", "paris"}}, {"Europe/Berlin", []string{"柏林", "berlin"}},
		{"Australia/Sydney", []string{"悉尼", "sydney"}},
		{"Australia/Melbourne", []string{"墨尔本", "melbourne"}}, {"Pacific/Auckland", []string{"奥克兰", "auckland"}},
		{"America/Chicago", []string{"芝加哥", "chicago"}}, {"America/Toronto", []string{"多伦多", "toronto"}},
		{"America/Vancouver", []string{"温哥华", "vancouver"}}, {"America/Sao_Paulo", []string{"圣保罗", "sao paulo", "são paulo"}},
		{"Asia/Seoul", []string{"首尔", "韩国", "seoul"}}, {"Asia/Kolkata", []string{"印度", "新德里", "mumbai", "india", "delhi", "kolkata"}},
		{"Asia/Bangkok", []string{"曼谷", "bangkok"}}, {"Asia/Dubai", []string{"迪拜", "dubai"}},
		{"Europe/Rome", []string{"罗马", "rome"}}, {"Europe/Madrid", []string{"马德里", "madrid"}}, {"Europe/Amsterdam", []string{"阿姆斯特丹", "amsterdam"}},
		{"Africa/Cairo", []string{"开罗", "cairo"}}, {"Africa/Johannesburg", []string{"约翰内斯堡", "johannesburg"}},
	} {
		if hasTerm(s, a.terms...) {
			return a.name
		}
	}
	if hasTerm(s, "utc", "世界时", "格林威治") {
		return "UTC"
	}
	if hasTerm(s, "time in ", "time is it in ", "time at ", "的时间", "当地", "现在几点") && !slices.Contains([]string{"现在几点", "现在的时间", "现在是几点"}, strings.Trim(s, "？?。! ")) {
		return ""
	}
	return "UTC"
}

func offlineSuggestion(input string) Suggestion {
	s := strings.ToLower(input)
	var v Suggestion
	text := func(intent string) {
		v.Intent = intent
		if i := strings.IndexAny(input, ":："); i >= 0 {
			v.Query = strings.TrimSpace(strings.TrimLeft(input[i:], ":："))
		} else if i := strings.IndexAny(input, "“「\""); i >= 0 {
			v.Query = strings.Trim(input[i:], "“”「」\"")
		}
	}
	switch {
	case hasTerm(s, "text_stats", "字数", "字符数", "统计文本", "count characters", "count words", "text stats", "word count", "多少个字"):
		text("stats")
	case hasTerm(s, "format_json", "格式化", "format json", "pretty print", "pretty-print"):
		text("format")
	case hasTerm(s, "encode_url", "url 编码", "url编码", "encode url", "url encode"):
		text("encode")
	case hasTerm(s, "启动不了", "无法启动", "不能启动", "运行不了", "连不上", "报错", "诊断", "排查", "won’t", "can’t", "为什么", "不工作", "失败", "故障", "检查环境", "异常原因", "修复", "doctor", "diagnos", "troubleshoot", "won't", "can't", "failed", "not working", "why ", "fix "):
		v.Intent = "doctor"
	case hasTerm(s, "几点", "现在时间", "现在的时间", "当前时间", "时间是", "what time", "current time", "current_time", "time in"):
		v.Intent = "time"
		v.Query = timeZone(input)
	case hasTerm(s, "离线目录", "本地缓存", "缓存目录", "离线缓存", "offline catalog", "offline catalogue", "cached tools", "cached servers", "cached listings", "browse offline"):
		v.Intent = "offline"
	case hasTerm(s, "内置工具", "内置服务", "自带的工具", "无需安装", "不需要安装", "built-in tools", "built-in servers", "builtin tools", "tools without installing"):
		v.Intent = "builtin"
	case hasTerm(s, "心愿单", "愿望单", "wishlist", "wish list"):
		v.Intent = "wishlist"
	case hasTerm(s, "下载管理", "下载进度", "下载列表", "downloads", "download queue"):
		v.Intent = "downloads"
	case hasTerm(s, "迁入", "导入", "import", "restore profile"):
		v.Intent = "import"
	case hasTerm(s, "迁移", "导出", "换电脑", "换台电脑", "搬家", "备份配置", "move to", "new computer", "new pc", "migrat", "export", "back up"):
		v.Intent = "export"
	case hasTerm(s, "撤销", "恢复备份", "还原配置", "恢复客户端", "undo", "restore backup", "backups"):
		v.Intent = "backups"
	case hasTerm(s, "回滚", "回退", "上一版本", "rollback", "roll back", "previous version"):
		v.Intent = "rollback"
	case hasTerm(s, "配置到", "同步", "配置进", "接到", "配置在", "接入", "配置给", "绑定到", "分发", "客户端", "连接到", "添加到", "sync", "configure", "clients", "connect to", "set up for"):
		v.Intent = "sync"
	case hasTerm(s, "日志", "记录", "logs", "history"):
		v.Intent = "logs"
	case hasTerm(s, "检查更新", "升级", "更新", "update", "upgrade"):
		v.Intent = "updates"
	case hasTerm(s, "卸载", "删除", "清空", "uninstall", "delete", "remove", "shell", "powershell", "cmd.exe"):
		v.Intent = "help"
	case hasTerm(s, "重启", "重新启动", "重新运行", "restart", "relaunch"):
		v.Intent = "restart"
	case hasTerm(s, "停止", "停掉", "关闭", "stop ", "shut down", "turn off") || s == "stop":
		v.Intent = "stop"
	case hasTerm(s, "运行中", "运行着", "正在运行", "运行的服务", "在跑", "哪些在运行", "停了", "已停止", "运行情况", "stopped servers", "servers are stopped", "active servers", "哪些服务", "几个", "状态", "清单", "有多少", "已安装", "status", "running", "how many", "list servers", "list my", "installed"):
		v.Intent = "status"
	case hasTerm(s, "启动", "开启", "打开服务", "运行 ", "运行下", "打开 harbor", "运行一下", "start ", "launch ", "run ", "turn on") || s == "start":
		v.Intent = "start"
	case hasTerm(s, "连接测试", "测试连接", "测试服务", "检查连接", "检查一下", "测试一下", "连通性", "ping ", "test connection", "check connection", "check "):
		v.Intent = "check"
	case hasTerm(s, "检查", "健康", "自检", "health"):
		v.Intent = "doctor"
	case hasTerm(s, "调试", "工作台", "工具列表", "有哪些工具", "调用", "playground", "list tools", "call tool"):
		v.Intent = "playground"
	case hasTerm(s, "搜索", "安装", "帮我找", "推荐", "查找", "找个", "找一个", "读取 pdf", "商店", "发现", "search", "install", "find", "recommend", "look for", "discover", "browse") || topic(s) != "":
		v.Intent = "search"
		v.Query = searchPhrase(s)
	default:
		v.Intent = "help"
	}
	return v
}

// IDs are derived only from the current local profile. Unmatched or ambiguous
// requests keep a visible chooser. No fallback from a miss to the first server.
func matchTargets(servers []Server, input, target, focus string) []string {
	s := strings.ToLower(input)
	ids := []string{}
	for _, server := range servers {
		for _, label := range []string{server.Name, server.Key, server.Builtin} {
			if label == "" {
				continue
			}
			label = strings.ToLower(label)
			match := strings.Contains(s, label)
			if latinLabel.MatchString(label) {
				match = regexp.MustCompile(`(?:^|[^a-z0-9_-])` + regexp.QuoteMeta(label) + `(?:$|[^a-z0-9_-])`).MatchString(s)
			}
			if match {
				ids = append(ids, server.ID)
				break
			}
		}
	}
	if len(ids) == 0 && target == "" && focusReference.MatchString(s) && slices.ContainsFunc(servers, func(v Server) bool { return v.ID == focus }) {
		ids = append(ids, focus)
	}
	return ids
}
func resolveSuggestion(v Suggestion, input, focus string, servers []Server) (Guidance, error) {
	g := Guidance{Suggestion: v, IDs: []string{}, Clients: []string{}}
	if !slices.Contains(intents, v.Intent) || !clean(v.Query, 2048) || !clean(v.Target, 120) || !clean(strings.ReplaceAll(v.Answer, "\n", " "), 2500) {
		return Guidance{}, fail("assistantReply")
	}
	deferAction := func(reason string) (Guidance, error) {
		return Guidance{Suggestion: Suggestion{Intent: "help"}, IDs: []string{}, Clients: []string{}, Reason: reason}, nil
	}
	// Literal tool input is data. Only the part before the payload is an instruction.
	command := input
	if slices.Contains([]string{"stats", "encode", "format"}, v.Intent) {
		if i := strings.IndexAny(input, ":：“「\""); i >= 0 {
			command = input[:i]
		}
	}
	if destructive.MatchString(command) {
		return deferAction("unsupported")
	}
	if !slices.Contains([]string{"status", "help", "offline", "builtin"}, v.Intent) {
		if negative.MatchString(command) && v.Intent != "doctor" {
			return deferAction("negative")
		}
		if len(actionWords.FindAllString(command, 2)) > 1 || dependentAction.MatchString(command) {
			return deferAction("multiple")
		}
	}
	if slices.Contains([]string{"start", "stop", "restart", "check", "rollback", "sync", "updates", "doctor"}, v.Intent) && offlineSuggestion(input).Intent != v.Intent {
		return deferAction("unclear")
	}
	if v.Intent == "help" {
		return g, nil
	}
	g.IDs = matchTargets(servers, input, v.Target, focus)
	s := strings.ToLower(input)
	switch v.Intent {
	case "search":
		if v.Query != "" {
			g.Choices = append(g.Choices, v.Query)
		}
		for _, a := range topics {
			if hasTerm(s, a.matches...) && !slices.Contains(g.Choices, a.term) && len(g.Choices) < 5 {
				g.Choices = append(g.Choices, a.term)
			}
		}
		if g.Query == "" && len(g.Choices) > 0 {
			g.Query = g.Choices[0]
		}
		if v.Query != "" && !safeSearch.MatchString(v.Query) {
			return Guidance{}, fail("assistantReply")
		}
	case "sync":
		for _, c := range clientNames {
			if hasTerm(s, c.keys...) {
				g.Clients = append(g.Clients, c.id)
			}
		}
		if vsCodeName.MatchString(s) && !slices.Contains(g.Clients, "vscode-local") && !slices.Contains(g.Clients, "vscode") {
			g.Clients = append(g.Clients, "vscode")
		}
	case "time", "stats", "format", "encode":
		g.Tool = map[string]string{"time": "current_time", "stats": "text_stats", "format": "format_json", "encode": "encode_url"}[v.Intent]
		arg := "text"
		if v.Intent == "time" {
			arg = "zone"
			if v.Query == "" {
				g.Query = timeZone(input)
			}
			if g.Query == "" || !(g.Query == "UTC" || zoneName.FindString(g.Query) == g.Query) {
				return Guidance{}, fail("assistantZone")
			}
			if _, e := time.LoadLocation(g.Query); e != nil {
				return Guidance{}, fail("assistantZone")
			}
		} else if v.Query == "" || !strings.Contains(input, v.Query) {
			return Guidance{}, fail("assistantText")
		}
		g.IDs = nil
		for _, x := range servers {
			if x.Builtin == "toolbox" || (v.Intent == "time" && x.Builtin == "clock") || (v.Intent != "time" && x.Builtin == "text") {
				g.IDs = append(g.IDs, x.ID)
			}
		}
		if len(g.IDs) == 0 {
			return Guidance{}, fail("assistantBuiltin")
		}
		g.Input = string(encode(Object{arg: g.Query}))
	}
	return g, nil
}

func (h *Hub) assistantKey(profile, key string, approved bool) error {
	if !approved {
		return fail("confirm")
	}
	if key != "" && !modelKey.MatchString(key) {
		return fail("assistantKey")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if profile != h.d.Active {
		return fail("drift")
	}
	next := clone(h.d)
	if next.AssistantKeys == nil {
		next.AssistantKeys = map[string]string{}
	}
	if key == "" {
		delete(next.AssistantKeys, profile)
	} else {
		next.AssistantKeys[profile] = key
	}
	return h.commit(next)
}
func (h *Hub) Assist(ctx context.Context, r Request) (Guidance, error) {
	return h.suggest(ctx, r, &http.Client{Timeout: 60 * time.Second, CheckRedirect: noRedirect})
}
func (h *Hub) suggest(ctx context.Context, r Request, cli *http.Client) (Guidance, error) {
	input := strings.TrimSpace(r.Input)
	if input == "" || !clean(input, 2048) {
		return Guidance{}, fail("assistantInput")
	}
	h.mu.Lock()
	if h.closed || r.ID != h.d.Active {
		h.mu.Unlock()
		return Guidance{}, fail("drift")
	}
	rev := h.d.Revision
	p := h.d.active()
	key := h.d.AssistantKeys[r.ID]
	servers := make([]Server, 0, len(p.Servers))
	for _, srv := range p.Servers {
		servers = append(servers, Server{ID: srv.ID, Name: srv.Name, Key: srv.Key, Builtin: srv.Builtin})
	}
	if h.d.includesProtected(input, r.Model) {
		h.mu.Unlock()
		return Guidance{}, fail("assistantInput")
	}
	h.mu.Unlock()
	v := offlineSuggestion(input)
	if r.Source != "offline" {
		if !r.Confirmed {
			return Guidance{}, fail("confirm")
		}
		if key != "" && (strings.Contains(input, key) || strings.Contains(r.Model, key)) {
			return Guidance{}, fail("assistantInput")
		}
		if r.Source != "openai" {
			key = ""
		}
		answer, err := modelSuggestion(ctx, cli, r.Source, r.Model, key, input)
		if err != nil {
			return Guidance{}, err
		}
		v = answer
		h.mu.Lock()
		changed := h.closed || rev != h.d.Revision || r.ID != h.d.Active || r.Source == "openai" && h.d.AssistantKeys[r.ID] != key
		h.mu.Unlock()
		if changed {
			return Guidance{}, fail("drift")
		}
	}
	return resolveSuggestion(v, input, r.Target, servers)
}
