# 计算机名称水印工具

在桌面右下角显示半透明水印，内容为本计算机名称，效果类似 Windows 未激活水印。支持开机自启动，无需手动干预。

---

## 1. 功能说明

- 自动获取本机计算机名称并显示为水印
- 水印始终置顶，悬浮在所有窗口之上
- 半透明效果（默认不透明度 45%），不影响正常操作
- 鼠标点击穿透，不会阻挡下层窗口的交互
- 支持开机自启动，登录后自动运行
- 无命令行窗口，后台静默运行

---

## 2. 系统要求

| 项目 | 要求 |
|------|------|
| 操作系统 | Windows 7 / 8 / 10 / 11 |
| Python 版本 | Python 3.6 及以上 |
| 依赖库 | 无需额外安装（仅使用 Python 内置标准库：`tkinter`、`socket`、`ctypes`） |

> **注意**：安装 Python 时请勾选 "Add Python to PATH"，并确保 `tkinter` 组件已安装（官方安装包默认包含）。

---

## 3. 文件结构

```
WatermarkTool/              # 安装后的程序目录（位于用户目录下）
├── watermark.py            # 水印主程序
├── launcher.vbs            # VBS 静默启动脚本（安装时自动生成）
└── run_watermark.bat       # 手动启动批处理（可选，用于调试）

源文件（用于迁移）：
├── watermark.py            # 水印主程序
├── install.py              # 一键安装脚本
└── run_watermark.bat       # 手动启动批处理
```

---

## 4. 安装和使用

### 4.1 在新电脑上安装

1. 将 `watermark.py`、`install.py`、`run_watermark.bat` 三个文件复制到新电脑的同一目录下。

2. 以管理员身份打开命令提示符或 PowerShell，进入文件所在目录，执行：

   ```cmd
   python install.py
   ```

3. 安装脚本会自动完成以下操作：
   - 将 `watermark.py` 复制到 `C:\Users\<用户名>\WatermarkTool\` 目录
   - 创建 VBS 静默启动脚本
   - 在启动文件夹中创建快捷方式，实现开机自启动
   - 立即启动水印程序

4. 安装完成后，桌面右下角即可看到水印效果。

### 4.2 手动启动（调试用）

如果不需要开机自启动，只想临时运行，可以双击 `run_watermark.bat`，或执行：

```cmd
python watermark.py
```

### 4.3 停止水印

打开任务管理器，找到 `pythonw.exe` 进程（或 `python.exe`），结束该进程即可。

---

## 5. 卸载方法

### 5.1 自动卸载（推荐）

以管理员身份打开命令提示符，执行以下命令：

```cmd
taskkill /f /im pythonw.exe
rmdir /s /q "%USERPROFILE%\WatermarkTool"
del "%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\WatermarkTool.lnk"
```

### 5.2 手动卸载

1. 打开任务管理器，结束 `pythonw.exe` 进程。
2. 删除目录 `C:\Users\<用户名>\WatermarkTool\`。
3. 删除文件 `C:\Users\<用户名>\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\WatermarkTool.lnk`。

---

## 6. 自定义配置

编辑 `watermark.py` 文件中的以下参数即可自定义水印效果：

### 6.1 水印位置

修改 `create_watermark()` 函数中的定位代码（第 47-48 行）：

```python
x = screen_width - win_width - 40    # 距右边缘 40 像素
y = screen_height - win_height - 80  # 距下边缘 80 像素
```

| 位置 | x 值 | y 值 |
|------|------|------|
| 右下角（默认） | `screen_width - win_width - 40` | `screen_height - win_height - 80` |
| 左下角 | `40` | `screen_height - win_height - 80` |
| 右上角 | `screen_width - win_width - 40` | `40` |
| 左上角 | `40` | `40` |
| 居中 | `(screen_width - win_width) // 2` | `(screen_height - win_height) // 2` |

### 6.2 透明度

修改第 20 行的 `-alpha` 参数值（范围 0.0 ~ 1.0）：

```python
root.attributes('-alpha', 0.45)   # 0.0 完全透明，1.0 完全不透明
```

### 6.3 文字颜色

修改第 28 行的 `fg` 参数：

```python
fg='white'   # 可选: 'black', 'red', '#FF0000' 等
```

### 6.4 背景颜色

修改第 29 行的 `bg` 参数：

```python
bg='black'   # 可选: 'white', 'gray', '#000000' 等
```

### 6.5 字体和大小

修改第 27 行的 `font` 参数：

```python
font=('Microsoft YaHei', 16, 'bold')
#      字体名称          字号  样式（bold/italic/normal）
```

### 6.6 水印文字内容

如需显示自定义文字而非计算机名称，修改第 13 行：

```python
watermark_text = "自定义水印内容"
```

修改后重新运行 `python install.py` 或手动重启水印进程即可生效。

---

## 7. 常见问题

### Q1：安装后水印没有显示？

- 确认 Python 已正确安装且 `tkinter` 可用：在命令行执行 `python -c "import tkinter"`，如无报错则正常。
- 检查任务管理器中是否有 `pythonw.exe` 进程在运行。
- 尝试手动执行 `python watermark.py` 查看是否有错误提示。

### Q2：水印挡住了任务栏？

水印默认位于右下角，距屏幕边缘有一定间距。如果遮挡了任务栏，可以增大 `y` 值的偏移量（如将 `-80` 改为 `-120`）。

### Q3：如何让水印在多显示器上显示？

当前版本仅在主显示器右下角显示。如需在多显示器上显示，需要修改代码创建多个 Tkinter 窗口并分别定位到各显示器的对应位置。

### Q4：水印文字显示乱码？

确保系统安装了 `Microsoft YaHei`（微软雅黑）字体。如未安装，可将 `font` 参数中的字体名改为系统已有字体，如 `SimHei`（黑体）或 `Arial`。

### Q5：杀毒软件报毒？

`install.py` 会创建启动文件夹快捷方式，部分杀毒软件可能误报。这是正常行为，可以放心允许。所有代码均为开源 Python 脚本，可自行审查。

### Q6：如何临时隐藏水印？

在任务管理器中结束 `pythonw.exe` 进程即可。下次重启电脑或手动运行 `run_watermark.bat` 可恢复。

---

## 8. 注意事项

1. **Python 环境**：迁移到新电脑前，请确保目标电脑已安装 Python 3.6+，且安装时勾选了 "Add Python to PATH"。
2. **管理员权限**：安装脚本无需管理员权限，但卸载时如需强制结束进程，建议以管理员身份运行命令提示符。
3. **启动文件夹路径**：不同 Windows 版本的启动文件夹路径可能略有差异，安装脚本已自动适配。
4. **性能影响**：水印程序资源占用极低（通常 < 10MB 内存），不会影响系统性能。
5. **远程桌面**：通过远程桌面连接时，水印可能不会显示在远程会话中（取决于远程桌面设置）。
6. **多用户环境**：每个用户需要单独安装，安装路径和启动项均为用户级别，互不影响。
