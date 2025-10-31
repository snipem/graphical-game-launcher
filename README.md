# Launcher

A simple graphical game launcher. For example for Steam Deck, SteamOS, Bazzite etc.

This will launch your games with a graphical launcher, hand over the selected file and exit quietly. Think simple version of `fzf` but graphical with no shell needed.

## Description

This program displays a list of files matching a given pattern and allows the user to select one to be executed with a specified command. It features a fullscreen interface with a starfield background effect.

## Getting Started

### Prerequisites for Building

See Releases

### Prerequisites for Building

- Go
- A C compiler (for the raylib-go dependency)
- Raylib Go Bindings

## Usage

**Make sure to use quotes around the pattern, otherwise your shell will complete the glob**

To run the launcher, use the following command:

```bash
./launcher "<pattern>" "<command>"
```

Or, if you have it in your path:
```bash
launcher "<pattern>" "<command>"
```

For example, to launch an image viewer for all `.png` files in the `images` directory:

```bash
launcher "images/*.png" "feh"
```

The `run` target in the `Makefile` provides an example:
```bash
make run
```
This will run the launcher with the pattern `"testfiles/*"` and the command `"ls -l -t"`.

**Again, make sure to use quotes around the pattern**

### Controls

- **Shift Left/Right, Up/Down Arrows, j/k**: Navigate the file list.
- **Enter**: Execute the command with the selected file.
- **q, Escape**: Quit the application.

## Building

To build the binary, run:

```bash
make build
```

