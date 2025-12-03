/*
Copyright © 2025 TL <onlytl.dev@gmail.com>
*/

package cmd

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var targetHost string

// clientCmd represents the client command
var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "启动 TCP 客户端（交互模式）",
	Run: func(cmd *cobra.Command, args []string) {
		startClient(targetHost)
	},
}

func init() {
	rootCmd.AddCommand(clientCmd)

	// set target
	clientCmd.Flags().StringVarP(&targetHost, "target", "t", "127.0.0.1:8080", "目标地址 (host:port)")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// clientCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// clientCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func startClient(address string) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatal().Err(err).Msg("连接服务器失败")
	}
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Error().Err(err).Msg("关闭连接失败")
		}
	}(conn)

	log.Info().Str("target", address).Msg("连接成功")
	fmt.Println("\x1b[33m发送指南:\x1b[0m")
	fmt.Println("  text <hello>   -> 发送普通文本")
	fmt.Println("  hex <AABBCC>   -> 发送十六进制数据")
	fmt.Print("\n> ")

	// 接收协程
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				fmt.Println("\n\x1b[31m[!] 服务器已断开\x1b[0m")
				os.Exit(0)
			}
			if n > 0 {
				prettyPrintReceived("SERVER", buf[:n])
			}
		}
	}()

	// 发送循环
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		raw := scanner.Text()
		parts := strings.Fields(raw)
		if len(parts) < 2 {
			if raw != "" {
				fmt.Println("格式错误，请使用: text <msg> 或 hex <AABB>")
			}
			fmt.Print("> ")
			continue
		}

		cmd := parts[0]
		data := parseInputData(cmd, parts[1:]) // 复用 server.go 里的那个解析函数 (如果是同一个包下可以直接调用)

		// 注意：如果 cmd/server.go 和 cmd/client.go 在同一个 package cmd 下，
		// parseInputData 函数是可以直接共享的，不需要重复写，
		// 但如果编译报错说 undefined，请确保你在同一个目录下。

		if len(data) > 0 {
			_, err := conn.Write(data)
			if err != nil {
				log.Error().Err(err).Msg("发送失败")
				break
			}
		}
		fmt.Print("> ")
	}
}
