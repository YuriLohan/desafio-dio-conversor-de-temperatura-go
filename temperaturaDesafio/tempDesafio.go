package main

import "fmt"

const ebulicaoK = 373.0

func main() {
	tempK := ebulicaoK
	tempC := (tempK - 273)

	fmt.Printf("O ponto de ebulição da água em Kelvin é %v K e em Grau Celsius é %v ºC.", tempK, tempC)
}
