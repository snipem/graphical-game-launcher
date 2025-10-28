package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Star struct {
	x, y     float32
	speed    float32
	size     float32
	color    rl.Color
	trail    []rl.Vector2
	maxTrail int
}

type StarEffect struct {
	stars        []Star
	screenWidth  int32
	screenHeight int32
}

func NewStarEffect(screenWidth, screenHeight int32, numStars int) *StarEffect {
	stars := make([]Star, numStars)
	for i := 0; i < numStars; i++ {
		stars[i] = Star{
			x:        float32(rl.GetRandomValue(0, screenWidth)),
			y:        float32(rl.GetRandomValue(0, screenHeight)),
			speed:    float32(rl.GetRandomValue(50, 200)) / 100.0,
			size:     float32(rl.GetRandomValue(2, 5)),
			color:    rl.NewColor(uint8(rl.GetRandomValue(150, 255)), uint8(rl.GetRandomValue(150, 255)), uint8(rl.GetRandomValue(150, 255)), 255),
			trail:    make([]rl.Vector2, 0),
			maxTrail: int(rl.GetRandomValue(10, 20)),
		}
	}

	return &StarEffect{
		stars:        stars,
		screenWidth:  screenWidth,
		screenHeight: screenHeight,
	}
}

func (s *StarEffect) Update() {
	for i := 0; i < len(s.stars); i++ {
		// Add current position to trail
		s.stars[i].trail = append(s.stars[i].trail, rl.Vector2{X: s.stars[i].x, Y: s.stars[i].y})
		if len(s.stars[i].trail) > s.stars[i].maxTrail {
			s.stars[i].trail = s.stars[i].trail[1:]
		}

		s.stars[i].y += s.stars[i].speed
		if s.stars[i].y > float32(s.screenHeight) {
			s.stars[i].y = 0
			s.stars[i].x = float32(rl.GetRandomValue(0, s.screenWidth))
			s.stars[i].trail = make([]rl.Vector2, 0)
		}
	}
}

func (s *StarEffect) Draw() {
	for i := 0; i < len(s.stars); i++ {
		// Draw trail with fading alpha starting immediately translucent
		for j := 0; j < len(s.stars[i].trail); j++ {
			alpha := uint8(float32(j) / float32(len(s.stars[i].trail)) * 200.0)
			trailColor := rl.NewColor(s.stars[i].color.R, s.stars[i].color.G, s.stars[i].color.B, alpha)
			trailSize := s.stars[i].size * (float32(j) / float32(len(s.stars[i].trail)))
			rl.DrawCircle(int32(s.stars[i].trail[j].X), int32(s.stars[i].trail[j].Y), trailSize, trailColor)
		}

		// Draw main star as ball
		rl.DrawCircle(int32(s.stars[i].x), int32(s.stars[i].y), s.stars[i].size, s.stars[i].color)
	}
}
