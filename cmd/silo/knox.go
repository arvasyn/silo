package silo

import (
	"fmt"
	"os"
	"strings"

	"github.com/arvasyn/silo/internal/services/knox"
	"github.com/spf13/cobra"
)

var knoxCmd = &cobra.Command{
	Use:   "knox [generate] [aes|hmac]",
	Short: "Manage knox keys",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "generate":
			identity := args[1]

			key, err := knox.Create(32, identity)
			if err != nil {
				println("Failed to create knox key:", err.Error())
			}

			println(fmt.Sprintf("Your %s Knox key is: %s\nKeep this safe! You won't be able to see it again.", identity, key))
			return
		case "delete":
			dataDirectory := strings.TrimSuffix(os.Getenv("DATA_DIRECTORY"), "/") + "/"
			var confirm bool

			println("WARNING! THIS WILL MAKE ALL DATABASE ENTRIES USED WITH THIS KEY UNREADABLE. ARE YOU SURE YOU WANT TO DO THIS?")

			_, err := fmt.Scan(&confirm)
			if err != nil {
				println("Failed to read confirmation:", err.Error())
				return
			}

			if args[1] != "aes" || args[1] != "hmac" {
				println("You must specify a key.")
				return
			}

			if confirm {
				err := os.Remove(dataDirectory + fmt.Sprintf("%s-key-test.txt", args[1]))
				if err != nil {
					println("Failed to remove key:", err.Error())
					return
				}

				println(fmt.Sprintf("%s has successfully been deleted.", args[1]))
				return
			}

			return
		}
	},
}
