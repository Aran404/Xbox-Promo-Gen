package xbox

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Instance struct {
	Client             tls_client.HttpClient
	Email              string
	Password           string
	UserAgent          string
	ChromeVersion      string
	OriginalRequest    string
	FlowToken          string
	ApiCanary          string
	ClientReqId        string
	HpgReqId           string
	HpgAct             string
	HpgId              string
	PPft               string
	Pprid              string
	Nap                string
	Anon               string
	T                  string
	Sft                string
	MsCv               string
	AuthorizationToken string
	XboxCode           string
}

type Config struct {
	License        string `json:"license"`
	Threads        int    `json:"threads"`
	Proxyless      bool   `json:"proxyless"`
	Fingerprinting struct {
		UserAgent     string `json:"userAgent"`
		ChromeVersion string `json:"chromeVersion"`
		ClientTimeout int    `json:"clientTimeout"`
	} `json:"fingerprinting"`
}

type GetTokenResponse []struct {
	Token     string `json:"token"`
	IsSuccess bool   `json:"isSuccess"`
}

type CheckCodeResponse struct {
	TokenState string `json:"tokenState"`
}
