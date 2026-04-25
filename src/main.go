package main

import (
	"io"
	"net/http"
	"os"
	"time"

	"github.com/chatmail/rpc-client-go/deltachat"
	"github.com/deltachat-bot/deltabot-cli-go/botcli"
	"github.com/spf13/cobra"
)

func downloadFile(url string, output string) {
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	out, err := os.Create(output)
	if err != nil {
		return
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return
	}
}

func runUpdate(interval time.Duration) {
	go downloadFile("https://raw.githubusercontent.com/igareck/vpn-configs-for-russia/refs/heads/main/WHITE-CIDR-RU-checked.txt", "vless.txt")

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		go downloadFile("https://raw.githubusercontent.com/igareck/vpn-configs-for-russia/refs/heads/main/WHITE-CIDR-RU-checked.txt", "vless.txt")
	}
}

func main() {
	go runUpdate(2 * time.Hour)

	cli := botcli.New("proxybot")

	cli.OnBotInit(func(cli *botcli.BotCli, bot *deltachat.Bot, cmd *cobra.Command, args []string) {

		bot.OnNewMsg(func(bot *deltachat.Bot, accId deltachat.AccountId, msgId deltachat.MsgId) {
			go func() {
				msg, _ := bot.Rpc.GetMessage(accId, msgId)
				if msg.FromId > deltachat.ContactLastSpecial {

					if msg.Text == "/help" || msg.Text == "/start" {
						bot.Rpc.MiscSendTextMessage(accId, msg.ChatId, `Это ProxyBot, бот для получения конфигураций прокси для обхода белых списков.
Команды:
/help - вывести это сообщение
/vpn - получить файл с конфигурациями
						`)
					}

					if msg.Text == "/vpn" {
						msgData := deltachat.MsgData{
							Text: "Вот файл с конфигурациями. Импортируй его в свой клиент и выбери сервер с наименьшим пингом",
							File: "vless.txt",
						}
						bot.Rpc.SendMsg(accId, msg.ChatId, msgData)
					}
				}
			}()
		})
	})
	cli.Start()
}
