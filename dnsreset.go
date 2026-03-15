package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/fatih/color"
)

var (
	buildDate = "dev"
	gitHash   = "dev"
)

func main() {

	// Set color for specific strings
    green := color.GreenString
    red := color.RedString
	yellow:= color.YellowString


	fmt.Println(yellow("Running dnsreset script (Go version)..."))

    fmt.Println(yellow("dnsreset version: " + gitHash + " (" + buildDate + ")"))

    
    // Check if the script is run with sudo privileges (very simplified check)
    uid := os.Getuid()
    if uid != 0 {
        fmt.Println(red("This script requires sudo privileges.  Please run with 'sudo dnsreset'."))
        os.Exit(1)
    }

    // Execute the commands
    fmt.Println(green("Flushing DNS cache and restarting mDNSResponder..."))	

    // dscacheutil -flushcache
    cmd1 := exec.Command("dscacheutil", "-flushcache")
    err1 := cmd1.Run()
    if err1 != nil {
        fmt.Println(red("Error running dscacheutil:", err1))
        os.Exit(1) // Exit with an error code
    }

    // killall -HUP mDNSResponder
    cmd2 := exec.Command("killall", "-HUP", "mDNSResponder")
    err2 := cmd2.Run()
    if err2 != nil {
        fmt.Println(red("Error running killall:", err2))	
        os.Exit(1) // Exit with an error code
    }

    // Optional: Add a delay to allow the commands to finish (commented out)
    // time.Sleep(2 * time.Second)

    fmt.Println(green("DNS cache flushed and mDNSResponder restarted."))

    os.Exit(0)
}