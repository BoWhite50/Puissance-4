package main

import (
	"fmt"
	"puissance4/tools"
)

func main() {
	tools.InitialiserGrille()

	joueur := "X"

	for !tools.GrillePleine() {
		tools.AfficherGrille()
		fmt.Println("Au tour du joueur", joueur)

		colonne := tools.ChoisirColonne()
		if !tools.PlacerPion(colonne, joueur) {
			fmt.Println("Cette colonne est pleine, choisis-en une autre.")
			continue 
		}

		
		if joueur == "X" {
			joueur = "O"
		} else {
			joueur = "X"
		}
	}

	tools.AfficherGrille()
	fmt.Println("La grille est pleine, match nul !")
}
