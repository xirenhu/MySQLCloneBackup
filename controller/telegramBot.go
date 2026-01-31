package controller

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type telegramMessage struct {
	ChatID                int64  `json:"chat_id"`
	Text                  string `json:"text"`
	ParseMode             string `json:"parse_mode"`
	DisableWebPagePreview bool   `json:"disable_web_page_preview"`
}

func SendMessageToTelegramGroup(token string, chatID int64, message string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	telegramMessage := telegramMessage{
		ChatID:                chatID,
		Text:                  message,
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	}

	messageData, err := json.Marshal(telegramMessage)
	if err != nil {
		log.Printf("telegram发送信息失败，错误：%v\n", err)
		return err
	}

	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(messageData))
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	if err != nil {
		log.Printf("telegram发送信息失败，错误：%v\n", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram发送信息失败，Status code: %d", resp.StatusCode)
	}

	return nil
}
