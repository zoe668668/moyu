# 🐟 Moyu - 摸鱼小工具

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub stars](https://img.shields.io/github/stars/zoe668668/moyu.svg?style=social&label=Star)](https://github.com/zoe668668/moyu)

> **工位摸鱼神器，合法划水必备！** 🐟✨

一个纯 Go 编写的终端摸鱼小工具，让你的工作时间更有趣（摸鱼更专业）。

![Demo](docs/demo.gif)

## ✨ 功能特性

- ⏰ **摸鱼计时器** - 科学摸鱼，告别加班
- 🎲 **摸鱼借口生成器** - 随机生成完美请假理由
- 💬 **毒鸡汤** - 职场真相预警
- 📝 **待办清单** - 假装很忙
- 🌊 **摸鱼值统计** - 今日摸鱼时长
- 🔔 **桌面通知** - 优雅提醒
- 🎨 **多主题** - 霓虹/暗黑/简约

## 📦 安装

### macOS

```bash
curl -sSL https://github.com/zoe668668/moyu/releases/latest/download/moyu-darwin-arm64 -o moyu
chmod +x moyu
./moyu
```

### Linux

```bash
curl -sSL https://github.com/zoe668668/moyu/releases/latest/download/moyu-linux-amd64 -o moyu
chmod +x moyu
./moyu
```

### Go Install

```bash
go install github.com/zoe668668/moyu@latest
```

## 🚀 快速开始

```bash
# 启动摸鱼
moyu

# 开始摸鱼计时
moyu start

# 生成摸鱼借口
moyu excuse

# 毒鸡汤
moyu quote

# 查看待办
moyu todo

# 添加待办（假装很忙）
moyu todo add "正在分析数据..."
moyu todo add "准备开会材料..."

# 今日摸鱼统计
moyu stats
```

## 📸 截图

```
🐟 摸鱼小工具 v1.0.0
━━━━━━━━━━━━━━━━━━━━━━

⏱️  摸鱼计时: 00:15:32
📊  今日摸鱼: 1h 23m (▓▓▓▓░░░░░░░ 67%)

━━━━━━━━━━━━━━━━━━━━━━

今日摸鱼借口:
"我在思考产品方案"

毒鸡汤:
"上班就是为了下班"
```

## 🎲 摸鱼借口示例

- "我需要去税务局一趟"
- "肚子不舒服，去趟洗手间"
- "接个重要电话"
- "领导找我谈话"
- "我在处理一个紧急 bug"
- "开会"
- "准备周报"
- "整理文档"

## 📝 待办清单（摸鱼版）

```
✅ [摸鱼] 分析数据报告
✅ [摸鱼] 准备周会PPT
❌ [工作] 写代码 <- 假装没看到
```

## 🛠️ 开发

```bash
git clone https://github.com/zoe668668/moyu.git
cd moyu
go build -o moyu .
./moyu
```

## 🤝 贡献

欢迎提交 PR！一起让摸鱼更优雅。

## 📜 许可证

MIT License

---

⭐ **觉得有用？点个 Star 支持一下！** ⭐
