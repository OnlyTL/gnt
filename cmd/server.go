/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/

package cmd

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var port string

type ClientManager struct {
	clients map[string]net.Conn // 存储连接：key是地址, value是连接对象
	lock    sync.RWMutex        // 读写锁，防止并发冲突
}

var manager = ClientManager{
	clients: make(map[string]net.Conn),
}

func (m *ClientManager) Add(conn net.Conn) {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.clients[conn.RemoteAddr().String()] = conn
}

func (m *ClientManager) Remove(addr string) {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.clients, addr)
}

func (m *ClientManager) List() []string {
	m.lock.RLock()
	defer m.lock.RUnlock()
	keys := make([]string, 0, len(m.clients))
	for k := range m.clients {
		keys = append(keys, k)
	}
	return keys
}

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动 TCP 服务端（交互模式）",
	Run: func(cmd *cobra.Command, args []string) {
		startServer(port)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	// set port
	serverCmd.Flags().StringVarP(&port, "port", "p", "8080", "监听端口")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serverCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serverCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func startServer(port string) {
	addr := ":" + port
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal().Err(err).Msg("监听启动失败")
	}
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Error().Err(err).Msg("监听关闭失败")
		}
	}(listener)

	log.Info().Str("addr", addr).Msg("TCP 服务端就绪")
	fmt.Println("\x1b[33m指令指南:\x1b[0m")
	fmt.Println("  ls                  -> 查看连接")
	fmt.Println("  text <msg>          -> 群发文本")
	fmt.Println("  hex <AABBCC>        -> 群发十六进制")
	fmt.Println("  @<ip> text <msg>    -> 指定发送文本")
	fmt.Println("  @<ip> hex <AABBCC>  -> 指定发送Hex")
	fmt.Println("  exit                -> 退出")
	fmt.Println("  help                -> 显示帮助")
	fmt.Print("\n> ")

	go handleServerInput()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		manager.Add(conn)
		log.Info().Str("remote", conn.RemoteAddr().String()).Msg("客户端连接")
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	remote := conn.RemoteAddr().String()
	defer func() {
		err := conn.Close()
		if err != nil {
			log.Error().Err(err).Msg("关闭连接失败")
			return
		}
		manager.Remove(remote)
		log.Warn().Str("remote", remote).Msg("客户端断开")
	}()

	// 缓冲区 4KB
	buf := make([]byte, 4096)
	for {
		// 使用 Read 而不是 ReadString，以支持二进制
		n, err := conn.Read(buf)
		if err != nil {
			return
		}
		if n > 0 {
			// 调用 prettyPrintReceived 美化输出
			prettyPrintReceived(remote, buf[:n])
		}
	}
}

func handleServerInput() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		raw := scanner.Text()
		parts := strings.Fields(raw) // 按空格分割
		if len(parts) == 0 {
			fmt.Print("> ")
			continue
		}

		cmd := parts[0]

		manager.lock.RLock()

		switch {
		case cmd == "ls":
			fmt.Println("\n--- 在线客户端 ---")
			for i, c := range manager.List() {
				fmt.Printf("[%d] %s\n", i+1, c)
			}
			fmt.Println("------------------")

		case cmd == "text" || cmd == "hex":
			// 群发逻辑
			data := parseInputData(cmd, parts[1:])
			if len(data) > 0 {
				for _, c := range manager.clients {
					write, err := c.Write(data)
					if err != nil {
						log.Error().Err(err).Int("write", write).Msg("发送失败")
						return
					}
				}
				log.Info().Int("count", len(manager.clients)).Msg("广播发送完成")
			}

		case strings.HasPrefix(cmd, "@"):
			// 定向发送逻辑: @127.0.0.1:xxx text hello
			target := strings.TrimPrefix(cmd, "@")
			if len(parts) < 3 {
				fmt.Println("错误: 参数不足。格式: @ip type content")
				break
			}
			subCmd := parts[1] // text 或 hex
			data := parseInputData(subCmd, parts[2:])

			if conn, ok := manager.clients[target]; ok {
				write, err := conn.Write(data)
				if err != nil {
					log.Error().Err(err).Int("write", write).Msg("发送失败")
					return
				}
				log.Info().Str("to", target).Msg("发送成功")
			} else {
				log.Error().Str("target", target).Msg("客户端不存在")
			}

		case cmd == "exit":
			os.Exit(0)
			return
		case cmd == "help":
			fmt.Println("\x1b[33m指令指南:\x1b[0m")
			fmt.Println("  ls                  -> 查看连接")
			fmt.Println("  text <msg>          -> 群发文本")
			fmt.Println("  hex <AABBCC>        -> 群发十六进制")
			fmt.Println("  @<ip> text <msg>    -> 指定发送文本")
			fmt.Println("  @<ip> hex <AABBCC>  -> 指定发送Hex")
			fmt.Println("  exit                -> 退出")
		default:
			fmt.Println("未知指令。请使用: text, hex, ls, @ip ...")
		}
		manager.lock.RUnlock()
		fmt.Print("> ")
	}
}

// 辅助函数：解析用户输入 (text hello -> []byte, hex AABB -> []byte)
func parseInputData(typeCmd string, contentParts []string) []byte {
	content := strings.Join(contentParts, " ")

	if typeCmd == "text" {
		return []byte(content)
	} else if typeCmd == "hex" {
		// 去掉空格，允许用户输入 AA BB CC
		cleanHex := strings.ReplaceAll(content, " ", "")
		data, err := hex.DecodeString(cleanHex)
		if err != nil {
			fmt.Printf("\x1b[31mHex 解析错误: %v\x1b[0m\n", err)
			return nil
		}
		return data
	}
	return nil
}
