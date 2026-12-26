package config

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/en9inerd/go-pkgs/flagpair"
)

type Config struct {
	APIID              int
	APIHash            string
	SessionDir         string
	SessionName        string
	EntityType         string
	Peers              []string
	Limit              int
	WipeEverything     bool
	OlderThan          int // seconds
	DeleteConversation bool
	MediaTypes         []string
	ProxyAddr          string
	ProxySecret        []byte
	Verbose            bool
	ShowVersion        bool
}

type credentials struct {
	APIID   int    `json:"api_id"`
	APIHash string `json:"api_hash"`
}

func ParseConfig(args []string, getenv func(string) string) (*Config, error) {
	getEnv := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}

	getEnvInt := func(key string, fallback int) int {
		if v := getenv(key); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
		return fallback
	}

	r := flagpair.New("tgeraser")

	sessionDir := r.String("directory", "d", getEnv("TG_SESSION_DIR", "~/.tgeraser/"), "会话文件存储目录")
	sessionName := r.String("session", "", "", "会话名称")
	entityType := r.String("entity-type", "", "chat", "实体类型：any、chat、channel、user")
	peers := r.String("peers", "p", "", "以逗号分隔的会话 ID 或用户名")
	limit := r.Int("limit", "l", 0, "显示最近聊天的数量上限")
	wipeEverything := r.Bool("wipe-everything", "w", false, "删除指定类型的所有实体中的消息")
	olderThan := r.String("older-than", "o", "", `删除早于指定时间的消息（例如 "3*days"、"5*hours"）`)
	mediaType := r.String("media-type", "m", "", "以逗号分隔的媒体类型：photo、video、audio、voice、video_note、gif、document、media")
	deleteConversation := r.Bool("delete-conversation", "", false, "删除双方完整对话（仅适用于私聊用户，不可与 --media-type 同时使用）")
	proxy := r.String("proxy", "", "", "MTProto 代理地址（格式：HOST:PORT:SECRET）")
	verbose := r.Bool("verbose", "v", false, "启用详细日志输出")
	showVersion := r.Bool("version", "", false, "显示版本信息")

	type flagDoc struct {
		long, short, placeholder string
	}
	docs := []flagDoc{
		{"directory", "d", "PATH"},
		{"session", "", "NAME"},
		{"entity-type", "", "TYPE"},
		{"peers", "p", "PEERS"},
		{"limit", "l", "NUM"},
		{"wipe-everything", "w", ""},
		{"older-than", "o", "DURATION"},
		{"media-type", "m", "TYPES"},
		{"delete-conversation", "", ""},
		{"proxy", "", "HOST:PORT:SECRET"},
		{"verbose", "v", ""},
		{"version", "", ""},
	}
	r.FlagSet().Usage = func() {
		w := r.FlagSet().Output()
		fmt.Fprintf(w, "用法: %s [参数]\n\n参数:\n", r.FlagSet().Name())

		type row struct {
			head, usage, def string
		}
		const helpHead = "-h, --help"
		rows := make([]row, 0, len(docs)+1)
		headWidth := len(helpHead)

		for _, d := range docs {
			f := r.FlagSet().Lookup(d.long)
			var head string
			if d.short != "" {
				head = fmt.Sprintf("-%s, --%s", d.short, d.long)
			} else {
				head = fmt.Sprintf("    --%s", d.long)
			}
			if d.placeholder != "" {
				head += " " + d.placeholder
			}

			var def string
			if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
				def = fmt.Sprintf("（默认 %q）", f.DefValue)
			}

			rows = append(rows, row{head, f.Usage, def})
			if len(head) > headWidth {
				headWidth = len(head)
			}
		}
		rows = append(rows, row{helpHead, "显示此帮助信息", ""})

		for _, r := range rows {
			fmt.Fprintf(w, "  %-*s  %s%s\n", headWidth, r.head, r.usage, r.def)
		}
	}

	if err := r.Parse(args[1:]); err != nil {
		return nil, err
	}

	var olderThanSec int
	if *olderThan != "" {
		parsed, err := ParseTimePeriod(*olderThan)
		if err != nil {
			return nil, fmt.Errorf("无效的 --older-than 参数值: %w", err)
		}
		olderThanSec = parsed
	}

	var peerList []string
	if *peers != "" {
		for p := range strings.SplitSeq(*peers, ",") {
			if p = strings.TrimSpace(p); p != "" {
				peerList = append(peerList, p)
			}
		}
	}

	var mediaTypes []string
	if *mediaType != "" {
		for m := range strings.SplitSeq(*mediaType, ",") {
			if m = strings.TrimSpace(strings.ToLower(m)); m != "" {
				mediaTypes = append(mediaTypes, m)
			}
		}
		if err := validateMediaTypes(mediaTypes); err != nil {
			return nil, err
		}
	}

	if *deleteConversation && len(mediaTypes) > 0 {
		return nil, errors.New("--delete-conversation 不能与 --media-type 同时使用")
	}

	validEntityTypes := map[string]bool{"any": true, "chat": true, "channel": true, "user": true}
	if !validEntityTypes[*entityType] {
		return nil, fmt.Errorf("无效的实体类型 %q：必须为 any、chat、channel、user 之一", *entityType)
	}

	var proxyAddr string
	var proxySecret []byte
	if *proxy != "" {
		addr, secret, err := parseProxy(*proxy)
		if err != nil {
			return nil, fmt.Errorf("无效的 --proxy 参数值: %w", err)
		}
		proxyAddr, proxySecret = addr, secret
	}

	return &Config{
		APIID:              getEnvInt("TG_API_ID", 0),
		APIHash:            getEnv("TG_API_HASH", ""),
		SessionDir:         expandPath(*sessionDir),
		SessionName:        *sessionName,
		EntityType:         *entityType,
		Peers:              peerList,
		Limit:              *limit,
		WipeEverything:     *wipeEverything,
		OlderThan:          olderThanSec,
		DeleteConversation: *deleteConversation,
		MediaTypes:         mediaTypes,
		ProxyAddr:          proxyAddr,
		ProxySecret:        proxySecret,
		Verbose:            *verbose,
		ShowVersion:        *showVersion,
	}, nil
}

// ResolveCredentials loads API credentials from env, file, or interactive prompt.
func (c *Config) ResolveCredentials() error {
	if c.APIID != 0 && c.APIHash != "" {
		return nil
	}

	if err := os.MkdirAll(c.SessionDir, 0o700); err != nil {
		return fmt.Errorf("创建会话目录失败: %w", err)
	}

	credsPath := filepath.Join(c.SessionDir, "credentials.json")
	if data, err := os.ReadFile(credsPath); err == nil {
		var creds credentials
		if err := json.Unmarshal(data, &creds); err == nil && creds.APIID != 0 && creds.APIHash != "" {
			c.APIID = creds.APIID
			c.APIHash = creds.APIHash
			return nil
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("未找到 Telegram API 凭据。请前往 https://my.telegram.org/auth?to=apps 获取。")

	fmt.Print("请输入您的 API ID: ")
	if !scanner.Scan() {
		return errors.New("读取 API ID 失败")
	}
	apiID, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		return fmt.Errorf("无效的 API ID: %w", err)
	}

	fmt.Print("请输入您的 API Hash: ")
	if !scanner.Scan() {
		return errors.New("读取 API Hash 失败")
	}
	apiHash := strings.TrimSpace(scanner.Text())
	if apiHash == "" {
		return errors.New("API Hash 不能为空")
	}

	c.APIID = apiID
	c.APIHash = apiHash

	fmt.Print("是否将凭据保存到本地文件？[y/n]: ")
	if scanner.Scan() {
		ans := strings.TrimSpace(scanner.Text())
		if strings.EqualFold(ans, "y") || strings.EqualFold(ans, "yes") {
			creds := credentials{APIID: apiID, APIHash: apiHash}
			data, _ := json.MarshalIndent(creds, "", "    ")
			if err := os.WriteFile(credsPath, data, 0o600); err != nil {
				return fmt.Errorf("保存凭据失败: %w", err)
			}
			fmt.Printf("凭据已保存至 %s\n", credsPath)
		}
	}

	return nil
}

// ResolveSession determines the session file path from flag, existing sessions, or interactive prompt.
func (c *Config) ResolveSession() (string, error) {
	if err := os.MkdirAll(c.SessionDir, 0o700); err != nil {
		return "", fmt.Errorf("创建会话目录失败: %w", err)
	}

	if c.SessionName != "" {
		return filepath.Join(c.SessionDir, c.SessionName+".session"), nil
	}

	sessions := listSessions(c.SessionDir)
	scanner := bufio.NewScanner(os.Stdin)

	if len(sessions) > 0 {
		fmt.Println("\n可用会话列表：")
		for i, s := range sessions {
			fmt.Printf("  %d. %s\n", i+1, s)
		}

		fmt.Print("\n请选择会话编号: ")
		if !scanner.Scan() {
			return "", errors.New("读取会话选择失败")
		}
		num, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || num < 1 || num > len(sessions) {
			return "", fmt.Errorf("无效的会话编号: %s", scanner.Text())
		}
		c.SessionName = sessions[num-1]
		return filepath.Join(c.SessionDir, c.SessionName+".session"), nil
	}

	fmt.Print("请输入会话名称（用于本地会话文件命名的任意标识）: ")
	if !scanner.Scan() {
		return "", errors.New("读取会话名称失败")
	}
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		return "", errors.New("会话名称不能为空")
	}
	c.SessionName = name
	return filepath.Join(c.SessionDir, name+".session"), nil
}

func listSessions(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var sessions []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".session") {
			sessions = append(sessions, strings.TrimSuffix(e.Name(), ".session"))
		}
	}
	return sessions
}

var validMediaTypes = map[string]bool{
	"photo": true, "video": true, "audio": true, "voice": true,
	"video_note": true, "gif": true, "document": true, "media": true,
}

func validateMediaTypes(types []string) error {
	for _, t := range types {
		if !validMediaTypes[t] {
			valid := slices.Sorted(maps.Keys(validMediaTypes))
			return fmt.Errorf("无效的媒体类型 %q：可选值为 %s", t, strings.Join(valid, ", "))
		}
	}
	return nil
}

func parseProxy(s string) (addr string, secret []byte, err error) {
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 {
		return "", nil, fmt.Errorf("格式必须为 HOST:PORT:SECRET")
	}
	host, portStr, secretHex := parts[0], parts[1], parts[2]
	if host == "" {
		return "", nil, fmt.Errorf("主机地址不能为空")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return "", nil, fmt.Errorf("无效的端口 %q：必须介于 1-65535 之间", portStr)
	}
	secret, err = hex.DecodeString(secretHex)
	if err != nil {
		return "", nil, fmt.Errorf("无效的密钥（Secret）: %w", err)
	}
	return fmt.Sprintf("%s:%d", host, port), secret, nil
}

func ParseTimePeriod(s string) (int, error) {
	parts := strings.SplitN(s, "*", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("格式应为 数量*单位（例如：3*days）")
	}

	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("无效的数字 %q: %w", parts[0], err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("时长必须为正数，当前值为 %q", parts[0])
	}

	multipliers := map[string]int{
		"seconds": 1,
		"minutes": 60,
		"hours":   3600,
		"days":    86400,
		"weeks":   604800,
	}
	mult, ok := multipliers[parts[1]]
	if !ok {
		return 0, fmt.Errorf("无效的时间单位 %q：请使用 seconds、minutes、hours、days 或 weeks", parts[1])
	}

	const maxPeriodSec = 20 * 365 * 86400
	if value > maxPeriodSec/mult {
		return 0, fmt.Errorf("时长 %q 过大：最大允许 20 年", s)
	}

	return value * mult, nil
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return filepath.Clean(path)
}
