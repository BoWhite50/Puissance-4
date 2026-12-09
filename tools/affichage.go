package tools

import (
	"fmt"
	"strconv"
	"strings"
)

var grille [6][7]string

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
	var saisie string
	for {
		fmt.Print("Choisissez une colonne (1-7) : ")
		fmt.Scan(&saisie)
		colonne, err := strconv.Atoi(saisie) 
		if err == nil && colonne >= 1 && colonne <= 7 {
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
func PlacerPion(colonne int, pion string) bool {
	if !grilleVide(colonne) {
		return false
	}
	for i := len(grille) - 1; i >= 0; i-- {
		if grille[i][colonne] == " " {
			grille[i][colonne] = pion
			return true
		}
	}
	return false
}


func GrillePleine() bool {
	for j := 0; j < 7; j++ {
		if grilleVide(j) {
			return false
		}
	}
	return true
}
