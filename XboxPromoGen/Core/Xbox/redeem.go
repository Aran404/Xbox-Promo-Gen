package xbox

import (
	"encoding/json"
	"fmt"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) GetToken() error {
	var Response GetTokenResponse
	req, err := http.NewRequest("GET", "https://account.microsoft.com/auth/acquire-onbehalf-of-token?scopes=MSComServiceMBISSL", nil)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:              `application/json, text/plain, */*`,
		`Accept-Language`:     `en-CA,en;q=0.9`,
		`Connection`:          `keep-alive`,
		`Correlation-Context`: `v=1,ms.b.tel.market=en-US,ms.b.tel.scenario=ust.amc.billing.redeemcode,ms.c.ust.scenarioStep=PageLoad`,
		`DNT`:                 `1`,
		`MS-CV`:               in.MsCv,
		`Referer`:             `https://account.microsoft.com/billing/redeem?refd=login.live.com`,
		`Sec-Fetch-Dest`:      `empty`,
		`Sec-Fetch-Mode`:      `cors`,
		`Sec-Fetch-Site`:      `same-origin`,
		`User-Agent`:          in.UserAgent,
		`X-Requested-With`:    `XMLHttpRequest`,
		`sec-ch-ua`:           `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:    `?0`,
		`sec-ch-ua-platform`:  `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /PPsecure [02], status code: %v", resp.StatusCode)
	}

	json.NewDecoder(resp.Body).Decode(&Response)

	if !Response[0].IsSuccess {
		return fmt.Errorf("%s", "could not get Wild Authorization Token")
	} else {
		in.AuthorizationToken = Response[0].Token
	}

	return nil
}

func (in *Instance) CheckCode() (string, error) {
	var Response CheckCodeResponse
	req, err := http.NewRequest("GET", "https://purchase.mp.microsoft.com/v7.0/tokenDescriptions/"+in.XboxCode+"?market=US&language=en-US&supportMultiAvailabilities=true", nil)

	if err != nil {
		return "", err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:             `application/json, text/javascript, */*; q=0.01`,
		`Accept-Language`:    `en-US,en;q=0.9`,
		`Authorization`:      `WLID1.0="` + in.AuthorizationToken + `"`,
		`Connection`:         `keep-alive`,
		`MS-CV`:              in.MsCv,
		`Origin`:             `https://www.microsoft.com`,
		`Referer`:            `https://www.microsoft.com/`,
		`Sec-Fetch-Dest`:     `empty`,
		`Sec-Fetch-Mode`:     `cors`,
		`Sec-Fetch-Site`:     `same-site`,
		`User-Agent`:         in.UserAgent,
		`sec-ch-ua`:          `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:   `?0`,
		`sec-ch-ua-platform`: `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return "", err
	}

	if resp.StatusCode == 404 {
		return "Invalid", nil
	}

	json.NewDecoder(resp.Body).Decode(&Response)

	return Response.TokenState, nil
}
