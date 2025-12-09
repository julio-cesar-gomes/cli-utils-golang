/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"devops/utils"
	"fmt"
	"github.com/spf13/cobra"
)

// whoisCmd represents the whois command
var whoisCmd = &cobra.Command{
	Use:   "whois",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		host, _ := cmd.Flags().GetString("host")
		if host == "" {
			cmd.Println("Host is required. Use the --host flag to specify the host.")
			return
		}
		whoisOutput := utils.GetWhois(host)
		fields := utils.ExtractWhoisFields(whoisOutput)
		fmt.Printf("domain: %s\nowner: %s\nexpires: %s\n", fields["domain"], fields["owner"], fields["expires"])
	},
}

func init() {
	rootCmd.AddCommand(whoisCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	whoisCmd.PersistentFlags().String("host", "", "Host para consulta whois")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// whoisCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
