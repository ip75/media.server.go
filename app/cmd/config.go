/*
Copyright © 2022 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var configTemplate string = `
{
    "general": {
        "listen": ":30000",
		"assets_path": "testing/assets",
		"media_path": "/usr/www/media",
        "streamer": ":40000"
    },
    "postgresql": {
        "dsn" : "postgres://www:www@localhost:5432/bvg?sslmode=disable",
        "max_open_connections" : 1000,
        "max_idle_connections" : 2000
    },
}
`

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure goswami.ru server",
	Long: `Configure goswami.ru server.
    For example:

    ./server config - to get default config file
    `,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(configTemplate)
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// configCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// configCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
