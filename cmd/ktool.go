/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"localizer/utils"
	"os"
	"os/exec"
)

const kubectl = "kubectl"

// ktoolCmd represents the ktool command
var ktoolCmd = &cobra.Command{
	Use:   "ktool",
	Short: "Runs and augments the kubectl utility",
	Long:  `Runs and augments the kubectl utility`,
	Run: func(cmd *cobra.Command, args []string) {
		check := utils.ExecLookUp(kubectl)
		if !check {
			fmt.Printf("%s binary not found\n", kubectl)
			os.Exit(1)
		}
		fmt.Print("kubectl found!\n")
		ctx := context.Background()
		c := exec.CommandContext(ctx, kubectl, "config", "current-context")
		c.Stderr = os.Stderr
		c.Stdout = os.Stdout
		if err := c.Run(); err != nil {
			fmt.Printf("unable to run kubect command %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(ktoolCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// ktoolCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// ktoolCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
