package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Colors
const (
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
	reset   = "\033[0m"
	bold    = "\033[1m"
)

// Excuses for leaving work
var excuses = []string{
	"我需要去税务局一趟",
	"肚子不舒服，去趟洗手间",
	"接个重要电话",
	"领导找我谈话",
	"我在处理一个紧急 bug",
	"开会",
	"准备周报",
	"整理文档",
	"等客户回复",
	"在写文档",
	"debug 一个复杂问题",
	"review 代码",
	"和产品经理沟通需求",
	"去打印文件",
	"拿快递",
	"买杯咖啡提神",
	"站一会儿对身体好",
	"让眼睛休息一下",
	"思考技术方案",
	"研究新技术",
}

// Toxic quotes
var quotes = []string{
	"上班就是为了下班",
	"工资奴",
	"干一行恨一行",
	"只要我没有道德，就没有人能绑架我",
	"打工而已，别太上头",
	"摸鱼摸得好，证明领导没头脑",
	"带薪拉屎是对公司最基本的尊重",
	"工作是为了不工作",
	"周一到周五做个人，周末做自己",
	"上班哪有不发疯的",
	"离职是最好的涨薪",
	"打工人的命也是命",
	"我上班就是为了下班",
	"摸鱼是对996的抗议",
	"钱难赚，屎难吃",
}

// Todo item
type Todo struct {
	text     string
	completed bool
	isWork   bool // true = real work, false = fake "working"
}

var todos []Todo
var startTime time.Time
var totalMoyuTime time.Duration

func main() {
	// Parse flags
	start := flag.Bool("start", false, "Start moyu timer")
	excuse := flag.Bool("excuse", false, "Generate an excuse")
	quote := flag.Bool("quote", false, "Show toxic workplace quote")
	stats := flag.Bool("stats", false, "Show today's moyu stats")
	todo := flag.Bool("todo", false, "Show todo list")
	addTodo := flag.String("add", "", "Add a todo item")
	theme := flag.String("theme", "default", "Color theme (default, neon, dark)")
	noColor := flag.Bool("no-color", false, "Disable colors")
	flag.Parse()

	// Load data
	loadData()

	// Handle commands
	if *start {
		startMoyu()
		return
	}

	if *excuse {
		showExcuse()
		return
	}

	if *quote {
		showQuote()
		return
	}

	if *stats {
		showStats()
		return
	}

	if *addTodo != "" {
		addTodoItem(*addTodo)
		return
	}

	if *todo {
		showTodos()
		return
	}

	// Default: show main interface
	showMain()
}

func loadData() {
	// Initialize with some fake todos
	if len(todos) == 0 {
		todos = []Todo{
			{text: "正在分析数据报告...", completed: true, isWork: false},
			{text: "准备周会PPT...", completed: true, isWork: false},
			{text: "写代码 <- 假装没看到", completed: false, isWork: true},
		}
	}
}

func showMain() {
	// Random daily excuse and quote
	dailyExcuse := excuses[rand.Intn(len(excuses))]
	dailyQuote := quotes[rand.Intn(len(quotes))]

	elapsed := time.Since(startTime)
	hours := int(elapsed.Hours())
	minutes := int(elapsed.Minutes()) % 60
	seconds := int(elapsed.Seconds()) % 60

	fmt.Println(bold + cyan + "🐟 摸鱼小工具 v1.0.0" + reset)
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	fmt.Println()

	fmt.Printf("%s⏱️  摸鱼计时: %02d:%02d:%02d%s\n", yellow, hours, minutes, seconds, reset)
	
	// Moyu percentage (fake fun stat)
	moyuPercent := 67
	fmt.Printf("%s📊 今日摸鱼: %dh %dm (%s %d%%%s)\n", 
		cyan, hours, minutes, green, moyuPercent, reset)
	
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	fmt.Println()

	// Daily tips
	fmt.Printf("%s今日摸鱼借口:%s\n", magenta, reset)
	fmt.Printf("  %s\"%s\"%s\n", white, dailyExcuse, reset)
	fmt.Println()

	fmt.Printf("%s毒鸡汤:%s\n", red, reset)
	fmt.Printf("  %s\"%s\"%s\n", white, dailyQuote, reset)
	fmt.Println()

	// Quick commands
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	fmt.Println(bold + white + "快捷命令:" + reset)
	fmt.Printf("  %smoyu --start    %s 开始摸鱼计时%s\n", green, cyan, reset)
	fmt.Printf("  %smoyu --excuse   %s 生成摸鱼借口%s\n", green, cyan, reset)
	fmt.Printf("  %smoyu --quote   %s 毒鸡汤%s\n", green, cyan, reset)
	fmt.Printf("  %smoyu --todo    %s 待办清单%s\n", green, cyan, reset)
	fmt.Printf("  %smoyu --stats   %s 摸鱼统计%s\n", green, cyan, reset)
}

func startMoyu() {
	startTime = time.Now()
	fmt.Println(green + "🐟 摸鱼开始！开始计时..." + reset)
	fmt.Println(yellow + "输入 moyu --stats 查看摸鱼时长" + reset)
}

func showExcuse() {
	excuse := excuses[rand.Intn(len(excuses))]
	fmt.Println()
	fmt.Println(bold + green + "🎲 摸鱼借口:" + reset)
	fmt.Println()
	fmt.Println(white + "  \"" + excuse + "\"" + reset)
	fmt.Println()
}

func showQuote() {
	quote := quotes[rand.Intn(len(quotes))]
	fmt.Println()
	fmt.Println(bold + red + "💬 毒鸡汤:" + reset)
	fmt.Println()
	fmt.Println(white + "  \"" + quote + "\"" + reset)
	fmt.Println()
}

func showStats() {
	elapsed := time.Since(startTime)
	hours := int(elapsed.Hours())
	minutes := int(elapsed.Minutes()) % 60

	fmt.Println()
	fmt.Println(bold + cyan + "📊 今日摸鱼统计" + reset)
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	fmt.Printf("  %s摸鱼时长: %dh %dm%s\n", yellow, hours, minutes, reset)
	fmt.Printf("  %s摸鱼等级: %s%s\n", cyan, green, getMoyuLevel(hours), reset)
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
}

func getMoyuLevel(hours int) string {
	switch {
	case hours < 1:
		return "菜鸡摸鱼"
	case hours < 2:
		return "入门摸鱼"
	case hours < 4:
		return "熟练摸鱼"
	case hours < 6:
		return "摸鱼大师"
	default:
		return "传说摸鱼"
	}
}

func addTodoItem(text string) {
	isWork := strings.Contains(text, "工作") || strings.Contains(text, "写代码")
	todos = append(todos, Todo{text: text, completed: false, isWork: isWork})
	fmt.Printf("%s✓ 已添加待办: %s%s\n", green, white, text)
}

func showTodos() {
	fmt.Println()
	fmt.Println(bold + cyan + "📝 待办清单" + reset)
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	
	for i, todo := range todos {
		status := "❌"
		if todo.completed {
			status = "✅"
		}
		
		// Fake work items are harder to see
		if todo.isWork {
			fmt.Printf("  %s [%d] %s %s%s\n", status, i+1, yellow, todo.text, reset)
		} else {
			fmt.Printf("  %s [%d] %s %s%s\n", status, i+1, green, todo.text, reset)
		}
	}
	fmt.Println(cyan + "━━━━━━━━━━━━━━━━━━━━━━" + reset)
	fmt.Printf("使用 %s--add \"任务\"%s 添加待办\n", green, reset)
}

// Helper to run desktop notification (macOS)
func notify(title, message string) {
	cmd := exec.Command("osascript", "-e", 
		fmt.Sprintf(`display notification "%s" with title "%s"`, message, title))
	cmd.Run()
}
