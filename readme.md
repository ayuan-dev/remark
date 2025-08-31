# Windows 目录备注工具

这个工具可以帮助你在 Windows 系统中为文件夹添加备注信息，这些备注会显示在文件资源管理器的鼠标悬停提示中。

## 功能特点

- 为 Windows 文件夹添加自定义备注
- 支持命令行参数和交互式两种使用方式
- 自动处理文件编码（支持 ASCII 和 UTF-16 LE with BOM）
- 自动设置文件属性保护 desktop.ini 文件
- 支持中文及其他非 ASCII 字符的备注内容

## 使用方法

### 方法一：命令行参数模式

````
remark.exe "C:\path\to\folder" "你的备注内容"
````
### 方法二：交互式模式

````
remark.exe 
````
运行后按提示输入文件夹路径和备注内容。

## 工作原理

1. 在指定文件夹中创建或修改 [desktop.ini](file://D:\Code\go\remark\build\测试\desktop.ini) 文件
2. 添加 `[.ShellClassInfo]` 配置节和 `InfoTip` 属性
3. 根据内容是否包含非 ASCII 字符自动选择编码方式：
   - 纯 ASCII 内容使用普通文本编码
   - 包含非 ASCII 字符的内容使用 UTF-16 LE with BOM 编码
4. 设置 desktop.ini 文件的系统和隐藏属性以防止意外修改

## 注意事项

- 仅适用于 Windows 系统
- 需要对目标文件夹有写入权限
- 添加备注后可能需要按 F5 刷新文件资源管理器才能看到效果
- 备注长度建议不超过 255 个字符






