package service

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/go-resty/resty/v2"
)

type CyberArkClient struct {
	client *resty.Client
	apiURL string
}

type cyberArkLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewCyberArkClient(caCertPath string, apiURL string) (*CyberArkClient, error) {
	client := resty.New()
	if apiURL == "" {
		return nil, errors.New("no CyberArk vault URL provided, use -u/--url")
	}
	if caCertPath != "" {
		cert, err := os.ReadFile(caCertPath)
		if err != nil {
			return nil, err
		}
		client.SetRootCertificateFromString(string(cert))
	}
	return &CyberArkClient{client: client, apiURL: apiURL}, nil
}

func (c *CyberArkClient) Login(username string, password string) (*CyberArkSession, error) {
	var session CyberArkSession
	var errorLogin CyberArkLoginError
	resp, err := c.client.R().
		SetBody(&cyberArkLoginRequest{Username: username, Password: password}).
		SetResult(&session.Token).
		SetError(&errorLogin).
		Post(fmt.Sprintf("%s/auth/RADIUS/Logon", c.apiURL))
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, errors.New(errorLogin.ErrorMessage)
	}
	return &session, nil
}

func (c *CyberArkClient) GetAccounts(s *CyberArkSession) ([]*CyberArkAccount, error) {
	var accounts CyberArkAccounts
	resp, err := c.client.R().
		SetHeader("authorization", s.Token).
		SetResult(&accounts).
		Get(fmt.Sprintf("%s/Accounts", c.apiURL))
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, errors.New("response is failure 1")
	}
	return accounts.Values, nil
}

func (c *CyberArkClient) GetPassword(s *CyberArkSession, accountId string, machineName string) (string, error) {
	resp, err := c.client.R().
		SetHeader("authorization", s.Token).
		SetBody(map[string]any{
			"reason":     "Daily extract of passwords",
			"ActionType": "show",
			"Machine":    machineName,
		}).
		Post(fmt.Sprintf("%s/Accounts/%s/Password/Retrieve", c.apiURL, accountId))
	if err != nil {
		return "", err
	}
	if resp.IsError() {
		return "", errors.New("response is failure 2")
	}
	return strings.Replace(string(resp.Body()), "\"", "", 2), nil
}

func (c *CyberArkClient) Logoff(s *CyberArkSession) error {
	_, err := c.client.R().
		SetHeader("authorization", s.Token).
		SetBody(`{}`).
		Post(fmt.Sprintf("%s/auth/Logoff", c.apiURL))
	return err
}

type CyberArkAccounts struct {
	Values []*CyberArkAccount `json:"value"`
}

type CyberArkAccount struct {
	Id       string `json:"id"`
	Username string `json:"userName"`
	Domain   string `json:"address"`
}

type CyberArkSession struct {
	Token string
}

type CyberArkLoginError struct {
	ErrorMessage string `json:"ErrorMessage"`
}
