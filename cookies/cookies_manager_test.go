package cookies

import (
	"os"
	"testing"
)

func TestLocalCookieManager(t *testing.T) {
	// 创建临时目录作为测试基础路径
	tempDir, err := os.MkdirTemp("", "cookies_test")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 初始化CookieManager
	manager := NewCookieManager(tempDir)

	// 测试1: 添加账号
	t.Run("AddAccount", func(t *testing.T) {
		accountID := "test_account_1"
		testCookieData := []byte(`[{"name":"test","value":"test_value","domain":"example.com"}]`)
		err := manager.AddAccount(accountID, testCookieData)
		if err != nil {
			t.Fatalf("添加账号失败: %v", err)
		}

		// 验证账号是否存在
		cookieData, err := manager.GetAccount(accountID)
		if err != nil {
			t.Fatalf("获取账号失败: %v", err)
		}
		if len(cookieData) == 0 {
			t.Error("获取的Cookie数据为空")
		}
	})

	// 测试2: 列出账号
	t.Run("ListAccounts", func(t *testing.T) {
		accounts, err := manager.ListAccounts()
		if err != nil {
			t.Fatalf("列出账号失败: %v", err)
		}
		if len(accounts) != 1 {
			t.Errorf("账号数量不匹配, 期望: 1, 实际: %d", len(accounts))
		}
		if accounts[0] != "test_account_1" {
			t.Errorf("账号ID不匹配, 期望: test_account_1, 实际: %s", accounts[0])
		}
	})

	// 测试3: 设置默认账号
	t.Run("SetDefaultAccount", func(t *testing.T) {
		accountID := "test_account_1"
		err := manager.SetDefaultAccount(accountID)
		if err != nil {
			t.Fatalf("设置默认账号失败: %v", err)
		}

		// 验证默认账号
		defaultAccount, err := manager.GetDefaultAccount()
		if err != nil {
			t.Fatalf("获取默认账号失败: %v", err)
		}
		if defaultAccount != accountID {
			t.Errorf("默认账号ID不匹配, 期望: %s, 实际: %s", accountID, defaultAccount)
		}
	})

	// 测试4: 删除账号
	t.Run("DeleteAccount", func(t *testing.T) {
		accountID := "test_account_1"
		err := manager.DeleteAccount(accountID)
		if err != nil {
			t.Fatalf("删除账号失败: %v", err)
		}

		// 验证账号是否被删除
		_, err = manager.GetAccount(accountID)
		if err == nil {
			t.Error("账号应该被删除, 但仍然存在")
		}

		// 验证账号列表是否为空
		accounts, err := manager.ListAccounts()
		if err != nil {
			t.Fatalf("列出账号失败: %v", err)
		}
		if len(accounts) != 0 {
			t.Errorf("账号数量不匹配, 期望: 0, 实际: %d", len(accounts))
		}

		// 验证默认账号是否被清空
		defaultAccount, err := manager.GetDefaultAccount()
		if err != nil {
			t.Fatalf("获取默认账号失败: %v", err)
		}
		if defaultAccount != "" {
			t.Errorf("默认账号应该被清空, 实际: %s", defaultAccount)
		}
	})

	// 测试5: 并发安全测试
	t.Run("ConcurrentOperations", func(t *testing.T) {
		const concurrentCount = 5
		done := make(chan bool, concurrentCount)

		for i := 0; i < concurrentCount; i++ {
			go func(idx int) {
				accountID := "concurrent_account_" + string(rune('a'+idx))
				testCookieData := []byte(`[{"name":"test","value":"value_` + string(rune('a'+idx)) + `","domain":"example.com"}]`)

				// 添加账号
				err := manager.AddAccount(accountID, testCookieData)
				if err != nil {
					t.Errorf("并发添加账号失败: %v", err)
				}

				// 获取账号
				_, err = manager.GetAccount(accountID)
				if err != nil {
					t.Errorf("并发获取账号失败: %v", err)
				}

				done <- true
			}(i)
		}

		// 等待所有并发操作完成
		for i := 0; i < concurrentCount; i++ {
			<-done
		}

		// 验证所有账号都被添加
		accounts, err := manager.ListAccounts()
		if err != nil {
			t.Fatalf("列出账号失败: %v", err)
		}
		if len(accounts) != concurrentCount {
			t.Errorf("账号数量不匹配, 期望: %d, 实际: %d", concurrentCount, len(accounts))
		}
	})

	// 测试6: 向后兼容测试 - 测试默认账号行为
	t.Run("BackwardCompatibility", func(t *testing.T) {
		// 添加一个账号并设置为默认
		accountID := "default_account"
		testCookieData := []byte(`[{"name":"test","value":"default_value","domain":"example.com"}]`)
		err := manager.AddAccount(accountID, testCookieData)
		if err != nil {
			t.Fatalf("添加账号失败: %v", err)
		}

		// 验证第一个账号自动成为默认账号
		defaultAccount, err := manager.GetDefaultAccount()
		if err != nil {
			t.Fatalf("获取默认账号失败: %v", err)
		}
		if defaultAccount != accountID {
			t.Errorf("默认账号ID不匹配, 期望: %s, 实际: %s", accountID, defaultAccount)
		}
	})

	// 测试7: 无效账号ID测试
	t.Run("InvalidAccountID", func(t *testing.T) {
		err := manager.AddAccount("", []byte(`[]`))
		if err == nil {
			t.Error("添加空账号ID应该失败")
		}
	})

	// 测试8: 设置不存在的默认账号
	t.Run("SetNonExistentDefaultAccount", func(t *testing.T) {
		err := manager.SetDefaultAccount("non_existent_account")
		if err == nil {
			t.Error("设置不存在的默认账号应该失败")
		}
	})
}

func TestGetCookiesBasePath(t *testing.T) {
	// 测试GetCookiesBasePath函数
	basePath := GetCookiesBasePath()
	if basePath == "" {
		t.Error("获取Cookie基础路径失败, 返回空字符串")
	}
}

func TestGetCookieManager(t *testing.T) {
	// 测试GetCookieManager函数
	manager := GetCookieManager()
	if manager == nil {
		t.Error("获取CookieManager失败, 返回nil")
	}

	// 验证返回的是同一个实例
	manager2 := GetCookieManager()
	if manager != manager2 {
		t.Error("GetCookieManager应该返回单例实例")
	}
}
