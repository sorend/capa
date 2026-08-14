package cmd

import (
	"fmt"
	"os"
	"os/user"
	"strings"

	"github.com/sorend/ca1p/pkg/service"
	"github.com/spf13/cobra"
)

var Username string
var Password string
var UsePIN bool
var VaultURL string
var CaCert string

var version = "dev"

var TargetVault string
var OpCommand string

var rootCmd = &cobra.Command{
	Use:          "ca1p",
	Short:        "ca1p: CyberArk to 1Password syncer",
	SilenceUsage: true,
	Version:      version,
	Long: `
ca1p: Commandline tool for extracting daily passwords from CyberArk into 1Password.`,
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync the password from Cyberark to 1Password",
	Long:  `Sync the passwords from Cyberark into 1Password by taking all passwords and putting into a specific 1Password Vault.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := service.New(service.TerminalPasswordEntry, UsePIN, Username, Password, CaCert, VaultURL)
		if err != nil {
			return err
		}
		return s.Sync(OpCommand, TargetVault)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%s", err)
		os.Exit(1)
	}
}

func init() {
	u, err := user.Current()
	if err != nil {
		panic(err)
	}

	splitUsername := strings.Split(u.Username, "\\")
	username := splitUsername[len(splitUsername)-1]
	rootCmd.PersistentFlags().StringVarP(&Username, "username", "", username, "AD username")
	rootCmd.PersistentFlags().StringVarP(&Password, "password", "p", "", "Provide AD password on commandline (otherwise asked)")
	rootCmd.PersistentFlags().BoolVarP(&UsePIN, "pin", "P", false, "Use authenticator PIN (default is that authenticator is set for phone login mode")
	rootCmd.PersistentFlags().StringVarP(&VaultURL, "url", "u", "", "URL of the CyberArk vault")
	rootCmd.PersistentFlags().StringVarP(&CaCert, "cacert", "", "", "CA certificate (PEM) to trust for the CyberArk vault")

	syncCmd.Flags().StringVarP(&TargetVault, "vault", "v", "Cyberark", "The vault to use")
	syncCmd.Flags().StringVarP(&OpCommand, "op-command", "O", "op", "The `op` command to use")

	rootCmd.AddCommand(syncCmd)
}
