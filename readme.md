---
AIGC:
    Label: "1"
    ContentProducer: 001191440300708461136T1XGW3
    ProduceID: 7dd2aa8fb5f523cb186da50a9e887856_3879af4698c711f1a98a525400f8a581
    ReservedCode1: F1rvyFjm+UvveFfM1NQhyIoW7tNMucIeTgAJiRK9BcY/c7+YdDBGyZoKVjjl4oYL4XTRy2UPcAVBRbz6vfgY9JYIcSU8T8nU+OcXFsPO2pgWxPRPg9q5VVt33QajW3AN3PxhxPMxZX+IkQ11Zf7pAmKhvoeMLBph6sMJ+jcQxgo08SO6sZlc9yvjuqA=
    ContentPropagator: 001191440300708461136T1XGW3
    PropagateID: 7dd2aa8fb5f523cb186da50a9e887856_3879af4698c711f1a98a525400f8a581
    ReservedCode2: F1rvyFjm+UvveFfM1NQhyIoW7tNMucIeTgAJiRK9BcY/c7+YdDBGyZoKVjjl4oYL4XTRy2UPcAVBRbz6vfgY9JYIcSU8T8nU+OcXFsPO2pgWxPRPg9q5VVt33QajW3AN3PxhxPMxZX+IkQ11Zf7pAmKhvoeMLBph6sMJ+jcQxgo08SO6sZlc9yvjuqA=
---

# 计算机名称水印工具（Go 版）

在桌面右下角显示半透明水印，内容为本计算机名称，效果类似 Windows 未激活水印。支持开机自启动，无需手动干预。

本版本使用 **Go 语言 + Win32 API + GDI** 实现，编译为独立 exe，**运行时不依赖 Python 环境**，部署更简单。

---

## 1. 功能说明

- 自动获取本机计算机名称并显示为水印
- 水印始终置顶，悬浮在所有窗口之上
- 半透明效果（默认不透明度 45%），不影响正常操作
- 鼠标点击穿透，不会阻挡下层窗口的交互
- 不抢焦点、不显示在任务栏
- 支持开机自启动，登录后自动运行
- 无命令行窗口，后台静默运行
- 单文件 exe，无需安装 Python 或任何第三方依赖

---

## 2. 系统要求

| 项目 | 要求 |
|------|------|
| 操作系统 | Windows 7 / 8 / 10 / 11 |
| 运行环境 | 无需任何环境，直接运行 exe |
| 编译环境（仅编译时需要） | Go 1.20 及以上（下载地址：https://go.dev/dl/） |
| 依赖库 | 无（仅使用 Go 标准库 + Win32 API） |

> **说明**：编译好的 `watermark.exe` 可在任意 Windows 电脑上直接运行，目标电脑无需安装 Go。

---

## 3. 文件结构

```
源文件（用于迁移和编译）：
├── main.go            # 水印主程序（Win32 API + GDI 绘制）
├── install.go         # 安装 / 卸载逻辑
├── build.bat          # 一键编译脚本（生成 watermark.exe）
├── go.mod             # Go 模块定义
└── readme.md          # 本文档

编译产物：
└── watermark.exe      # 编译生成的独立可执行文件

安装后的目录（位于用户目录下）：
C:\Users\<用户名>\WatermarkTool\
└── watermark.exe      # 水印程序本体
```

---

## 4. 安装和使用

### 4.1 编译（可选，已有 exe 可跳过）

在装有 Go 环境的电脑上，双击 `build.bat`，或执行：

```cmd
go build -ldflags "-H windowsgui -s -w" -o watermark.exe .
```

编译成功后生成 `watermark.exe`。

### 4.2 在新电脑上安装

1. 将 `watermark.exe` 复制到新电脑任意目录。

2. 打开命令提示符或 PowerShell，进入 exe 所在目录，执行：

   ```cmd
   watermark.exe -install
   ```

3. 安装脚本会自动完成以下操作：
   - 将 `watermark.exe` 复制到 `C:\Users\<用户名>\WatermarkTool\` 目录
   - 在启动文件夹中创建快捷方式，实现开机自启动
   - 立即启动水印程序

4. 安装完成后，桌面右下角即可看到水印效果。

### 4.3 手动运行（调试用）

双击 `watermark.exe`，或在命令行执行：

```cmd
watermark.exe
```

### 4.4 停止水印

打开任务管理器，找到 `watermark.exe` 进程，结束该进程即可。

---

## 5. 卸载方法

### 5.1 自动卸载（推荐）

在命令行执行：

```cmd
watermark.exe -uninstall
```

脚本会自动结束水印进程、删除启动快捷方式、删除安装目录。

### 5.2 手动卸载

1. 打开任务管理器，结束 `watermark.exe` 进程。
2. 删除目录 `C:\Users\<用户名>\WatermarkTool\`。
3. 删除文件 `C:\Users\<用户名>\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\WatermarkTool.lnk`。

---

## 6. 自定义配置

Go 版本的自定义参数定义在 `main.go` 顶部的常量区，修改后需重新编译。

### 6.1 水印位置

修改 `main.go` 中的边距常量（第 40-43 行附近）：

```go
offsetX = 40   // 距右边缘 40 像素
offsetY = 80   // 距下边缘 80 像素
```

| 位置 | offsetX | offsetY |
|------|---------|---------|
| 右下角（默认） | `40` | `80` |
| 左下角 | `-40`（需配合代码调整） | `80` |
| 右上角 | `40` | `-80`（需配合代码调整） |
| 居中 | 需修改定位代码 | 需修改定位代码 |

> 如需其他位置，修改 `runWatermark()` 中的定位代码：
> ```go
> x := int(screenW) - winW - offsetX
> y := int(screenH) - winH - offsetY
> ```

### 6.2 透明度

修改 `main.go` 中 `SetLayeredWindowAttributes` 调用的 alpha 值（约 115 行）：

```go
// 半透明（约 45%），alpha 范围 0~255，255 为完全不透明
procSetLayeredWindowAttrs.Call(hwnd, 0, uintptr(115), uintptr(LWA_ALPHA))
```

| 效果 | alpha 值 |
|------|----------|
| 45%（默认） | `115` |
| 30% | `77` |
| 60% | `153` |
| 不透明 | `255` |

### 6.3 文字颜色

修改 `main.go` 中 `paint()` 函数的 `SetTextColor` 调用：

```go
procSetTextColor.Call(hdc, uintptr(0x00FFFFFF)) // COLORREF 格式 0x00BBGGRR
```

| 颜色 | 值 |
|------|-----|
| 白色（默认） | `0x00FFFFFF` |
| 红色 | `0x000000FF` |
| 黄色 | `0x0000FFFF` |
| 绿色 | `0x0000FF00` |

### 6.4 背景颜色

修改 `main.go` 中 `paint()` 函数的 `CreateSolidBrush` 调用：

```go
brush, _, _ := procCreateSolidBrush.Call(uintptr(0x000000)) // COLORREF 黑色
```

### 6.5 字体和大小

修改 `main.go` 中 `createFont()` 函数：

```go
height := int32(-16)   // 字号（负值表示字符高度，16 号）
uintptr(FW_BOLD),      // 字重：FW_BOLD=700 粗体，FW_NORMAL=400 常规
fontName, _ := syscall.UTF16PtrFromString("Microsoft YaHei") // 字体名称
```

### 6.6 水印文字内容

如需显示自定义文字而非计算机名称，修改 `main.go` 中 `runWatermark()` 函数：

```go
text := getComputerName()   // 改为: text := "自定义水印内容"
```

修改后重新运行 `build.bat` 编译，再执行 `watermark.exe -install` 重新安装即可生效。

---

## 7. 常见问题

### Q1：运行 exe 后水印没有显示？

- 确认任务管理器中是否有 `watermark.exe` 进程在运行。
- 在命令行直接运行 `watermark.exe` 查看是否有错误提示。
- 检查系统是否禁用了分层窗口（极少数精简系统可能如此）。

### Q2：水印挡住了任务栏？

水印默认位于右下角，距屏幕边缘有一定间距。如果遮挡了任务栏，增大 `offsetY` 的值（如将 `80` 改为 `120`）后重新编译。

### Q3：如何让水印在多显示器上显示？

当前版本仅在主显示器右下角显示。如需多显示器支持，需要修改 `runWatermark()` 使用 `EnumDisplayMonitors` 枚举各显示器并分别创建窗口。

### Q4：水印文字显示乱码？

确保系统安装了 `Microsoft YaHei`（微软雅黑）字体。如未安装，将 `createFont()` 中的字体名改为系统已有字体，如 `SimHei`（黑体）或 `Arial`。

### Q5：杀毒软件报毒？

`-install` 会创建启动文件夹快捷方式，部分杀毒软件可能误报。这是正常行为，可以放心允许。所有代码均为开源 Go 源码，可自行审查。

### Q6：如何临时隐藏水印？

在任务管理器中结束 `watermark.exe` 进程即可。下次重启电脑或手动运行 exe 可恢复。

### Q7：exe 文件较大（约 2MB）？

这是正常现象，Go 编译的 exe 包含运行时。如需减小体积，可在编译时使用 `-ldflags "-H windowsgui -s -w"`（build.bat 已默认启用），或使用 UPX 压缩。

---

## 8. 注意事项

1. **运行环境**：编译好的 exe 可在任意 Windows 电脑直接运行，无需安装 Go 或 Python。
2. **编译环境**：仅当需要修改源码或重新编译时，才需要安装 Go 1.20+，并确保 `go` 命令已加入 PATH。
3. **管理员权限**：安装和卸载均无需管理员权限。
4. **启动文件夹路径**：不同 Windows 版本的启动文件夹路径可能略有差异，安装脚本已自动适配。
5. **性能影响**：水印程序资源占用极低（内存 < 10MB），不会影响系统性能。
6. **远程桌面**：通过远程桌面连接时，水印可能不会显示在远程会话中（取决于远程桌面设置）。
7. **多用户环境**：每个用户需要单独安装，安装路径和启动项均为用户级别，互不影响。
8. **源码修改**：修改 `main.go` 中的配置后必须重新编译，exe 才能生效。
*（内容由AI生成，仅供参考）*
