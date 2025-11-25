package middleware

import (
	"net/http"
)

type RoundTripperFunc func(*http.Request) (*http.Response, error)
type Middleware func(http.RoundTripper) http.RoundTripper
type middlewareChain []Middleware

func (f RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func Chain(middlewares ...Middleware) http.RoundTripper {
	return middlewareChain(middlewares).Then(http.DefaultTransport)
}

func (mc middlewareChain) Then(final http.RoundTripper) http.RoundTripper {
	if final == nil {
		final = http.DefaultTransport
	}

	for i := len(mc) - 1; i >= 0; i-- {
		final = mc[i](final)
	}

	return final
}

func WithDefaultHeaders(next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	return RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "application/xml, text/html, */*")
		req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9")
		req.Header.Set("Referer", "https://mfc.samgk.ru/")
		req.Header.Set("Connection", "keep-alive")

		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "none")
		req.Header.Set("Sec-Fetch-User", "?1")
		req.Header.Set("Upgrade-Insecure-Requests", "1")

		return next.RoundTrip(req)
	})
}
