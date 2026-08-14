package service

import (
	"fmt"
	"os"

	"github.com/enescakir/emoji"
	"github.com/schollz/progressbar/v3"
)

type CapaService struct {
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

func New(passwordFunc PasswordEntry, usePin bool, username string, password string, caCertPath string, vaultURL string) (*CapaService, error) {
	ca, err := NewCyberArkClient(caCertPath, vaultURL)
	if err != nil {
		return nil, err
	}
	return &CapaService{PasswordFunc: passwordFunc, UsePIN: usePin, Username: username, Password: password, ca: ca}, nil
}

func (c *CapaService) Sync(passCommand string, prefix string) error {
	machineName, err := os.Hostname() // needed for lookup of password
	if err != nil {
		return err
	}

	fmt.Printf("%v Opening pass store\n", emoji.SafetyVest)
	passStore := &PassStore{PassCommand: passCommand, Prefix: prefix}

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

	bar := progressbar.Default(int64(len(accounts)), fmt.Sprintf("%v Syncing...", emoji.AngryFaceWithHorns))

	for _, account := range accounts {
		accountPassword, err := c.ca.GetPassword(session, account.Id, machineName)
		if err != nil {
			return err
		}
		bar.Add(1)
		if err := passStore.Save(&CyberArkSecret{Username: account.Username, Domain: account.Domain, Password: accountPassword}); err != nil {
			return err
		}
	}

	fmt.Printf("%v All done\n", emoji.Rocket)
	return nil
}

func (c *CapaService) getPassword(description string, prompt string, password string) (string, error) {
	if password != "" {
		return password, nil
	}
	return c.PasswordFunc(description, prompt)
}

func (c *CapaService) caLogin() (*CyberArkSession, error) {
	password, err := c.getPassword("Enter your AD password", "Password:", c.Password)
	if err != nil {
		return nil, err
	}

	session, err := c.ca.Login(c.Username, password) // expect error on first
	if err == nil {
		return session, nil
	}
	if !c.UsePIN {
		return nil, err
	}

	pin, err := c.getPassword("Enter your authenticator token", "PIN:", "")
	if err != nil {
		return nil, err
	}
	return c.ca.Login(c.Username, pin)
}
