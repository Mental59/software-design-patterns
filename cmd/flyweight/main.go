package main

import "fmt"

type Vector3 struct {
	x, y, z float32
}

type Texture2D struct {
	path string
}

type Particle struct {
	position Vector3
	velocity Vector3
	texture  *Texture2D
}

type TextureFactory struct {
	texturesMap map[string]*Texture2D
}

var textureFactory = TextureFactory{
	texturesMap: make(map[string]*Texture2D),
}

func (f *TextureFactory) GetTexture(path string) *Texture2D {
	texture, ok := f.texturesMap[path]

	if !ok {
		texture = &Texture2D{path: path}
		f.texturesMap[path] = texture
	}

	return texture
}

func NewParticle(texturePath string) *Particle {
	return &Particle{
		position: Vector3{x: 0, y: 0, z: 0},
		velocity: Vector3{x: 0, y: 0, z: 0},
		texture:  textureFactory.GetTexture(texturePath),
	}
}

func main() {
	p1 := NewParticle("texture1.png")
	p2 := NewParticle("texture1.png")
	p3 := NewParticle("texture2.png")
	p4 := NewParticle("texture2.png")

	fmt.Printf("p1 texture address %p\n", p1.texture)
	fmt.Printf("p2 texture address %p\n", p2.texture)
	fmt.Printf("p3 texture address %p\n", p3.texture)
	fmt.Printf("p4 texture address %p\n", p4.texture)

	for _, texture := range textureFactory.texturesMap {
		fmt.Printf("Texture %s\n", texture.path)
	}
}
