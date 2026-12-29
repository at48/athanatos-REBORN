package requests

import (
	"Athanatos/core/env_helper"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func Sendhttp(url string, method string, data []byte) string {

	TOKEN := env_helper.Env.BOT_TOKEN
	client := &http.Client{}

	var req *http.Request

	if data != nil {
		req, _ = http.NewRequest(method, url, bytes.NewBuffer(data))
	} else {
		req, _ = http.NewRequest(method, url, nil)
	}

	req.Header.Set("Authorization", "Bot "+TOKEN)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if env_helper.Env.DEBUG_MODE {
		printRateLimitInfo(req, resp)
	}

	data, _ = io.ReadAll(resp.Body)

	return string(data)
}

func printRateLimitInfo(req *http.Request, resp *http.Response) {
	headerValue := func(name string) string {
		if value := resp.Header.Get(name); value != "" {
			return value
		}
		return "n/a"
	}

	fmt.Printf("[API] %s %s%s status=%s remaining=%s/%s reset_after=%ss reset=%s bucket=%s scope=%s retry_after=%s global=%s\n",
		req.Method,
		req.URL.Host,
		safeRequestPath(req),
		resp.Status,
		headerValue("X-RateLimit-Remaining"),
		headerValue("X-RateLimit-Limit"),
		headerValue("X-RateLimit-Reset-After"),
		headerValue("X-RateLimit-Reset"),
		headerValue("X-RateLimit-Bucket"),
		headerValue("X-RateLimit-Scope"),
		headerValue("Retry-After"),
		headerValue("X-RateLimit-Global"),
	)
}

func safeRequestPath(req *http.Request) string {
	segments := strings.Split(req.URL.EscapedPath(), "/")
	for i := 0; i+2 < len(segments); i++ {
		if segments[i] == "webhooks" {
			segments[i+2] = "[REDACTED]"
			break
		}
	}
	return strings.Join(segments, "/")
}
