package main

import (
	"io"
	"fmt"
	"os"
	"slices"
)

func read_data() []byte {	
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
    		fmt.Fprintln(os.Stderr, err)
    		os.Exit(1)
	}
	return data
}

func get_distance(old_color, new_color byte) int {
	waypoints := []byte("roygbv")
	if old_color == new_color {
		return len(waypoints)
	}
	old_i := slices.Index(waypoints,old_color)
	new_i := slices.Index(waypoints,new_color)
	if new_i > old_i {
		return new_i - old_i
	}
	return len(waypoints) - old_i + new_i
}

func get_furthest(loc_c byte, p []byte) (byte, int) {
	ways := slices.Compact(slices.Clone(p))
	if slices.Index(ways, loc_c) != -1 {
		return loc_c, 6
	}
	max_d := 0
	max_c := byte(0)
	for w := 0; w < len(ways); w++ {
		d := get_distance(loc_c,ways[w])
		if d > max_d {
			max_d = d
			max_c = ways[w]
		}
	}
	return max_c, max_d
}

func remove_color(p []byte, c byte) []byte {
	i := slices.Index(p, c)
	if i != -1 {
    		p = slices.Delete(p, i, i+1)
	}
	return p
}

func main() {
	prog := read_data()
	total := 0
	loc_c := byte('r')
	for len(prog) > 0 {
		fur_c, d := get_furthest(loc_c, prog)
		prog = remove_color(prog, fur_c)
		loc_c = fur_c
		total += d
	}
	fmt.Println(total)
}
