package main

import (
	"context"
	"encoding/json"
	"flag"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/browser"
	"github.com/xpzouying/xiaohongshu-mcp/cookies"
	"github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"
)

func main() {
	var (
		binPath    string // 浏览器二进制文件路径
		accountID  string // 账号ID
		forceLogin bool   // 强制登录，即使检测到已登录
	)
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&accountID, "account", "", "账号ID（可选）")
	flag.BoolVar(&forceLogin, "force", false, "强制登录，即使检测到已登录")
	flag.Parse()

	// 登录的时候，需要界面，所以不能无头模式
	options := []browser.Option{browser.WithBinPath(binPath)}
	if accountID != "" {
		options = append(options, browser.WithAccountID(accountID))
		logrus.Infof("登录到账号: %s", accountID)
	} else {
		logrus.Infof("登录到默认账号")
	}
	// 如果强制登录，使用无痕模式
	if forceLogin {
		options = append(options, browser.WithIncognito(true))
		logrus.Debugf("使用无痕模式进行强制登录")
	}
	b := browser.NewBrowser(false, options...)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := xiaohongshu.NewLogin(page)

	status, err := action.CheckLoginStatus(context.Background())
	if err != nil {
		logrus.Fatalf("failed to check login status: %v", err)
	}

	logrus.Infof("当前登录状态: %v", status)

	// 如果检测到已登录，但指定了新账号或强制登录，则继续登录流程
	if status && !forceLogin && accountID == "" {
		return
	}

	// 开始登录流程
	logrus.Info("开始登录流程...")

	// 如果使用-force标志，强制显示二维码登录流程
	if forceLogin {
		logrus.Info("强制执行二维码登录流程...")
		// 获取登录二维码
		_, loggedIn, err := action.FetchQrcodeImage(context.Background())
		if err != nil {
			logrus.Fatalf("获取登录二维码失败: %v", err)
		}

		if !loggedIn {
			logrus.Info("请使用小红书APP扫描二维码登录...")
			// 等待用户扫码登录
			if !action.WaitForLogin(context.Background()) {
				logrus.Fatalf("登录超时")
			}
		}
	} else {
		// 正常登录流程
		if err = action.Login(context.Background()); err != nil {
			logrus.Fatalf("登录失败: %v", err)
		}
	}

	// 保存cookie
	if err := saveCookies(page, accountID); err != nil {
		logrus.Fatalf("failed to save cookies: %v", err)
	}

	// 再次检查登录状态确认成功
	status, err = action.CheckLoginStatus(context.Background())
	if err != nil {
		logrus.Fatalf("failed to check login status after login: %v", err)
	}

	if status {
		logrus.Info("登录成功！")
	} else {
		logrus.Error("登录流程完成但仍未登录")
	}

}

func saveCookies(page *rod.Page, accountID string) error {
	cks, err := page.Browser().GetCookies()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cks)
	if err != nil {
		return err
	}

	cookieLoader := cookies.NewLoadCookie(cookies.GetCookiesFilePath())
	return cookieLoader.SaveCookies(data, accountID)
}
