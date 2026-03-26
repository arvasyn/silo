package silo

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var adminCmd = &cobra.Command{
	Use:   "admin [add|remove] [name]",
	Short: "Manages administrator accounts",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		dataDirectory := strings.TrimSuffix(os.Getenv("DATA_DIRECTORY"), "/") + "/"
		filePath := dataDirectory + "administrators.db"

		name := args[1]

		switch args[0] {
		case "add":
			token := rand.Text()
			hash := sha256.Sum256([]byte(token))
			encoded := base64.StdEncoding.EncodeToString(hash[:])

			file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
			if err != nil {
				println("Error creating administrators database:", err.Error())
				return
			}
			defer file.Close()

			_, err = file.WriteString(fmt.Sprintf("%s:%s\n", name, encoded))
			if err != nil {
				println("Error writing to administrators database:", err.Error())
				return
			}

			println(fmt.Sprintf("Hello %s!\n\nYour token is: %s\nKeep this safe! You won't be able to see it again.", name, token))

		case "remove":
			data, err := os.ReadFile(filePath)
			if err != nil {
				println("Error reading administrators database:", err.Error())
				return
			}

			lines := strings.Split(string(data), "\n")
			var filtered []string
			found := false

			for _, line := range lines {
				if line == "" {
					continue
				}

				parts := strings.SplitN(line, ":", 2)
				if len(parts) != 2 {
					continue
				}

				if parts[0] == name {
					found = true
					continue
				}

				filtered = append(filtered, line)
			}

			if !found {
				println("Administrator not found:", name)
				return
			}

			output := strings.Join(filtered, "\n") + "\n"

			err = os.WriteFile(filePath, []byte(output), 0600)
			if err != nil {
				println("Error writing temp file:", err.Error())
				return
			}

			println("Removed administrator:", name)

		default:
			println("Invalid action. Use 'add' or 'remove'")
		}
	},
}
