package main

import ("fmt"
		"time")

func main (){
	start := time.Now()
	var collegues = []string{"bernad", "emilie"}
	end:= time.Since(start)
	fmt.Println(collegues, end)
}
