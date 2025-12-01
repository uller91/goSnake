package main

import (
	"bytes"
	"image/color"
	"github.com/uller91/goSnake/assets"
	"log"
	"image"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const(
	screenWidth = 640
	screenHeight = 480
)

var (
	blackImage      *ebiten.Image
	blueImage       *ebiten.Image
	greenImage      *ebiten.Image
	redImage        *ebiten.Image
	images			[]*ebiten.Image
)

//uses embed to load pngs for the future decoding and image generation
func init() {
	img, _, err := image.Decode(bytes.NewReader(assets.Black_png))
	if err != nil {
		log.Fatal(err)
	}
	blackImage = ebiten.NewImageFromImage(img)
	images = append(images, blackImage)

	img, _, err = image.Decode(bytes.NewReader(assets.Blue_png))
	if err != nil {
		log.Fatal(err)
	}
	blueImage = ebiten.NewImageFromImage(img)
	images = append(images, blueImage)

	img, _, err = image.Decode(bytes.NewReader(assets.Green_png))
	if err != nil {
		log.Fatal(err)
	}
	greenImage = ebiten.NewImageFromImage(img)
	images = append(images, greenImage)

	img, _, err = image.Decode(bytes.NewReader(assets.Red_png))
	if err != nil {
		log.Fatal(err)
	}
	redImage = ebiten.NewImageFromImage(img)
	images = append(images, redImage)
}

type Game struct{
	count int
}

func (g *Game) Update() error {
	g.count++
	return nil
}

const (
	imageX = 64
	imageY = 64
	oX = 50
	oY = 50
	frame = 15
)

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.NRGBA{0x00, 0x40, 0x40, 0xff})
	ebitenutil.DebugPrint(screen, "Hello, World!")

	for i, png := range images {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(oX+float64(i*imageX), oY+float64(i*imageY))
		screen.DrawImage(png, op)
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(oX+float64(6*imageX), oY)
	colorType := g.count / frame % 4
	screen.DrawImage(images[colorType], op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}