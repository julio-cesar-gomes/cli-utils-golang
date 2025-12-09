/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"devops/utils"
	"strings"

	"github.com/spf13/cobra"
)

// checkportCmd represents the checkport command
var checkportCmd = &cobra.Command{
	Use:   "checkport",
	Short: "Verifica a disponibilidade de portas em um host",
	Long: `Verifica a disponibilidade de portas em um host especificado.
	Pode-se utilizar as flags -h para o host e -p para a lista de portas separadas por vírgulas.
	Exemplo de uso:
		devops checkport --h "`,
	Run: func(cmd *cobra.Command, args []string) {
		host, _ := cmd.Flags().GetString("h")
		if host == "" {
			cmd.Println("Host is required. Use the -h flag to specify the host.")
			return
		}
		ports, _ := cmd.Flags().GetString("p")
		if ports == "" {
			cmd.Println("Ports are required. Use the -p flag to specify the ports.")
			return
		}
		portList := strings.Split(ports, ",")
		utils.CheckPort(host, portList)
	},
}

func init() {
	rootCmd.AddCommand(checkportCmd)
	checkportCmd.PersistentFlags().String("h", "", "Host to scan")
	checkportCmd.PersistentFlags().String("p", "", "List of ports to scan, separated by commas. E.g., 80,443,8080")

}
