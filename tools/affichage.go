package tools

import (
	"fmt"
	"strings"
)

var grille [6][7]string

// InitialiserGrille remplit la grille de cases vides.
// On l'appelle une seule fois, au début du jeu.
func InitialiserGrille() {
	for i := range grille {
		for j := range grille[i] {
			grille[i][j] = " "
		}
	}
}

func AfficherGrille() {
	for _, ligne := range grille {
		fmt.Println("|" + strings.Join(ligne[:], "|") + "|")
	}
	fmt.Println(" 1 2 3 4 5 6 7")
}

func ChoisirColonne() int {
	var colonne int
	for {
		fmt.Print("Choisissez une colonne (1-7) : ")
		fmt.Scan(&colonne)
		if colonne >= 1 && colonne <= 7 {
			return colonne - 1
		}
		fmt.Println("Colonne invalide, recommence.")
	}
}

func grilleVide(colonne int) bool {
	for i := 0; i < len(grille); i++ {
		if grille[i][colonne] == " " {
			return true
		}
	}
	return false
}
