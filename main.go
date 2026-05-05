package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
	gravity      = 0.5
	jumpPower    = -12
	moveSpeed    = 4
)

type Object struct {
	x, y, w, h float32
	color      color.Color
}

type Player struct {
	Object
	vx, vy   float32
	grounded bool
}

type BrainrotText struct {
	text  string
	x, y  float32
	life  int
	color color.Color
}

type Game struct {
	player     Player
	platforms  []Object
	goal       Object
	texts      []*BrainrotText
	frameCount int
	won        bool
	bgColor    color.RGBA
}

func (g *Game) Update() error {
	if g.won {
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.reset()
		}
		return nil
	}

	g.frameCount++

	// Player Movement
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		g.player.vx = -moveSpeed
	} else if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		g.player.vx = moveSpeed
	} else {
		g.player.vx = 0
	}

	if (inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyW)) && g.player.grounded {
		g.player.vy = jumpPower
		g.player.grounded = false
	}

	// Apply Physics
	g.player.vy += gravity
	g.player.x += g.player.vx
	g.player.y += g.player.vy

	// Collision Detection
	g.player.grounded = false
	for _, p := range g.platforms {
		if g.checkCollision(g.player.Object, p) {
			// Check if player is falling onto the platform
			if g.player.vy > 0 && g.player.y+g.player.h-g.player.vy <= p.y {
				g.player.y = p.y - g.player.h
				g.player.vy = 0
				g.player.grounded = true
			}
		}
	}

	// Check Goal
	if g.checkCollision(g.player.Object, g.goal) {
		g.won = true
	}

	// Reset if fall
	if g.player.y > screenHeight {
		g.reset()
	}

	// Brainrot Text Spawning
	if g.frameCount%60 == 0 {
		memes := []string{"W RIZZ", "SIGMA", "SKIBIDI", "OHIO", "GYATT", "MOGGED", "BOP", "FANUM TAX", "TUNG TUNG TUNG"}
		g.texts = append(g.texts, &BrainrotText{
			text:  memes[rand.Intn(len(memes))],
			x:     float32(rand.Intn(screenWidth - 100)),
			y:     float32(rand.Intn(screenHeight - 50)),
			life:  120,
			color: color.RGBA{uint8(rand.Intn(256)), uint8(rand.Intn(256)), uint8(rand.Intn(256)), 255},
		})
	}

	// Update Texts
	for i := len(g.texts) - 1; i >= 0; i-- {
		g.texts[i].life--
		g.texts[i].y -= 0.5
		if g.texts[i].life <= 0 {
			g.texts = append(g.texts[:i], g.texts[i+1:]...)
		}
	}

	// Background color cycling (slowed down for less seizure risk but still flashy)
	if g.frameCount%30 == 0 {
		g.bgColor = color.RGBA{uint8(rand.Intn(30)), uint8(rand.Intn(30)), uint8(rand.Intn(30)), 255}
	}

	return nil
}

func (g *Game) checkCollision(a, b Object) bool {
	return a.x < b.x+b.w &&
		a.x+a.w > b.x &&
		a.y < b.y+b.h &&
		a.y+a.h > b.y
}

func (g *Game) reset() {
	g.player = Player{
		Object: Object{x: 50, y: 400, w: 30, h: 50, color: color.RGBA{139, 69, 19, 255}}, // Brown (Tung Tung)
	}
	g.won = false
	g.texts = nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(g.bgColor)

	// Draw Platforms
	for _, p := range g.platforms {
		vector.DrawFilledRect(screen, p.x, p.y, p.w, p.h, p.color, false)
	}

	// Draw Goal
	vector.DrawFilledRect(screen, g.goal.x, g.goal.y, g.goal.w, g.goal.h, g.goal.color, false)
	ebitenutil.DebugPrintAt(screen, "GOAL (SIGMA)", int(g.goal.x), int(g.goal.y-20))

	// Draw Player
	vector.DrawFilledRect(screen, g.player.x, g.player.y, g.player.w, g.player.h, g.player.color, false)
	// Add a little bat for Triple T
	vector.DrawFilledRect(screen, g.player.x+g.player.w, g.player.y+10, 10, 5, color.RGBA{160, 82, 45, 255}, false)

	// Draw Brainrot Texts
	for _, t := range g.texts {
		ebitenutil.DebugPrintAt(screen, t.text, int(t.x), int(t.y))
	}

	// UI
	if g.won {
		ebitenutil.DebugPrintAt(screen, "ULTIMATE SIGMA UNLOCKED! PRESS R TO RESTART", screenWidth/2-150, screenHeight/2)
	} else {
		ebitenutil.DebugPrint(screen, "TUNG TUNG TUNG PARKOUR - REACH THE SIGMA FLAG (Arrows/WASD to move, Space to jump)")
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())

	g := &Game{}
	// Simple linear parkour layout
	g.platforms = []Object{
		{x: 0, y: 500, w: 200, h: 100, color: color.RGBA{0, 255, 0, 255}},
		{x: 250, y: 450, w: 150, h: 20, color: color.RGBA{255, 0, 255, 255}},
		{x: 450, y: 400, w: 150, h: 20, color: color.RGBA{0, 255, 255, 255}},
		{x: 650, y: 350, w: 100, h: 20, color: color.RGBA{255, 255, 0, 255}},
		{x: 500, y: 250, w: 100, h: 20, color: color.RGBA{255, 128, 0, 255}},
		{x: 300, y: 200, w: 150, h: 20, color: color.RGBA{128, 0, 255, 255}},
		{x: 50, y: 150, w: 200, h: 20, color: color.RGBA{0, 128, 255, 255}},
	}
	g.goal = Object{x: 70, y: 100, w: 40, h: 50, color: color.RGBA{255, 215, 0, 255}}
	g.reset()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("TRIPLE T BRAINROT PARKOUR")
	if err := ebiten.RunGame(g); err != nil {
		fmt.Println(err)
	}
}
