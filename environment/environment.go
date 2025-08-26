package environment

import (
	"evolution/consts"
	mic "evolution/microbe"
	"fmt"
)

type Environment struct {
	Width, Height int
	Microbes      []mic.Microbe
	Cells         [][]string
}

func (e *Environment) Init(microbes []mic.Microbe) {
	e.Height = consts.MAXHEIGHT
	e.Width = consts.MAXWIDTH
	e.Microbes = microbes
	e.Cells = make([][]string, consts.MAXWIDTH)
	for i := range e.Cells {
		e.Cells[i] = make([]string, consts.MAXHEIGHT)
	}
	fillCellsByField(e)
	fillCellsByMicrobes(e)
}

func (e *Environment) Print() {
	fmt.Print("\033[H\033[2J")
	for i := range e.Cells {
		for j := range e.Cells[i] {
			fmt.Print(e.Cells[i][j])
		}
		fmt.Println()
	}
}

func (e *Environment) UpdateCells() {
	fillCellsByField(e)
	fillCellsByMicrobes(e)
}

func fillCellsByField(e *Environment) {
	for i := 0; i < e.Width; i++ {
		for j := 0; j < e.Height; j++ {
			e.Cells[i][j] = "."
		}
	}
}

func fillCellsByMicrobes(e *Environment) {
	for _, microbe := range e.Microbes {
		e.Cells[microbe.X][microbe.Y] = "@"
	}
}
