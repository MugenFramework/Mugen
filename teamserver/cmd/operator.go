package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"Mugen/pkg/auth"

	"github.com/spf13/cobra"
)

var (
	operatorPlainPassword string
)

var CobraOperator = &cobra.Command{
	Use:   "operator",
	Short: "operator profile helpers",
}

var CobraOperatorHashPassword = &cobra.Command{
	Use:   "hash-password",
	Short: "emit PasswordKDF for a .yaotl operator (Argon2id over SHA3 login hash)",
	RunE: func(cmd *cobra.Command, args []string) error {
		plain := operatorPlainPassword
		if plain == "" {
			fmt.Fprint(os.Stderr, "Password: ")
			line, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil {
				return err
			}
			plain = strings.TrimSpace(line)
		}
		if plain == "" {
			return fmt.Errorf("empty password")
		}

		kdf, err := auth.EncodeOperatorPasswordKDF(plain)
		if err != nil {
			return err
		}
		fmt.Println(auth.FormatProfilePasswordKDFLine(kdf))
		fmt.Println("# Remove or comment out the legacy Password = \"...\" line after adding PasswordKDF.")
		return nil
	},
}

func init() {
	CobraOperatorHashPassword.Flags().StringVarP(&operatorPlainPassword, "password", "p", "", "operator password (avoid on shared shells; prefer stdin)")
	CobraOperator.AddCommand(CobraOperatorHashPassword)
	MugenCli.AddCommand(CobraOperator)
}