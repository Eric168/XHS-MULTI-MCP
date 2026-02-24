package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/headless_browser"
	"github.com/xpzouying/xiaohongshu-mcp/cookies"
)

type browserConfig struct {
	binPath     string
	accountID   string
	userDataDir string
	incognito   bool
}

type Option func(*browserConfig)

func WithBinPath(binPath string) Option {
	return func(c *browserConfig) {
		c.binPath = binPath
	}
}

func WithAccountID(accountID string) Option {
	return func(c *browserConfig) {
		c.accountID = accountID
	}
}

func WithUserDataDir(userDataDir string) Option {
	return func(c *browserConfig) {
		c.userDataDir = userDataDir
	}
}

func WithIncognito(incognito bool) Option {
	return func(c *browserConfig) {
		c.incognito = incognito
	}
}

// BrowserWrapper 包装了 headless_browser.Browser 和自定义的浏览器实例
type BrowserWrapper struct {
	browser  *headless_browser.Browser
	custom   *rod.Browser
	launcher *launcher.Launcher
}

// Close 关闭浏览器实例
func (bw *BrowserWrapper) Close() {
	if bw.browser != nil {
		bw.browser.Close()
	} else if bw.custom != nil {
		bw.custom.MustClose()
		if bw.launcher != nil {
			bw.launcher.Cleanup()
		}
	}
}

// NewPage 创建新页面
func (bw *BrowserWrapper) NewPage() *rod.Page {
	if bw.browser != nil {
		return bw.browser.NewPage()
	} else if bw.custom != nil {
		return stealth.MustPage(bw.custom)
	}
	return nil
}

// NewBrowser 创建新的浏览器实例
func NewBrowser(headless bool, options ...Option) *BrowserWrapper {
	cfg := &browserConfig{}
	for _, opt := range options {
		opt(cfg)
	}

	// 如果启用无痕模式，直接使用 go-rod 创建浏览器实例，使用临时用户数据目录
	if cfg.incognito {
		logrus.Debugf("creating browser instance in incognito mode")

		// 创建临时用户数据目录
		l := launcher.New().
			Headless(headless).
			Set("--no-sandbox").
			Set("--user-data-dir", "/tmp/xhsmcp-"+cfg.accountID).
			Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

		if cfg.binPath != "" {
			l = l.Bin(cfg.binPath)
		}

		url := l.MustLaunch()

		browser := rod.New().
			ControlURL(url).
			MustConnect()

		return &BrowserWrapper{
			custom:   browser,
			launcher: l,
		}
	}

	// 正常模式，使用 headless_browser 包
	opts := []headless_browser.Option{
		headless_browser.WithHeadless(headless),
	}
	if cfg.binPath != "" {
		opts = append(opts, headless_browser.WithChromeBinPath(cfg.binPath))
	}

	// 为不同账号使用不同的浏览器实例
	if cfg.accountID != "" {
		// 记录账号信息，确保不同账号的操作被正确跟踪
		logrus.Debugf("creating browser instance for account: %s", cfg.accountID)
	}

	// 加载 cookies
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)

	if data, err := cookieLoader.LoadCookies(cfg.accountID); err == nil {
		opts = append(opts, headless_browser.WithCookies(string(data)))
		if cfg.accountID != "" {
			logrus.Debugf("loaded cookies for account %s successfully", cfg.accountID)
		} else {
			logrus.Debugf("loaded cookies from file successfully")
		}
	} else {
		if cfg.accountID != "" {
			logrus.Warnf("failed to load cookies for account %s: %v", cfg.accountID, err)
		} else {
			logrus.Warnf("failed to load cookies: %v", err)
		}
	}

	return &BrowserWrapper{
		browser: headless_browser.New(opts...),
	}
}
