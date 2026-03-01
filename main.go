package main

import (
	"fmt"
	"os"

	sdk "github.com/getcreddy/creddy-plugin-sdk"
)

func main() {
	// Handle CLI commands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "info":
			fmt.Printf("Name:              %s\n", PluginName)
			fmt.Printf("Version:           %s\n", PluginVersion)
			fmt.Printf("Description:       Ephemeral Daytona API keys for sandbox management\n")
			fmt.Printf("Min Creddy Version: 0.4.0\n")
			return

		case "scopes":
			fmt.Println("Pattern: daytona")
			fmt.Println("  Description: Full Daytona API access")
			fmt.Println("  Examples:")
			fmt.Println("    - daytona")
			fmt.Println()
			fmt.Println("Pattern: daytona:workspaces")
			fmt.Println("  Description: Create and manage workspaces")
			fmt.Println("  Examples:")
			fmt.Println("    - daytona:workspaces")
			fmt.Println()
			fmt.Println("Pattern: daytona:workspaces:read")
			fmt.Println("  Description: List and view workspaces only")
			fmt.Println("  Examples:")
			fmt.Println("    - daytona:workspaces:read")
			return

		case "help", "-h", "--help":
			printHelp()
			return
		}
	}

	// Default: run as Creddy plugin
	sdk.Serve(NewPlugin())
}

func printHelp() {
	fmt.Println("creddy-daytona - Daytona plugin for Creddy")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  info     Show plugin information")
	fmt.Println("  scopes   List supported scopes")
	fmt.Println("  help     Show this help")
	fmt.Println()
	fmt.Println("Setup:")
	fmt.Println("  1. Add backend to Creddy:")
	fmt.Println("     creddy backend add daytona --config '{")
	fmt.Println("       \"api_key\": \"daytona_...\",")
	fmt.Println("       \"base_url\": \"https://api.daytona.io\"")
	fmt.Println("     }'")
	fmt.Println()
	fmt.Println("  2. Agent gets an API key:")
	fmt.Println("     DAYTONA_KEY=$(creddy get daytona)")
	fmt.Println()
	fmt.Println("  3. Agent uses the API:")
	fmt.Println("     curl -H \"Authorization: Bearer $DAYTONA_KEY\" \\")
	fmt.Println("       https://api.daytona.io/workspaces")
}
