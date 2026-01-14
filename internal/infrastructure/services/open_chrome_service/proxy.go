package chrome

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type IPInfo struct {
	CountryCode string `json:"countryCode"`
}

func (c *SafeClient) isProxyRussia(proxyAddr string) bool {
	if !strings.HasPrefix(proxyAddr, "http://") {
		proxyAddr = "http://" + proxyAddr
	}

	proxyURL, _ := url.Parse(proxyAddr)
	client := &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
		Timeout:   5 * time.Second,
	}

	resp, err := client.Get("http://ip-api.com/json")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var info IPInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return false
	}

	return info.CountryCode == "RU"
}

func (c *SafeClient) GetBestProxy() string {
	paidProxy := "ufJL95Um:9xhWmHQB@91.221.39.96:62520"
	if c.isProxyRussia(paidProxy) {
		return paidProxy
	}

	if c.isProxyRussia("127.0.0.1:9090") {
		c.logger.Info("Покупной прокси сдох! Переключился на ТЕЛЕФОН.")
		return "127.0.0.1:9090"
	}

	c.logger.Error(" ВСЕ КАНАЛЫ МЕРТВЫ! Интернет на сервере пропал.", nil)
	return ""
}
