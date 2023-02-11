package xbox

import (
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

var (
	QSplit    func(any, any) string
	CSplit    func(any, any) string
	HSplit    func(any, any) string
	Oauth20   string
	PPsecure  string
	PPsecure2 string
	AuthUrl   string
)

func (in *Instance) GetPage() error {
	QSplit = func(s, sep any) string {
		return strings.Split(
			strings.Split(
				fmt.Sprintf("%v", s), fmt.Sprintf("%v", sep),
			)[1], `"`,
		)[0]
	}

	CSplit = func(s, sep any) string {
		return strings.Split(
			strings.Split(
				fmt.Sprintf("%v", s), fmt.Sprintf("%v", sep),
			)[1], `,`,
		)[0]
	}

	HSplit = func(s, id any) string {
		return strings.Split(
			strings.Split(
				fmt.Sprintf("%v", s), fmt.Sprintf(`id="%v" value="`, id),
			)[1], `">`,
		)[0]
	}

	req, err := http.NewRequest("GET", "https://account.microsoft.com/billing/redeem", nil)

	if err != nil {
		return err
	}

	req = in.AddHeaders(true, map[string]string{}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not get /redeem, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	in.OriginalRequest = QSplit(string(bodyText), `sCtx":"`)
	in.FlowToken = QSplit(string(bodyText), `"sFT":"`)
	in.ApiCanary = QSplit(string(bodyText), `apiCanary":"`)
	in.ClientReqId = QSplit(string(bodyText), `correlationId":"`)
	in.HpgReqId = QSplit(string(bodyText), `sessionId":"`)
	in.HpgAct = CSplit(string(bodyText), `"hpgact":`)
	in.HpgId = CSplit(string(bodyText), `"hpgid":`)
	Oauth20 = QSplit(string(bodyText), `urlMsaSignUp":"`)

	return nil
}

func (in *Instance) SubmitEmail() error {
	var data = strings.NewReader(`{"username":"` + in.Email + `","isOtherIdpSupported":true,"checkPhones":false,"isRemoteNGCSupported":true,"isCookieBannerShown":false,"isFidoSupported":true,"originalRequest":"` + in.OriginalRequest + `","country":"CA","forceotclogin":false,"isExternalFederationDisallowed":false,"isRemoteConnectSupported":false,"federationFlags":0,"isSignup":false,"flowToken":"` + in.FlowToken + `","isAccessPassSupported":true}`)

	req, err := http.NewRequest("POST", "https://login.microsoftonline.com/common/GetCredentialType?mkt=en-US", data)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:             `application/json`,
		`Accept-Language`:    `en-CA,en-GB;q=0.9,en-US;q=0.8,en;q=0.7`,
		`Connection`:         `keep-alive`,
		`Content-type`:       `application/json; charset=UTF-8`,
		`DNT`:                `1`,
		`Origin`:             `https://login.microsoftonline.com`,
		`Sec-Fetch-Dest`:     `empty`,
		`Sec-Fetch-Mode`:     `cors`,
		`Sec-Fetch-Site`:     `same-origin`,
		`User-Agent`:         in.UserAgent,
		`canary`:             in.ApiCanary,
		`client-request-id`:  in.ClientReqId,
		`hpgact`:             in.HpgAct,
		`hpgid`:              in.HpgId,
		`hpgrequestid`:       in.HpgReqId,
		`sec-ch-ua`:          `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:   `?0`,
		`sec-ch-ua-platform`: `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /GetCredentialType, status code: %v", resp.StatusCode)
	}

	return nil
}

func (in *Instance) Oauth() error {
	var destination string

	func() {
		Oauth20, err := strconv.Unquote(`"` + Oauth20 + `"`)

		if err != nil {
			return
		}

		destination = strings.ReplaceAll(Oauth20, `\u0026`, "&")
		destination = strings.Replace(destination, `signup=1&lw=1&fl=easi2&`, "", -1)

		params := url.Values{}
		params.Add("username", in.Email)
		params.Add("login_hint", in.Email)

		destination = fmt.Sprintf("%v&%v", string(destination), params.Encode())
	}()

	if destination == "" {
		return fmt.Errorf("could not get oauth link")
	}

	req, err := http.NewRequest("GET", destination, nil)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
		`Accept-Language`:           `en-CA,en;q=0.9`,
		`Connection`:                `keep-alive`,
		`DNT`:                       `1`,
		`Sec-Fetch-Dest`:            `document`,
		`Sec-Fetch-Mode`:            `navigate`,
		`Sec-Fetch-Site`:            `none`,
		`Sec-Fetch-User`:            `?1`,
		`Upgrade-Insecure-Requests`: `1`,
		`User-Agent`:                in.UserAgent,
		`sec-ch-ua`:                 `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:          `?0`,
		`sec-ch-ua-platform`:        `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /Oauth20, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	PPsecure = strings.Split(strings.Split(string(bodyText), `urlPostMsa:'`)[1], `'`)[0]
	in.PPft = strings.Split(strings.Split(string(bodyText), `value="`)[1], `"/>`)[0]

	return nil
}

func (in *Instance) SubmitPassword() error {
	data := url.Values{}

	for k, v := range map[string]string{
		`i13`:                   `0`,
		`login`:                 in.Email,
		`loginfmt`:              in.Email,
		`type`:                  `11`,
		`LoginOptions`:          `3`,
		`lrt`:                   "",
		`lrtPartition`:          "",
		"hisRegion":             "",
		`hisScaleUnit`:          ``,
		`passwd`:                in.Password,
		`ps`:                    `2`,
		`psRNGCDefaultType`:     ``,
		`psRNGCEntropy`:         ``,
		`psRNGCSLK`:             ``,
		`canary`:                ``,
		`ctx`:                   ``,
		`hpgrequestid`:          ``,
		`PPFT`:                  in.PPft,
		`PPSX`:                  "Pas",
		`NewUser`:               "1",
		`FoundMSAs`:             "",
		`fspost`:                "0",
		`i21`:                   `0`,
		`CookieDisclosure`:      `0`,
		`IsFidoSupported`:       `1`,
		`isSignupPost`:          `0`,
		`isRecoveryAttemptPost`: `0`,
		`i19`:                   `5294`,
	} {
		data.Add(k, v)
	}

	var encoded = strings.NewReader(data.Encode())

	req, err := http.NewRequest("POST", PPsecure, encoded)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
		`Accept-Language`:           `en-CA,en;q=0.9`,
		`Cache-Control`:             `max-age=0`,
		`Connection`:                `keep-alive`,
		`Content-Type`:              `application/x-www-form-urlencoded`,
		`DNT`:                       `1`,
		`Origin`:                    `https://login.live.com`,
		`Sec-Fetch-Dest`:            `document`,
		`Sec-Fetch-Mode`:            `navigate`,
		`Sec-Fetch-Site`:            `same-origin`,
		`Sec-Fetch-User`:            `?1`,
		`Upgrade-Insecure-Requests`: `1`,
		`User-Agent`:                in.UserAgent,
		`sec-ch-ua`:                 `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:          `?0`,
		`sec-ch-ua-platform`:        `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /PPsecure, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	PPsecure2 = strings.Split(strings.Split(string(bodyText), `urlPost:'`)[1], `'`)[0]
	in.Sft = strings.Split(strings.Split(string(bodyText), `sFT:'`)[1], `'`)[0]

	return nil

}

func (in *Instance) GetRedeemPage() error {
	data := url.Values{}

	for k, v := range map[string]string{
		"LoginOptions": "3",
		"type":         "28",
		"ctx":          "",
		"hpgrequestid": "",
		"PPFT":         in.Sft,
		"i19":          "4315",
	} {
		data.Add(k, v)
	}

	var encoded = strings.NewReader(data.Encode())

	req, err := http.NewRequest("POST", PPsecure2, encoded)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
		`Accept-Language`:           `en-CA,en;q=0.9`,
		`Cache-Control`:             `max-age=0`,
		`Connection`:                `keep-alive`,
		`Content-Type`:              `application/x-www-form-urlencoded`,
		`DNT`:                       `1`,
		`Origin`:                    `https://login.live.com`,
		`Sec-Fetch-Dest`:            `document`,
		`Sec-Fetch-Mode`:            `navigate`,
		`Sec-Fetch-Site`:            `same-origin`,
		`Sec-Fetch-User`:            `?1`,
		`Upgrade-Insecure-Requests`: `1`,
		`User-Agent`:                in.UserAgent,
		`sec-ch-ua`:                 `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:          `?0`,
		`sec-ch-ua-platform`:        `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /PPsecure, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	in.Pprid = HSplit(string(bodyText), "pprid")
	in.Nap = HSplit(string(bodyText), "NAP")
	in.Anon = HSplit(string(bodyText), "ANON")
	in.T = HSplit(string(bodyText), "t")
	AuthUrl = strings.Split(strings.Split(string(bodyText), `action="`)[1], `"`)[0]

	return nil
}

func (in *Instance) Auth() error {
	data := url.Values{}

	for k, v := range map[string]string{
		"pprid": in.Pprid,
		"NAP":   in.Nap,
		"ANON":  in.Anon,
		"t":     in.T,
	} {
		data.Add(k, v)
	}

	var encoded = strings.NewReader(data.Encode())

	req, err := http.NewRequest("POST", AuthUrl, encoded)

	if err != nil {
		return err
	}

	req = in.AddHeaders(false, map[string]string{
		`Accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
		`Accept-Language`:           `en-CA,en;q=0.9`,
		`Cache-Control`:             `max-age=0`,
		`Connection`:                `keep-alive`,
		`Content-Type`:              `application/x-www-form-urlencoded`,
		`DNT`:                       `1`,
		`Origin`:                    `https://login.live.com`,
		`Sec-Fetch-Dest`:            `document`,
		`Sec-Fetch-Mode`:            `navigate`,
		`Sec-Fetch-Site`:            `same-origin`,
		`Sec-Fetch-User`:            `?1`,
		`Upgrade-Insecure-Requests`: `1`,
		`User-Agent`:                in.UserAgent,
		`sec-ch-ua`:                 `"Not?A_Brand";v="8", "Chromium";v="` + in.ChromeVersion + `", "Google Chrome";v="` + in.ChromeVersion + `"`,
		`sec-ch-ua-mobile`:          `?0`,
		`sec-ch-ua-platform`:        `"macOS"`,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not post /PPsecure [02], status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	in.MsCv = QSplit(string(bodyText), `seedCv: "`)

	return nil
}
