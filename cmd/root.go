/*
Copyright © 2025 ShyamSundhar
*/
package cmd

import (
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
)

func getVersion() string {
	
	if version != "dev" {
		return version
	}

	
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}

	return "dev"
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "structura",
	Short: "Automated folder structure and dependency management for Go projects",
	Long: `Structura is a powerful CLI tool that automates the creation of
production-ready folder structures for Golang projects.

It supports multiple architectures such as MVC, MVCS, and Hexagonal,
and integrates seamlessly with popular Go frameworks including Gin,
Echo, Fiber, and Chi.

Structura helps you:
- Generate consistent project folder structures
- Install and manage dependencies automatically
- Set up environment configuration files
- Customize project layouts using YAML templates

Whether you're building a REST API, microservice, or backend system,
Structura accelerates your Go project setup with best practices baked in.`,
Version: getVersion(),
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.structura-go.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
