package silo

import (
	"fmt"
	"os"

	"github.com/awnumar/memguard"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "silo",
	Short: "Silo is a user account and authentication service for authenticating users for Arvasyn services.",
	Long:  `Silo is a user account and authentication service for authenticating users for Arvasyn services.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Please specify what you want to do. Run <command> --help for more information.")
		os.Exit(1)
	},
}

func Execute() {
	memguard.CatchInterrupt()
	defer memguard.Purge()

	err := godotenv.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Error loading .env file")
	}

	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(adminCmd)
	rootCmd.AddCommand(knoxCmd)

	if err := rootCmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("Whoops. There was an error while executing Silo.")
		os.Exit(1)
	}
}
