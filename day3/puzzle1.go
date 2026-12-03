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

func get_max_x(m [][]int) int {
	maxx := 0
	for _,r := range m {
		if maxx < slices.Max(r) {
			maxx = slices.Max(r)
		}
	}
	return maxx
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

func pairs(s []int) [][]int {
    var result [][]int
    for i := 0; i < len(s); i++ {
        for j := i + 1; j < len(s); j++ {
            result = append(result, []int{s[i], s[j]})
        }
    }
    return result
}

func make_square(pA, pB Point) (Point, Point) {
	a := pB.X - pA.X
	return Point{pA.X,pA.Y+a},Point{pB.X,pB.Y+a}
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
	for y:=0; y < len(mymap); y++ {
		trees_indexes := mymap[y]
		trees_indexes_pairs := pairs(trees_indexes)
		for _,pair := range trees_indexes_pairs {
			pointA := Point{pair[0],y}
			pointB := Point{pair[1],y}
			pointC, pointD := make_square(pointA,pointB)
			if check_square(mymap, [4]Point{pointA, pointB, pointC, pointD}) {
				squares_count++
			}
		}
	}
	fmt.Println(squares_count)
}
