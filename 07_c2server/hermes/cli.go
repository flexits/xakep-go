package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	// 1. Setup graceful cancellation context for OS signals
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Spin up a goroutine to read stdin asynchronously
	inputChan := make(chan string)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			inputChan <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
		}
		close(inputChan) // Signal that stdin stream has closed (e.g., Ctrl+D)
	}()

	fmt.Println("Interactive CLI Started. Type your commands below.")
	printPrompt()

	// 3. The Main Event Loop
	for {
		select {
		case <-ctx.Done():
			// Triggered instantly when Ctrl+C or SIGTERM occurs
			fmt.Println("\n[System] Shutdown signal received. Cleaning up...")
			return

		case line, ok := <-inputChan:
			if !ok {
				// os.Stdin reached End-of-File (e.g. user pressed Ctrl+D)
				fmt.Println("\n[System] Stdin closed. Exiting...")
				return
			}

			// 4. Process the user command
			command := strings.TrimSpace(line)
			if command != "" {
				handleCommand(command)
			}

			printPrompt()
		}
	}
}

func printPrompt() {
	fmt.Print("app> ")
}

func handleCommand(cmd string) {
	switch cmd {
	case "exit", "quit":
		fmt.Println("Goodbye!")
		os.Exit(0)
	case "ping":
		fmt.Println("pong")
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
	}
}
