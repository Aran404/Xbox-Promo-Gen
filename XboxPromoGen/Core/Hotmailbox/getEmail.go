package email

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (in *Instance) GetEmail(domain string) (string, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("https://api.hotmailbox.me/mail/buy?apikey=%s&mailcode=%s&quantity=2", in.ApiKey, domain), nil)

	if err != nil {
		return "", err
	}

	resp, err := in.Client.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return "", err
	}

	var jsonBody struct {
		Code    int    `json:"Code"`
		Message string `json:"Message"`
		Data    struct {
			TotalAmountUsd float64 `json:"TotalAmountUsd"`
			Emails         []struct {
				Email    string `json:"Email"`
				Password string `json:"Password"`
			} `json:"Emails"`
		} `json:"Data"`
	}

	err = json.Unmarshal(bodyText, &jsonBody)

	if err != nil {
		return "", err
	}

	if jsonBody.Code != 0 {
		return "", fmt.Errorf(fmt.Sprintf("could not get email, error code: %d", jsonBody.Code))
	}

	for _, k := range jsonBody.Data.Emails {
		fmt.Printf("%s|%s\n", k.Email, k.Password)
	}

	emails := jsonBody.Data.Emails[0]

	in.Email = emails.Email
	in.Password = emails.Password
	return fmt.Sprintf("%s|%s", emails.Email, emails.Password), nil
}
