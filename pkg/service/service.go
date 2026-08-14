package service

import (
	"fmt"
	"github.com/enescakir/emoji"
	"github.com/schollz/progressbar/v3"
	"os"
)

type CahService struct {
	PasswordFunc PasswordEntry
	UsePIN       bool
	Username     string
	Password     string
	ca           *CyberArkClient
}

type CAPasswordOrErr struct {
	Account  *CyberArkAccount
	Password string
	Error    error
}

func New(passwordFunc PasswordEntry, usePin bool, username string, password string, caCertPath string, vaultURL string) (*CahService, error) {
	ca, err := NewCyberArkClient(caCertPath, vaultURL)
	if err != nil {
		return nil, err
	}
	return &CahService{PasswordFunc: passwordFunc, UsePIN: usePin, Username: username, Password: password, ca: ca}, nil
}

func (c *CahService) Sync(opCommand string, targetVault string) error {
	machineName, err := os.Hostname() // needed for lookup of password
	if err != nil {
		return err
	}

	fmt.Printf("%v Opening 1password vault\n", emoji.SafetyVest)
	onep, err := EnsureVault(opCommand, targetVault)
	if err != nil {
		return err
	}
	items, err := onep.List()
	if err != nil {
		return err
	}

	fmt.Printf("%v CyberArk login (approve on phone)\n", emoji.PileOfPoo)
	session, err := c.caLogin()
	if err != nil {
		return err
	}
	defer c.ca.Logoff(session)

	accounts, err := c.ca.GetAccounts(session)
	if err != nil {
		return err
	}

	bar := progressbar.Default(int64(len(accounts))*2, fmt.Sprintf("%v Syncing...", emoji.AngryFaceWithHorns))

	for _, account := range accounts {
		accountPassword, err := c.ca.GetPassword(session, account.Id, machineName)
		if err != nil {
			return err
		}
		bar.Add(1)
		onep.Save(&CyberArkSecret{Username: account.Username, Domain: account.Domain, Password: accountPassword}, items)
		bar.Add(1)
	}

	fmt.Printf("%v All done\n", emoji.Rocket)
	return nil
}

func (c *CahService) getPassword(description string, prompt string, password string) (string, error) {
	if password != "" {
		return password, nil
	}
	return c.PasswordFunc(description, prompt)
}

func (c *CahService) caLogin() (*CyberArkSession, error) {
	password, err := c.getPassword("Enter your AD password", "Password:", c.Password)
	if err != nil {
		return nil, err
	}

	session, err := c.ca.Login(c.Username, password) // expect error on first
	if err != nil && c.UsePIN {
		pin, err := c.getPassword("Enter your authenticator token", "PIN:", "")
		if err != nil {
			return nil, err
		}
		session, err = c.ca.Login(c.Username, pin)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return session, err
}
