package xbox

import (
	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) AddHeaders(common bool, headers map[string]string, req *http.Request) *http.Request {
	if common {
		for k, v := range map[string]string{
			`Accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
			`Accept-Language`:           `en-CA,en-GB;q=0.9,en-US;q=0.8,en;q=0.7`,
			`Connection`:                `keep-alive`,
			`DNT`:                       `1`,
			`Sec-Fetch-Dest`:            `document`,
			`Sec-Fetch-Mode`:            `navigate`,
			`Sec-Fetch-Site`:            `none`,
			`Sec-Fetch-User`:            `?1`,
			`Upgrade-Insecure-Requests`: `1`,
			`User-Agent`:                `Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36`,
			`sec-ch-ua`:                 `"Not?A_Brand";v="8", "Chromium";v="108", "Google Chrome";v="108"`,
			`sec-ch-ua-mobile`:          `?0`,
			`sec-ch-ua-platform`:        `"macOS"`,
		} {
			req.Header.Set(k, v)
		}
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return req
}

func Ok(n int) bool {
	for _, v := range []int{200, 201, 204} {
		if v == n {
			return true
		}
	}

	return false
}
