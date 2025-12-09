/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"devops/utils"
	"github.com/spf13/cobra"
)

// base64Cmd represents the base64 command
var base64Cmd = &cobra.Command{
	Use:   "base64",
	Short: "Efetua a codificação e decodificação em base64",
	Long: `Efetua a codificação e decodificação em base64.
	Pode-se utilizar as flags -e para codificar e -d para decodificar.
	Exemplo de uso:
		devops base64 --e "string para codificar"
		devops base64 --d "c3RyaW5nIHBhcmEgY29kaWZpY2Fy"
	`,
	Run: func(cmd *cobra.Command, args []string) {
		encodeStr, _ := cmd.Flags().GetString("e")
		decodeStr, _ := cmd.Flags().GetString("d")
		if encodeStr != "" {
			encode := utils.EncodeString(encodeStr)
			cmd.Println(encode)
		} else if decodeStr != "" {
			decode := utils.DecodeString(decodeStr)
			cmd.Println(decode)
		}
	},
}

func init() {
	rootCmd.AddCommand(base64Cmd)
	base64Cmd.PersistentFlags().String("e", "", "Encode da string")
	base64Cmd.PersistentFlags().String("d", "", "Decode da string")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// base64Cmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
