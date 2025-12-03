/*
Copyright © 2025 TL <onlytl.dev@gmail.com>
*/

package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gnt",
	Short: "Go Net Tool - TCP 调试工具",
	// 初始化日志
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		output := zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"}
		// 自定义日志等级颜色
		output.FormatLevel = func(i interface{}) string {
			var l string
			if ll, ok := i.(string); ok {
				switch ll {
				case "info":
					l = "\x1b[32mINFO\x1b[0m" // 绿色
				case "warn":
					l = "\x1b[33mWARN\x1b[0m" // 黄色
				case "error":
					l = "\x1b[31mERRO\x1b[0m" // 红色
				default:
					l = strings.ToUpper(ll)
				}
			} else {
				if i == nil {
					l = "????"
				} else {
					l = strings.ToUpper(fmt.Sprintf("%s", i))
				}
			}
			return fmt.Sprintf("| %-4s |", l)
		}

		// 自定义消息颜色
		output.FormatMessage = func(i interface{}) string {
			return fmt.Sprintf("\x1b[36m%s\x1b[0m", i) // 青色文字
		}

		log.Logger = log.Output(output)
	},
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.gnt.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// --- 通用工具函数：美化输出收到的数据 ---
func prettyPrintReceived(source string, data []byte) {
	timeStr := time.Now().Format("15:04:05")

	// 打印头部
	fmt.Printf("\n\x1b[90m[%s]\x1b[0m \x1b[32m◄ IN\x1b[0m  \x1b[35m%s\x1b[0m\n",
		timeStr, source)

	// -----------------------------
	//  使用更可靠的文本/二进制判断
	// -----------------------------
	isBinary := !isTextData(data)

	if isBinary {
		// --- HEX 模式 ---
		fmt.Printf("      \x1b[33m[HEX]\x1b[0m % X\n", data)

		// ASCII 预览，不可打印替换为 '.'
		cleanStr := strings.Map(func(r rune) rune {
			if r >= 32 && r <= 126 {
				return r
			}
			return '.'
		}, string(data))

		fmt.Printf("      \x1b[33m[TXT]\x1b[0m %s\n", cleanStr)

	} else {
		// --- 纯文本模式 ---
		str := strings.TrimRight(string(data), "\r\n")
		fmt.Printf("      \x1b[36m[MSG]\x1b[0m %s\n", str)
	}

	fmt.Print("\x1b[90m----------------------------------------\x1b[0m\n> ")
}

// ---------------------------------------------------------
// 更可靠的文本/二进制检测：业内常用算法（Wireshark 同级）
// ---------------------------------------------------------
func isTextData(data []byte) bool {
	if len(data) == 0 {
		return true
	}

	// UTF-8 检测：非法字节序认为是二进制
	if !utf8.Valid(data) {
		return false
	}

	// 检查不可打印字符比例
	nonPrintable := 0
	for _, b := range data {
		// 允许标准控制符
		if b == '\r' || b == '\n' || b == '\t' {
			continue
		}
		// 标准 ASCII 可打印字符范围
		if b < 32 || b > 126 {
			nonPrintable++
		}
	}

	// 如果不可打印字符超过 10%，判定为二进制
	ratio := float64(nonPrintable) / float64(len(data))
	return ratio <= 0.10
}
