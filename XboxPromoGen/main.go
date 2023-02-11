package main

import (
	auth "XboxPromoGen/Core/Auth"
	client "XboxPromoGen/Core/Client"
	utils "XboxPromoGen/Core/Utils"
	xbox "XboxPromoGen/Core/Xbox"
	"strings"
	"sync"
)

var (
	Config       xbox.Config
	MailAccounts *utils.Iterator
	Proxies      *utils.Iterator
	Codes        []string
	Wg           sync.WaitGroup
	name         string = "Xbox Promo Checker"
	ownerid      string = "LCDmGSlZxE"
	version      string = "1.0"
)

func createThread(proxy, account, xboxCode string) {
	defer func() {
		if r := recover(); r != nil {
			utils.LogError("Goroutine Panicked: %v", r)
		}
		Wg.Done()
	}()

	tlsClient, err := client.NewTlsClient(proxy, Config.Fingerprinting.ChromeVersion, true, 60)

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	var (
		s               []string
		email, password string
		mutex           sync.Mutex
	)

	s = strings.Split(account, "|")
	email, password = s[0], s[1]

	in := xbox.Instance{
		Client:    tlsClient,
		UserAgent: Config.Fingerprinting.UserAgent,
		Email:     email,
		Password:  password,
		XboxCode:  xboxCode,
	}

	err = in.GetPage()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.SubmitEmail()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.Oauth()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.SubmitPassword()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.GetRedeemPage()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.Auth()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	err = in.GetToken()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	status, err := in.CheckCode()

	if err != nil {
		utils.LogError("%v%v", strings.ToUpper(err.Error()[0:1]), err.Error()[1:])
		return
	}

	switch status {
	case "Active":
	case "Redeemed":
		mutex.Lock()
		utils.LogError("Used Xbox Code    >> %v", in.XboxCode)
		mutex.Unlock()
	case "Invalid":
		mutex.Lock()
		utils.LogError("Invalid Xbox Code >> %v", in.XboxCode)
		mutex.Unlock()
	default:
		mutex.Lock()
		utils.LogError("Xbox Code, %v >> %v", status, in.XboxCode)
		mutex.Unlock()
	}

}

func init() {
	utils.Clear()

	auth.Api(name, ownerid, version)
	auth.Init()

	Config = utils.LoadConfig("./config.json")

	auth.License(Config.License)

	MailAccounts = utils.NewFromFile("Data/accounts.txt")

	if !Config.Proxyless {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}

	Codes = utils.Readlines("Data/codes.txt")
}

func main() {

	guard := make(chan struct{}, Config.Threads)

	for _, code := range Codes {
		guard <- struct{}{}
		Wg.Add(1)
		var Proxy string

		if !Config.Proxyless {
			Proxy = Proxies.Next()
		}

		go func(s string) {
			createThread(Proxy, MailAccounts.Next(), s)
			<-guard
		}(code)
	}

	Wg.Wait()
}
