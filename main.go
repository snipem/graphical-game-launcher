
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: launcher <pattern> <command>")
		return
	}

	pattern := os.Args[1]
	commandStr := os.Args[2]
	
	// Parse command string to separate executable from arguments
	commandParts := strings.Fields(commandStr)
	if len(commandParts) == 0 {
		fmt.Println("Invalid command")
		return
	}
	command := commandParts[0]
	commandArgs := commandParts[1:]

	files, err := filepath.Glob(pattern)
	if err != nil {
		fmt.Printf("Error matching pattern: %v\n", err)
		return
	}

	if len(files) == 0 {
		fmt.Println("No files found matching the pattern.")
		return
	}

	screenWidth := int32(rl.GetMonitorWidth(0))
	screenHeight := int32(rl.GetMonitorHeight(0))

	rl.InitWindow(screenWidth, screenHeight, "File Launcher")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	selectedIndex := 0

	for !rl.WindowShouldClose() {
		if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
			return
		}
		
		if rl.IsKeyPressed(rl.KeyLeftShift) || rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyK) {
			selectedIndex--
			if selectedIndex < 0 {
				selectedIndex = len(files) - 1
			}
		}

		if rl.IsKeyPressed(rl.KeyRightShift) || rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyJ) {
			selectedIndex++
			if selectedIndex >= len(files) {
				selectedIndex = 0
			}
		}

		if rl.IsKeyPressed(rl.KeyEnter) {
			selectedFile := files[selectedIndex]
			// Build full argument list: command args + selected file
			fullArgs := append(commandArgs, selectedFile)
			fmt.Printf("Executing: %s %v\n", command, fullArgs)
			cmd := exec.Command(command, fullArgs...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err := cmd.Start()
			if err != nil {
				fmt.Printf("Error executing command: %v\n", err)
			}
			return
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		for i, file := range files {
			color := rl.Gray
			if i == selectedIndex {
				color = rl.White
				rl.DrawRectangle(0, int32(i*40), screenWidth, 40, rl.NewColor(50, 50, 50, 255))
			}
			rl.DrawText(file, 20, int32(i*40+10), 20, color)
		}

		rl.EndDrawing()
	}
}
