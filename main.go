package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

type boardstate struct {
	st     []int
	width  int
	height int
}

func deadState(width, height int) *boardstate {
	return &boardstate{
		st:     make([]int, width*height),
		width:  width,
		height: height,
	}
}

func randomState(width, height int) *boardstate {
	board := deadState(width, height)
	for i := range board.st {
		board.st[i] = rand.IntN(2)
	}
	return board
}

func (b *boardstate) get(x, y int) int {
	// safety: wrap-around or bounds check could go here
	return b.st[y*b.width+x]
}

func (b *boardstate) livingNeighbors(x, y int) int {
	var count int
	for dy := -1; dy <= 1; dy++ { // simple offset loop
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue // skip the cell itself
			}
			nx, ny := x+dx, y+dy
			// boundary check (no wrap-around yet)
			if nx > 0 && nx < b.width && ny > 0 && ny < b.height {
				if b.get(nx, ny) == 1 {
					count++
				}
			}
		}
	}
	return count
}

func (b *boardstate) coordinates(idx int) (int, int) {
	y := idx / b.width
	x := idx % b.width
	return x, y
}

func (b *boardstate) calcNextState(next *boardstate) {
	for idx := range b.st {
		x, y := b.coordinates(idx)
		neighbors := b.livingNeighbors(x, y)
		currLiving := b.st[idx] == 1

		if currLiving {
			if neighbors == 2 || neighbors == 3 {
				next.st[idx] = 1
			} else {
				next.st[idx] = 0
			}
		} else {
			if neighbors == 3 {
				next.st[idx] = 1
			} else {
				next.st[idx] = 0
			}
		}
	}
}

func (b *boardstate) render() string {
	var str strings.Builder
	// As we know the dimensions, we can pre-allocate
	//  space for the grid + newlines.
	str.Grow((b.width + 1) * (b.height + 1))

	for y := range b.height {
		for x := range b.width {
			switch {
			case b.get(x, y) == 1:
				str.WriteString(live)
			default:
				str.WriteString(dead)
			}
		}
		str.WriteString("\n")
	}
	return str.String()
}

func main() {
	width, height := 50, 20
	currentSt := randomState(width, height)
	nextSt := deadState(width, height) // pre-allocate the second buffer

	for {
		fmt.Print("\033[H\033[2J") // clear screen
		fmt.Println(currentSt.render())

		// pass the 'next' buffer to be filled
		currentSt.calcNextState(nextSt)

		// swap the pointers
		currentSt, nextSt = nextSt, currentSt

		time.Sleep(100 * time.Millisecond)
	}
}
