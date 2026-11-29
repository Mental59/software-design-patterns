package main

import "fmt"

type RHI interface {
	DrawTriangle(index uint32)
}

type Vulkan struct{}

func (v Vulkan) DrawTriangle(index uint32) {
	fmt.Printf("Drawing triangle %d using Vulkan\n", index)
}

type D3D12 struct{}

func (d D3D12) DrawTriangle(index uint32) {
	fmt.Printf("Drawing triangle %d using D3D12\n", index)
}

type Renderer struct {
	rhi RHI
}

func (r Renderer) DrawObject() {
	for i := range uint32(10) {
		r.rhi.DrawTriangle(i)
	}
}

func (r *Renderer) SetRHI(rhi RHI) {
	r.rhi = rhi
}

func main() {
	vulkan := Vulkan{}
	d3d12 := D3D12{}

	renderer := Renderer{rhi: &vulkan}
	renderer.DrawObject()

	renderer.SetRHI(&d3d12)
	renderer.DrawObject()
}
