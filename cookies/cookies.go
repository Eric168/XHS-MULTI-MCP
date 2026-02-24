package cookies

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

// CookieData Cookie数据结构
type CookieData []map[string]interface{}

// MultiCookieConfig 多账号Cookie配置
type MultiCookieConfig struct {
	DefaultAccount string                `json:"default_account"`
	Accounts       map[string]CookieData `json:"accounts"`
}

type Cookier interface {
	LoadCookies(accountID string) ([]byte, error)
	SaveCookies(data []byte, accountID string) error
	ListAccounts() ([]string, error)
	SetDefaultAccount(accountID string) error
	GetDefaultAccount() (string, error)
}

type localCookie struct {
	path string
}

func NewLoadCookie(path string) Cookier {
	if path == "" {
		panic("path is required")
	}

	return &localCookie{
		path: path,
	}
}

// LoadCookies 从文件中加载指定账号的 cookies。
func (c *localCookie) LoadCookies(accountID string) ([]byte, error) {
	// 读取文件
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read cookies from file")
	}

	// 尝试解析为多账号格式
	var multiConfig MultiCookieConfig
	if err := json.Unmarshal(data, &multiConfig); err == nil {
		// 多账号格式
		if accountID == "" {
			// 使用默认账号
			accountID = multiConfig.DefaultAccount
		}

		if accountID != "" {
			// 获取指定账号的Cookie
			if cookies, ok := multiConfig.Accounts[accountID]; ok {
				cookiesData, err := json.Marshal(cookies)
				if err != nil {
					return nil, errors.Wrap(err, "failed to marshal cookies")
				}
				return cookiesData, nil
			}
		}

		// 如果没有指定账号或账号不存在，返回空
		return []byte("[]"), nil
	}

	// 旧格式（直接是Cookie数组），向后兼容
	return data, nil
}

// SaveCookies 保存 cookies 到文件中。
func (c *localCookie) SaveCookies(data []byte, accountID string) error {
	// 检查文件是否存在
	if _, err := os.Stat(c.path); err == nil {
		// 文件存在，尝试解析为多账号格式
		var multiConfig MultiCookieConfig
		fileData, err := os.ReadFile(c.path)
		if err == nil {
			if json.Unmarshal(fileData, &multiConfig) == nil {
				// 多账号格式
				if accountID == "" {
					// 没有指定账号，使用默认账号
					accountID = multiConfig.DefaultAccount
					if accountID == "" {
						// 没有默认账号，使用第一个账号或创建新账号
						accountID = "account_1"
					}
				}

				// 解析Cookie数据
				var cookies CookieData
				if err := json.Unmarshal(data, &cookies); err == nil {
					// 保存到指定账号
					if multiConfig.Accounts == nil {
						multiConfig.Accounts = make(map[string]CookieData)
					}
					multiConfig.Accounts[accountID] = cookies

					// 如果是第一个账号，设置为默认账号
					if len(multiConfig.Accounts) == 1 && multiConfig.DefaultAccount == "" {
						multiConfig.DefaultAccount = accountID
					}

					// 保存回文件
					updatedData, err := json.MarshalIndent(multiConfig, "", "  ")
					if err != nil {
						return errors.Wrap(err, "failed to marshal multi-cookie config")
					}
					return os.WriteFile(c.path, updatedData, 0644)
				}
			}
		}
	}

	// 旧格式或解析失败，直接保存（向后兼容）
	return os.WriteFile(c.path, data, 0644)
}

// ListAccounts 列出所有账号
func (c *localCookie) ListAccounts() ([]string, error) {
	// 读取文件
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, errors.Wrap(err, "failed to read cookies from file")
	}

	// 尝试解析为多账号格式
	var multiConfig MultiCookieConfig
	if err := json.Unmarshal(data, &multiConfig); err == nil {
		// 多账号格式
		accounts := make([]string, 0, len(multiConfig.Accounts))
		for accountID := range multiConfig.Accounts {
			accounts = append(accounts, accountID)
		}
		return accounts, nil
	}

	// 旧格式，视为默认账号
	return []string{"default"}, nil
}

// SetDefaultAccount 设置默认账号
func (c *localCookie) SetDefaultAccount(accountID string) error {
	// 读取文件
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			// 文件不存在，创建新文件
			multiConfig := MultiCookieConfig{
				DefaultAccount: accountID,
				Accounts:       make(map[string]CookieData),
			}
			updatedData, err := json.MarshalIndent(multiConfig, "", "  ")
			if err != nil {
				return errors.Wrap(err, "failed to marshal multi-cookie config")
			}
			return os.WriteFile(c.path, updatedData, 0644)
		}
		return errors.Wrap(err, "failed to read cookies from file")
	}

	// 尝试解析为多账号格式
	var multiConfig MultiCookieConfig
	if err := json.Unmarshal(data, &multiConfig); err == nil {
		// 多账号格式
		multiConfig.DefaultAccount = accountID
		updatedData, err := json.MarshalIndent(multiConfig, "", "  ")
		if err != nil {
			return errors.Wrap(err, "failed to marshal multi-cookie config")
		}
		return os.WriteFile(c.path, updatedData, 0644)
	}

	// 旧格式，转换为多账号格式
	var cookies CookieData
	if err := json.Unmarshal(data, &cookies); err == nil {
		multiConfig := MultiCookieConfig{
			DefaultAccount: accountID,
			Accounts: map[string]CookieData{
				"default": cookies,
			},
		}
		if accountID != "default" {
			// 添加新账号
			multiConfig.Accounts[accountID] = cookies
		}
		updatedData, err := json.MarshalIndent(multiConfig, "", "  ")
		if err != nil {
			return errors.Wrap(err, "failed to marshal multi-cookie config")
		}
		return os.WriteFile(c.path, updatedData, 0644)
	}

	return errors.New("failed to parse cookies file")
}

// GetDefaultAccount 获取默认账号
func (c *localCookie) GetDefaultAccount() (string, error) {
	// 读取文件
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", errors.Wrap(err, "failed to read cookies from file")
	}

	// 尝试解析为多账号格式
	var multiConfig MultiCookieConfig
	if err := json.Unmarshal(data, &multiConfig); err == nil {
		// 多账号格式
		return multiConfig.DefaultAccount, nil
	}

	// 旧格式，视为默认账号为"default"
	return "default", nil
}

// GetCookiesFilePath 获取 cookies 文件路径。
// 为了向后兼容，如果旧路径 /tmp/cookies.json 存在，则继续使用；
// 否则使用当前目录下的 cookies.json
func GetCookiesFilePath() string {
	// 旧路径：/tmp/cookies.json
	tmpDir := os.TempDir()
	oldPath := filepath.Join(tmpDir, "cookies.json")

	// 检查旧路径文件是否存在
	if _, err := os.Stat(oldPath); err == nil {
		// 文件存在，使用旧路径（向后兼容）
		return oldPath
	}

	path := os.Getenv("COOKIES_PATH") // 判断环境变量
	if path == "" {
		path = "cookies.json" // fallback，本地调试时用当前目录
	}

	// 文件不存在，使用新路径（当前目录）
	return path
}
