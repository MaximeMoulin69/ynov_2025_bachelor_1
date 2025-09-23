package main

import "fmt"

func main() {
	
    var age uint8
	var prenom string
    fmt.Print("Entrez votre âge : ")
    fmt.Scan(&age)
	fmt.Print("Entrez votre prénom : ")
	fmt.Scan(&prenom)
    if age >= 18 {
        fmt.Println(prenom, "vous êtes majeur")
    } else {
        fmt.Println(prenom, "vous êtes mineur")
    }
}
