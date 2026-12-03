package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

type Point struct {
	X,Y int
}

type Vector = Point

func read_data() [][]int {
	scanner := bufio.NewScanner(os.Stdin)
	data := [][]int{}
	
	for scanner.Scan() {
		riga := scanner.Text()
		trees := allIndexes(riga,'#')
		data = append(data, trees)
	}
    	if err := scanner.Err(); err != nil {
        	fmt.Fprintln(os.Stderr, "Errore:", err)
		os.Exit(1)
    	}	
	
	return data
}

func allIndexes(s string, c rune) []int {
    indexes := []int{}
    for i, r := range s {
        if r == c {
            indexes = append(indexes, i)
        }
    }
    return indexes
}

func make_square(pA Point, v Vector) (Point, Point) {
	// se abbiamo Vector, significa che pB anche abbiamo, non serve contarlo
	return Point{pA.X-v.Y, pA.Y+v.X}, Point{pA.X+v.X-v.Y, pA.Y+v.X+v.Y}
}

func check_point(m [][]int, p Point) bool {
	if p.X < 0 || p.Y < 0 || p.Y > len(m)-1 {
		return false
	}
	if slices.Index(m[p.Y],p.X) == -1 {
		return false
	}
	return true
}

func check_square(m [][]int, ps [4]Point) bool {
	p_ok := 0
	for _,p := range ps {
		if check_point(m, p) {
			p_ok++
		}
	}
	if p_ok	== 4 {
		return true
	}
	return false
}

func main() {
	mymap := read_data()
	squares_count := 0
	pA := Point{0,0}
	for pA.Y=0; pA.Y < len(mymap); pA.Y++ {
		rowA := mymap[pA.Y]
		for _,pA.X = range rowA {
			pB := Point{0,0}
			for pB.Y=pA.Y; pB.Y < len(mymap); pB.Y++ {
				rowB := mymap[pB.Y]
				for _,pB.X = range rowB {
					if pB.X <= pA.X {
						continue
					}
					vAB := Vector{pB.X-pA.X,pB.Y-pA.Y}
					pC, pD := make_square(pA,vAB)
					if check_square(mymap, [4]Point{pA,pB,pC,pD}) {
						squares_count++
					}
				}
			}
		}
	}
	fmt.Println(squares_count)
}
