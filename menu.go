package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const (
	// menuVerb 右键菜单项在注册表中的键名
	menuVerb = "AddFolderRemark"
	// menuDisplayName 菜单项显示的文字
	menuDisplayName = "添加文件夹备注"
	// menuKeyPath 注册位置：只对"文件夹(目录)"生效
	// 写入 HKCU 当前用户，无需管理员权限
	menuKeyPath = `Software\Classes\Directory\shell\` + menuVerb
)

// SHCNE_ASSOCCHANGED：通知资源管理器刷新文件关联/菜单缓存
const shcneAssocChanged = 0x08000000

// shChangeNotify 通知 Explorer 刷新缓存。
// 注册或卸载右键菜单后必须调用，否则菜单可能"看起来不生效"或卸载后残留。
func shChangeNotify() {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("SHChangeNotify")
	_, _, _ = proc.Call(shcneAssocChanged, 0, 0, 0)
}

// installMenu 注册文件夹右键菜单
func installMenu() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取当前程序路径失败: %w", err)
	}
	exePath = strings.Trim(exePath, `"`)

	// 1. 创建菜单项主键（不存在则创建）
	k, _, err := registry.CreateKey(registry.CURRENT_USER, menuKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("创建注册表项失败: %w", err)
	}
	// 默认值 = 菜单显示文字
	if err = k.SetStringValue("", menuDisplayName); err != nil {
		k.Close()
		return fmt.Errorf("写入菜单文字失败: %w", err)
	}
	// 菜单图标：使用当前 exe 的第 0 号图标
	if err = k.SetStringValue("Icon", `"`+exePath+`",0`); err != nil {
		k.Close()
		return fmt.Errorf("写入菜单图标失败: %w", err)
	}
	k.Close()

	// 2. 创建 command 子键，%1 会被替换为所选的文件夹路径。
	//    注意：这里用字符串拼接而不是 fmt.Sprintf，避免 %1 被格式化成 %!(MISSING) 导致点击无效。
	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, menuKeyPath+`\command`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("创建命令子键失败: %w", err)
	}
	if err = cmdKey.SetStringValue("", `"`+exePath+`" "%1"`); err != nil {
		cmdKey.Close()
		return fmt.Errorf("写入菜单命令失败: %w", err)
	}
	cmdKey.Close()

	shChangeNotify()
	fmt.Println("右键菜单注册成功：")
	fmt.Printf("  菜单文字: %s\n", menuDisplayName)
	fmt.Printf("  程序路径: %s\n", exePath)
	fmt.Println("现在右键点击任意文件夹，在菜单中选择该菜单项即可。")
	return nil
}

// uninstallMenu 卸载文件夹右键菜单
func uninstallMenu() error {
	// 必须先删 command 子键，否则父键带子键会导致删除失败
	if err := registry.DeleteKey(registry.CURRENT_USER, menuKeyPath+`\command`); err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("删除命令子键失败: %w", err)
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, menuKeyPath); err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("删除菜单项失败: %w", err)
	}

	shChangeNotify()
	fmt.Println("右键菜单已卸载。")
	return nil
}
