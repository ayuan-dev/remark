package main

import (
	"bufio"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Windows API 常量
const (
	FILE_ATTRIBUTE_HIDDEN = 0x2
	FILE_ATTRIBUTE_SYSTEM = 0x4
)

// defaultFolderIcon 让文件夹变为"自定义文件夹"所使用的图标资源
// 使用系统自带的 shell32.dll 中的文件夹图标（资源索引 3），
// 所有 Windows 版本均存在，路径必须是绝对路径。
func defaultFolderIcon() string {
	sysRoot := os.Getenv("SystemRoot")
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	return filepath.Join(sysRoot, "System32", "shell32.dll")
}

// setFileAttributes 使用 Windows API 设置文件或目录的隐藏和系统属性
func setFileAttributes(path string, add bool) error {
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	attrs, err := syscall.GetFileAttributes(ptr)
	if err != nil {
		return err
	}

	if add {
		attrs |= (FILE_ATTRIBUTE_HIDDEN | FILE_ATTRIBUTE_SYSTEM)
	} else {
		attrs &^= (FILE_ATTRIBUTE_HIDDEN | FILE_ATTRIBUTE_SYSTEM)
	}

	return syscall.SetFileAttributes(ptr, attrs)
}

// runCommand 执行系统命令
func runCommand(name string, arg ...string) error {
	cmd := exec.Command(name, arg...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// removeProtection 移除 desktop.ini 的保护属性（如果存在）
func removeProtection(settingFilePath string) {
	// 尝试使用 API
	err := setFileAttributes(settingFilePath, false)
	if err != nil {
		// API 失败则使用 attrib 命令
		runCommand("cmd", "/c", "attrib", "-s", "-h", settingFilePath)
	}
}

// addProtection 仅为 desktop.ini 文件添加保护属性
func addProtection(settingFilePath string) {
	// 尝试使用 API 为 desktop.ini 设置 +s +h
	err := setFileAttributes(settingFilePath, true)
	if err != nil {
		// API 失败则使用 attrib 命令
		runCommand("cmd", "/c", "attrib", "+s", "+h", settingFilePath)
	}
}

// setFolderSystemAttribute 仅为目录本身设置/清除"系统"属性（不带隐藏属性，避免文件夹被隐藏）
func setFolderSystemAttribute(dirPath string, add bool) error {
	ptr, err := syscall.UTF16PtrFromString(dirPath)
	if err != nil {
		return err
	}

	attrs, err := syscall.GetFileAttributes(ptr)
	if err != nil {
		return err
	}

	if add {
		attrs |= FILE_ATTRIBUTE_SYSTEM
	} else {
		attrs &^= FILE_ATTRIBUTE_SYSTEM
	}

	return syscall.SetFileAttributes(ptr, attrs)
}

// getSettingFilePath 获取 desktop.ini 的完整路径
func getSettingFilePath(dirPath string) string {
	return filepath.Join(dirPath, "desktop.ini")
}

// stringToUTF16LEWithBOM 将字符串转换为 UTF-16 LE 带 BOM 的字节数组
func stringToUTF16LEWithBOM(s string) ([]byte, error) {
	// 创建 UTF-16 LE 编码器（带 BOM）
	encoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder()

	// 转换字符串
	result, _, err := transform.String(encoder, s)
	if err != nil {
		return nil, err
	}

	return []byte(result), nil
}

// addCommentToFolder 核心函数：为指定目录添加备注
func addCommentToFolder(dirPath, comment string) error {
	// 1. 验证路径
	info, err := os.Stat(dirPath)
	if err != nil {
		return fmt.Errorf("无法访问路径 '%s': %v", dirPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("路径 '%s' 不是一个目录", dirPath)
	}

	settingFilePath := getSettingFilePath(dirPath)

	// 2. 如果 desktop.ini 已存在，确保可以写入
	if _, err := os.Stat(settingFilePath); err == nil {
		_ = os.Chmod(settingFilePath, 0666)
		removeProtection(settingFilePath)
	}

	// 3. 构建 desktop.ini 内容
	// 添加 IconResource 让文件夹变成"自定义文件夹"，
	// 这样 InfoTip 才会作为资源管理器列表"备注"列的内容显示出来
	content := "[.ShellClassInfo]\r\n" +
		"IconResource=" + defaultFolderIcon() + ",3\r\n" +
		"InfoTip=" + comment + "\r\n"

	// 4. 检查内容是否包含非ASCII字符，如果是则使用UTF-16 LE编码
	var contentBytes []byte
	if !utf8.ValidString(content) || containsNonASCII(content) {
		contentBytes, err = stringToUTF16LEWithBOM(content)
		if err != nil {
			return fmt.Errorf("编码转换失败: %v", err)
		}
	} else {
		contentBytes = []byte(content)
	}

	// 5. 写入文件
	err = ioutil.WriteFile(settingFilePath, contentBytes, 0666)
	if err != nil {
		return fmt.Errorf("写入 %s 失败: %v", settingFilePath, err)
	}

	// 6. 设置 desktop.ini 文件属性
	addProtection(settingFilePath)

	// 7. 关键：必须给目标文件夹本身加上"系统"属性，
	//    Windows 才会读取该文件夹下的 desktop.ini 来显示 InfoTip/备注
	if err = setFolderSystemAttribute(dirPath, true); err != nil {
		// API 失败则退回 attrib 命令
		_ = runCommand("cmd", "/c", "attrib", "+s", dirPath)
	}

	fmt.Printf("备注添加成功~\n")
	fmt.Printf("请按F5刷新资源管理器查看效果\n")
	return nil
}

// containsNonASCII 检查字符串是否包含非ASCII字符
func containsNonASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}

// getValidDirPath 获取有效的目录路径，支持交互式输入
func getValidDirPath(prompt string, scanner *bufio.Scanner) (string, error) {
	for {
		fmt.Print(prompt)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil && err != io.EOF {
				return "", fmt.Errorf("读取路径时出错: %w", err)
			}
			return "", fmt.Errorf("输入被中断")
		}
		path := strings.TrimSpace(scanner.Text())
		if path == "" {
			continue
		}

		// 去除可能的引号（拖拽文件时可能会添加）
		path = strings.Trim(path, `"`)

		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				fmt.Println("路径不存在，请重新输入。")
				continue
			}
			return "", err
		}

		fileInfo, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if !fileInfo.IsDir() {
			fmt.Println("指定的路径不是文件夹，请重新输入。")
			continue
		}
		return path, nil
	}
}

// getValidComment 获取有效的备注内容，支持交互式输入
func getValidComment(prompt string, scanner *bufio.Scanner) (string, error) {
	for {
		fmt.Print(prompt)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil && err != io.EOF {
				return "", fmt.Errorf("读取备注时出错: %w", err)
			}
			return "", fmt.Errorf("输入被中断")
		}
		comment := strings.TrimSpace(scanner.Text())
		if comment == "" {
			fmt.Println("备注不能为空，请重新输入。")
			continue
		}
		if len(comment) > 255 {
			fmt.Println("备注过长，请输入不超过 255 个字符。")
			continue
		}
		return comment, nil
	}
}

// printUsage 打印用法说明
func printUsage() {
	fmt.Println("=== Windows 目录备注设置 ===")
	fmt.Printf("  交互式输入:   %s\n", os.Args[0])
	fmt.Printf("  直接指定:     %s <文件夹路径> \"备注内容\"\n", os.Args[0])
	fmt.Printf("  注册右键菜单: %s install\n", os.Args[0])
	fmt.Printf("  卸载右键菜单: %s uninstall\n", os.Args[0])
}

// validateDir 校验路径存在且为文件夹
func validateDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("路径不存在: %s", path)
		}
		return fmt.Errorf("无法访问路径 '%s': %v", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("路径 '%s' 不是文件夹", path)
	}
	return nil
}

// exitWithPause 打印提示并等待用户按回车后退出。
// 通过右键菜单启动时控制台窗口执行完会立刻关闭，必须等待按键才能看到结果。
func exitWithPause(code int) {
	fmt.Print("按 Enter 键退出...")
	bufio.NewScanner(os.Stdin).Scan()
	os.Exit(code)
}

func main() {
	// 子命令：注册/卸载右键菜单、帮助
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "install":
			if err := installMenu(); err != nil {
				fmt.Printf("错误: %v\n", err)
				exitWithPause(1)
			}
			exitWithPause(0)
			return
		case "uninstall":
			if err := uninstallMenu(); err != nil {
				fmt.Printf("错误: %v\n", err)
				exitWithPause(1)
			}
			exitWithPause(0)
			return
		case "-h", "--help", "help":
			printUsage()
			return
		}
	}

	var dirPath, comment string
	var err error

	switch len(os.Args) {
	case 3:
		// 直接指定: remark.exe <文件夹路径> "备注内容"
		dirPath = strings.Trim(os.Args[1], `"`)
		comment = os.Args[2]
	case 2:
		// 右键菜单模式: remark.exe "%1"
		// 路径已由菜单自动带入，用户只需输入备注，回车即生效
		dirPath = strings.Trim(os.Args[1], `"`)
		fmt.Println("=== Windows 目录备注设置 ===")
		fmt.Printf("目标文件夹: %s\n", dirPath)
		if err = validateDir(dirPath); err != nil {
			fmt.Printf("错误: %v\n", err)
			exitWithPause(1)
			return
		}
		scanner := bufio.NewScanner(os.Stdin)
		comment, err = getValidComment("请输入备注(回车确认): ", scanner)
		if err != nil {
			fmt.Printf("获取备注失败: %v\n", err)
			exitWithPause(1)
			return
		}
	case 1:
		// 交互式模式
		printUsage()
		scanner := bufio.NewScanner(os.Stdin)

		dirPath, err = getValidDirPath("请输入文件夹路径(或拖动文件夹到这里): ", scanner)
		if err != nil {
			fmt.Printf("获取路径失败: %v\n", err)
			exitWithPause(1)
			return
		}

		comment, err = getValidComment("请输入文件夹备注: ", scanner)
		if err != nil {
			fmt.Printf("获取备注失败: %v\n", err)
			exitWithPause(1)
			return
		}
	default:
		fmt.Printf("错误: 参数数量不正确\n")
		printUsage()
		exitWithPause(1)
		return
	}

	// 执行添加备注
	if err = addCommentToFolder(dirPath, comment); err != nil {
		fmt.Printf("错误: %v\n", err)
		exitWithPause(1)
		return
	}

	exitWithPause(0)
}
