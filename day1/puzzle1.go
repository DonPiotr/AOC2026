package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"strconv"
	"maps"
	"slices"
)

func read_data() map[int]int {
	scanner := bufio.NewScanner(os.Stdin)
	data := map[int]int{}
	
	for scanner.Scan() {
		riga := scanner.Text()
        	n,_ := strconv.Atoi(riga)
        	data[n]++
	}
    	if err := scanner.Err(); err != nil {
        	fmt.Fprintln(os.Stderr, "Errore:", err)
		os.Exit(1)
    	}	
	
	return data
}

func sort_Keys_by_Values(m map[int]int) []int {
	keys := slices.Collect(maps.Keys(m))
	
	slices.SortFunc(keys, func(a, b int) int {
		if c := cmp.Compare(m[a], m[b]); c != 0 { // crescente, dunque ci interesseranno ultimi 3 elementi
        		return c
    		}
    		return cmp.Compare(a, b)
	})
	
	return keys
}

func product_of_slice(ks []int) int {
	p := 1
	for _, k := range ks {
		p *= k
	} 
	return p
}

func main() {
	nums := read_data()	
	keys_sorted := sort_Keys_by_Values(nums)
	fmt.Println(keys_sorted)
	lasts_keys := keys_sorted[len(keys_sorted)-3:]
	fmt.Println(product_of_slice(lasts_keys))
}
