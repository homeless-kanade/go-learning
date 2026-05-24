package main

import (
	"fmt"
)

type Vertex struct {
	X int
	Y int
}

func structtest() {
	fmt.Println(Vertex{1, 2})
}
