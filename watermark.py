import tkinter as tk
import socket
import sys
import os

def get_computer_name():
    return socket.gethostname()

def create_watermark():
    root = tk.Tk()
    root.title("Watermark")

    computer_name = get_computer_name()
    watermark_text = f"{computer_name}"

    # 无边框、置顶、半透明
    root.overrideredirect(True)
    root.attributes('-topmost', True)
    root.attributes('-alpha', 0.45)
    root.configure(bg='black')

    # 先绘制以获取实际尺寸
    label = tk.Label(
        root,
        text=watermark_text,
        font=('Microsoft YaHei', 16, 'bold'),
        fg='white',
        bg='black',
        padx=20,
        pady=8
    )
    label.pack()

    root.update_idletasks()

    # 定位到右下角
    screen_width = root.winfo_screenwidth()
    screen_height = root.winfo_screenheight()
    win_width = root.winfo_width()
    win_height = root.winfo_height()

    x = screen_width - win_width - 40
    y = screen_height - win_height - 80

    root.geometry(f"+{x}+{y}")

    # 窗口置底（不抢焦点）
    root.after(100, lambda: root.attributes('-topmost', True))

    # 允许点击穿透（点击水印时操作穿透到下层窗口）
    try:
        import ctypes
        from ctypes import wintypes
        WS_EX_TRANSPARENT = 0x00000020
        WS_EX_LAYERED = 0x00080000
        WS_EX_NOACTIVATE = 0x08000000
        hwnd = ctypes.windll.user32.GetParent(root.winfo_id())
        ex_style = ctypes.windll.user32.GetWindowLongW(hwnd, -20)  # GWL_EXSTYLE
        ctypes.windll.user32.SetWindowLongW(
            hwnd, -20,
            ex_style | WS_EX_TRANSPARENT | WS_EX_LAYERED | WS_EX_NOACTIVATE
        )
    except Exception:
        pass

    root.mainloop()

if __name__ == '__main__':
    create_watermark()
