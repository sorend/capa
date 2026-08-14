package service

import (
	"encoding/json"
	"os"
	"os/exec"
	"fmt"
)

// Run "op" command
func runOp(opCommand string, arg ...string) ([]byte, error) {
	cmd := exec.Command(opCommand, arg...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Ensures Vault is available
func EnsureVault(opCommand string, vaultName string) (*OnePasswordStore, error) {
	var res OnePasswordStore
	res.OpCommand = opCommand

	output, err := runOp(opCommand, "vault", "list", "--format=json")
	if err != nil {
		return nil, err
	}
	var vaults []Vault
	if err = json.Unmarshal(output, &vaults); err != nil {
		return nil, err
	}
	for _, v := range vaults {
		if v.Name == vaultName {
			res.Vault = &v
			return &res, nil
		}
	}

	// create the vault
	output, err = runOp(opCommand, "vault", "create", vaultName, "--format=json")
	if err != nil {
		return nil, err
	}
	var newVault Vault
	if err = json.Unmarshal(output, &newVault); err != nil {
		return nil, err
	}

	res.Vault = &newVault
	return &res, nil
}


func opUpdateItem(opCommand string, vaultId string, secret *CyberArkSecret, item *Item) (error) {
	_, err := runOp(opCommand, "item", "edit", item.Id, fmt.Sprintf("username=%s", secret.Username), fmt.Sprintf("password=%s", secret.Password), "--format=json")
	return err
}

func opCreateItem(opCommand string, vaultId string, secret *CyberArkSecret, title string) (error) {
	_, err := runOp(opCommand, "item", "create", "--category=login", "--title", title, "--vault", vaultId, fmt.Sprintf("username=%s", secret.Username), fmt.Sprintf("password=%s", secret.Password), "--format=json")
	return err
}

func opSyncSecret(opCommand string, vaultId string, secret *CyberArkSecret, items []*Item) (error) {
	title := fmt.Sprintf("%s@%s", secret.Username, secret.Domain)
	for _, item := range items {
		if item.Title == title {
			return opUpdateItem(opCommand, vaultId, secret, item)
		}
	}
	return opCreateItem(opCommand, vaultId, secret, title)
}

func (c *OnePasswordStore) List() ([]*Item, error) {
	// list current items
	output, err := runOp(c.OpCommand, "item", "list", "--categories=login", "--vault", c.Vault.Id, "--format=json")
	if err != nil {
		return nil, err
	}
	var items []*Item
	if err = json.Unmarshal(output, &items); err != nil {
		return nil, err
	}
	return items, err
}

func (c *OnePasswordStore) Save(secret *CyberArkSecret, items []*Item) (error) {
	if err := opSyncSecret(c.OpCommand, c.Vault.Id, secret, items); err != nil {
		return err
	} else {
		return nil
	}
}

type Vault struct {
	Id string `json:"id"`
	Name string `json:"name"`
}

type Item struct {
	Id string `json:"id"`
	Title string `json:"title"`
}

type OnePasswordStore struct {
	OpCommand string
	Vault *Vault
}

type CyberArkSecret struct {
	Username string `json:"u"`
	Domain string `json:"d"`
	Password string `json:"p"`
}
