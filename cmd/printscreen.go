/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"devops/utils"
	"github.com/spf13/cobra"
)

// printscreenCmd represents the printscreen command
var printscreenCmd = &cobra.Command{
	Use:   "printscreen",
	Short: "Executa o printscreen de um site especifico",
	Long: `Executa o printscreen de um site especifico.
	Pode-se utilizar a flag --site para especificar o site.
	Exemplo de uso:
		devops printscreen --site "google.com"
	`,
	Run: func(cmd *cobra.Command, args []string) {
		site := cmd.Flag("site").Value.String()
		utils.GetChromeScreenShot(site, 100)
	},
}

func init() {
	rootCmd.AddCommand(printscreenCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	printscreenCmd.PersistentFlags().String("site", "google.com", "Executa o de printscreen em site especifico")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// printscreenCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
