package main

import "fmt"

func main(){
	cards := []int{15,4,12,7,9,13,8,2}
	var card int
	fmt.Println("quelle carte tu veux chercher")
	fmt.Scan(&card)
	for i := 0; i < len(cards)-1; i++ {
		if cards[i] == card {
			fmt.Println("Trouvée")
		}
	}
}
