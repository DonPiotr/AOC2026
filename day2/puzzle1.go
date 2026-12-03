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
	// 4 -> 2
	return len(waypoints) - old_i + new_i
}

func main() {
	prog := read_data()
	total := get_distance(byte('r'),prog[0])	
	for prog_pos := 0; prog_pos < len(prog)-1; prog_pos++ {
		color := prog[prog_pos]
		next_color := prog[prog_pos+1]
		d := get_distance(color,next_color)
		total += d
	}
	fmt.Println(total)
}
