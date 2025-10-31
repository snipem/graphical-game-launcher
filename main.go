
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

	rl.InitWindow(0, 0, "File Launcher")
	defer rl.CloseWindow()
	
	rl.ToggleFullscreen()
	
	screenWidth := int32(rl.GetScreenWidth())
	screenHeight := int32(rl.GetScreenHeight())

	// Set target FPS to the monitor's refresh rate
	currentMonitor := rl.GetCurrentMonitor()
	refreshRate := rl.GetMonitorRefreshRate(currentMonitor)
	rl.SetTargetFPS(int32(refreshRate))

	starEffect := NewStarEffect(screenWidth, screenHeight, 100)
	selectedIndex := 0

	scrollTimer := float32(0.0)
	scrollDelay := float32(0.1)

	for !rl.WindowShouldClose() {
		scrollTimer += rl.GetFrameTime()

		if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
			return
		}
		
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyK) {
			if scrollTimer >= scrollDelay {
				selectedIndex--
				if selectedIndex < 0 {
					selectedIndex = len(files) - 1
				}
				scrollTimer = 0
			}
		}

		if rl.IsKeyDown(rl.KeyRightShift) || rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyJ) {
			if scrollTimer >= scrollDelay {
				selectedIndex++
				if selectedIndex >= len(files) {
					selectedIndex = 0
				}
				scrollTimer = 0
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

		starEffect.Update()
		starEffect.Draw()

		// Calculate vertical offset and scrolling
		fontSize := int32(48)
		lineHeight := int32(70)
		maxVisibleItems := int(screenHeight / lineHeight)
		
		scrollOffset := 0
		if len(files) > maxVisibleItems {
			scrollOffset = selectedIndex - maxVisibleItems/2
			if scrollOffset < 0 {
				scrollOffset = 0
			}
			if scrollOffset > len(files)-maxVisibleItems {
				scrollOffset = len(files) - maxVisibleItems
			}
		}

		for i, file := range files {
			if i < scrollOffset || i >= scrollOffset+maxVisibleItems {
				continue
			}
			
			color := rl.Gray
			yPos := int32(i-scrollOffset)*lineHeight + (screenHeight-int32(maxVisibleItems)*lineHeight)/2
			
			// Calculate horizontal center
			textWidth := rl.MeasureText(file, fontSize)
			xPos := (screenWidth - textWidth) / 2
			
			if i == selectedIndex {
				color = rl.White
				rl.DrawRectangle(xPos-20, yPos, textWidth+40, lineHeight, rl.NewColor(50, 50, 50, 255))
			}
			rl.DrawText(file, xPos, yPos+10, fontSize, color)
		}

		// Draw scrollbar if needed
		if len(files) > maxVisibleItems {
			scrollbarWidth := int32(10)
			scrollbarX := screenWidth - scrollbarWidth - 5
			
			// Scrollbar background
			rl.DrawRectangle(scrollbarX, 0, scrollbarWidth, screenHeight, rl.Gray)
			
			// Scrollbar handle
			handleHeight := float32(maxVisibleItems) / float32(len(files)) * float32(screenHeight)
			
			// Calculate handle Y position based on scroll offset
			nonVisibleFiles := len(files) - maxVisibleItems
			handleY := (float32(scrollOffset) / float32(nonVisibleFiles)) * (float32(screenHeight) - handleHeight)

			rl.DrawRectangle(scrollbarX, int32(handleY), scrollbarWidth, int32(handleHeight), rl.White)
		}

		rl.EndDrawing()
	}
}
