
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: launcher <pattern> <command>")
		return
	}

	pattern := os.Args[1]
	command := os.Args[2]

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
		if rl.IsKeyPressed(rl.KeyLeftShift) {
			selectedIndex--
			if selectedIndex < 0 {
				selectedIndex = len(files) - 1
			}
		}

		if rl.IsKeyPressed(rl.KeyRightShift) {
			selectedIndex++
			if selectedIndex >= len(files) {
				selectedIndex = 0
			}
		}

		if rl.IsKeyPressed(rl.KeyEnter) {
			selectedFile := files[selectedIndex]
			cmd := exec.Command(command, selectedFile)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Stdin = os.Stdin
			err := cmd.Run()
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
