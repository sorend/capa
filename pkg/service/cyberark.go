package service

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-resty/resty/v2"
)

type CyberArkClient struct {
	client *resty.Client
	apiURL string
}

func NewCyberArkClient(caCertPath string, apiURL string) (*CyberArkClient, error) {
	client := resty.New()
	if caCertPath != "" {
		cert, err := os.ReadFile(caCertPath)
		if err != nil {
			return nil, err
		}
		client.SetRootCertificateFromString(string(cert))
	}
	if apiURL == "" {
		return nil, fmt.Errorf("no CyberArk vault URL provided, use -u/--url")
	}
	return &CyberArkClient{client: client, apiURL: apiURL}, nil
}

func (c *CyberArkClient) Login(username string, password string) (*CyberArkSession, error) {
	var successLogin string
	errorLogin := CyberArkLoginError{}
	if resp, err := c.client.R().
		SetBody(map[string]interface{}{"username": username, "password": password}).
		SetResult(&successLogin).
		SetError(&errorLogin).
		Post(fmt.Sprintf("%s/auth/RADIUS/Logon", c.apiURL)); err != nil {
		return nil, err
	} else if resp.IsError() {
		return nil, fmt.Errorf(errorLogin.ErrorMessage)
	} else {
		return &CyberArkSession{Token: successLogin}, nil
	}
}

func (c *CyberArkClient) GetAccounts(s *CyberArkSession) ([]*CyberArkAccount, error) {
	accounts := CyberArkAccounts{}
	if resp, err := c.client.R().
		SetHeader("accept", "application/json").
		SetHeader("authorization", s.Token).
		SetResult(&accounts).
		Get(fmt.Sprintf("%s/Accounts", c.apiURL)); err != nil {
		return nil, err
	} else if resp.IsError() {
		return nil, fmt.Errorf("Response is failure")
	} else {
		return accounts.Values, nil
	}
}

func (c *CyberArkClient) GetPassword(s *CyberArkSession, accountId string, machineName string) (string, error) {
	if resp, err := c.client.R().
		SetHeader("content-type", "application/json").
		SetHeader("accept", "application/json").
		SetHeader("authorization", s.Token).
		SetBody(map[string]interface{}{"reason": "Daily extract of passwords", "ActionType": "show", "Machine": machineName}).
		Post(fmt.Sprintf("%s/Accounts/%s/Password/Retrieve", c.apiURL, accountId)); err != nil {
		return "", err
	} else if resp.IsError() {
		return "", fmt.Errorf("Response is failure")
	} else {
		return strings.Replace(string(resp.Body()), "\"", "", 2), nil
	}
}

func (c *CyberArkClient) Logoff(s *CyberArkSession) error {
	_, err := c.client.R().
		SetHeader("content-type", "application/json").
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
