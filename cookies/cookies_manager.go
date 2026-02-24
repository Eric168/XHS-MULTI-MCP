package cookies

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pkg/errors"
)

// CookieManager 多Cookie管理器接口
type CookieManager interface {
	// AddAccount 添加账号Cookie
	AddAccount(accountID string, data []byte) error
	// GetAccount 获取账号Cookie
	GetAccount(accountID string) ([]byte, error)
	// DeleteAccount 删除账号
	DeleteAccount(accountID string) error
	// ListAccounts 列出所有账号
	ListAccounts() ([]string, error)
	// SetDefaultAccount 设置默认账号
	SetDefaultAccount(accountID string) error
	// GetDefaultAccount 获取默认账号
	GetDefaultAccount() (string, error)
}

// AccountConfig 账号配置
type AccountConfig struct {
	DefaultAccount string   `json:"default_account"`
	Accounts       []string `json:"accounts"`
}

// LocalCookieManager 基于文件系统的多Cookie管理器
type LocalCookieManager struct {
	basePath     string
	configPath   string
	accountsPath string
	mu           sync.RWMutex // 并发安全锁
}

// NewCookieManager 创建多Cookie管理器
func NewCookieManager(basePath string) CookieManager {
	if basePath == "" {
		basePath = "."
	}

	accountsPath := filepath.Join(basePath, "accounts")
	configPath := filepath.Join(basePath, "accounts_config.json")

	// 确保accounts目录存在
	if err := os.MkdirAll(accountsPath, 0755); err != nil {
		panic(errors.Wrap(err, "failed to create accounts directory"))
	}

	return &LocalCookieManager{
		basePath:     basePath,
		configPath:   configPath,
		accountsPath: accountsPath,
	}
}

// AddAccount 添加账号Cookie
func (cm *LocalCookieManager) AddAccount(accountID string, data []byte) error {
	// 验证accountID
	if strings.TrimSpace(accountID) == "" {
		return errors.New("account ID cannot be empty")
	}

	// 保存账号Cookie
	accountFilePath := filepath.Join(cm.accountsPath, accountID+".json")
	if err := os.WriteFile(accountFilePath, data, 0644); err != nil {
		return errors.Wrap(err, "failed to save account cookie")
	}

	// 更新账号配置
	return cm.updateAccountConfig(accountID)
}

// GetAccount 获取账号Cookie
func (cm *LocalCookieManager) GetAccount(accountID string) ([]byte, error) {
	accountFilePath := filepath.Join(cm.accountsPath, accountID+".json")

	data, err := os.ReadFile(accountFilePath)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read account cookie")
	}

	return data, nil
}

// DeleteAccount 删除账号
func (cm *LocalCookieManager) DeleteAccount(accountID string) error {
	// 删除账号Cookie文件
	accountFilePath := filepath.Join(cm.accountsPath, accountID+".json")
	if err := os.Remove(accountFilePath); err != nil {
		if os.IsNotExist(err) {
			return errors.New("account not found")
		}
		return errors.Wrap(err, "failed to delete account cookie")
	}

	// 更新账号配置
	config, err := cm.loadAccountConfig()
	if err != nil {
		return err
	}

	// 从账号列表中移除
	updatedAccounts := make([]string, 0)
	for _, acc := range config.Accounts {
		if acc != accountID {
			updatedAccounts = append(updatedAccounts, acc)
		}
	}
	config.Accounts = updatedAccounts

	// 如果删除的是默认账号，清空默认账号
	if config.DefaultAccount == accountID {
		config.DefaultAccount = ""
	}

	// 保存更新后的配置
	return cm.saveAccountConfig(config)
}

// ListAccounts 列出所有账号
func (cm *LocalCookieManager) ListAccounts() ([]string, error) {
	config, err := cm.loadAccountConfig()
	if err != nil {
		return nil, err
	}

	return config.Accounts, nil
}

// SetDefaultAccount 设置默认账号
func (cm *LocalCookieManager) SetDefaultAccount(accountID string) error {
	// 验证账号是否存在
	accountFilePath := filepath.Join(cm.accountsPath, accountID+".json")
	if _, err := os.Stat(accountFilePath); os.IsNotExist(err) {
		return errors.New("account not found")
	}

	// 更新默认账号
	config, err := cm.loadAccountConfig()
	if err != nil {
		return err
	}

	config.DefaultAccount = accountID

	return cm.saveAccountConfig(config)
}

// GetDefaultAccount 获取默认账号
func (cm *LocalCookieManager) GetDefaultAccount() (string, error) {
	config, err := cm.loadAccountConfig()
	if err != nil {
		return "", err
	}

	return config.DefaultAccount, nil
}

// loadAccountConfig 加载账号配置
func (cm *LocalCookieManager) loadAccountConfig() (*AccountConfig, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		defaultConfig := &AccountConfig{
			DefaultAccount: "",
			Accounts:       []string{},
		}
		if err := cm.saveAccountConfig(defaultConfig); err != nil {
			return nil, err
		}
		return defaultConfig, nil
	}

	// 读取配置文件
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read account config")
	}

	// 解析配置
	var config AccountConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal account config")
	}

	return &config, nil
}

// saveAccountConfig 保存账号配置
func (cm *LocalCookieManager) saveAccountConfig(config *AccountConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return errors.Wrap(err, "failed to marshal account config")
	}

	return os.WriteFile(cm.configPath, data, 0644)
}

// updateAccountConfig 更新账号配置，添加新账号
func (cm *LocalCookieManager) updateAccountConfig(accountID string) error {
	config, err := cm.loadAccountConfig()
	if err != nil {
		return err
	}

	// 检查账号是否已存在
	accountExists := false
	for _, acc := range config.Accounts {
		if acc == accountID {
			accountExists = true
			break
		}
	}

	// 如果账号不存在，添加到列表
	if !accountExists {
		config.Accounts = append(config.Accounts, accountID)
	}

	// 如果是第一个账号，设置为默认账号
	if len(config.Accounts) == 1 && config.DefaultAccount == "" {
		config.DefaultAccount = accountID
	}

	return cm.saveAccountConfig(config)
}

var cookieManagerInstance CookieManager
var cookieManagerOnce sync.Once

// GetCookieManager 获取Cookie管理器实例
func GetCookieManager() CookieManager {
	cookieManagerOnce.Do(func() {
		basePath := GetCookiesBasePath()
		cookieManagerInstance = NewCookieManager(basePath)
	})
	return cookieManagerInstance
}

// GetCookiesBasePath 获取Cookies基础路径
func GetCookiesBasePath() string {
	// 优先使用环境变量
	path := os.Getenv("COOKIES_PATH")
	if path != "" {
		return path
	}

	// 默认使用当前目录
	return "."
}
