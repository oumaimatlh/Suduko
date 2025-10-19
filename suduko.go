package main
import (
	"fmt"
	"os"
)
// maintenant on des inputs  arguments du progamme et d apres eux on a constater  
//  que  chaque string du Os.Args est une ligne dans un suduko et contient 9 colonnes donc  l idee  est travailler sur chaque ligne et ses colonnes 
//2 eme idée par exemple On compare item 0 du ligne 1  avec tous les items d' indice 0  des 8 lignes et doit etre non dupliquée 
// 3 eme idée on creer un slice  ce slice devient un bloc ou un region de 3 * 3 cad on prend chaque 3 item du string 
		//Idée est lorsque il trouve que r est nombre de 1-9  doit etre unique horizon et verticalement 9*9
					// cad tous les r qui == '.' doitvent etre != r par exemple r = 9 donc tous les points doit etre != 9 horizont puis on teste verti
				

func Suduko() {	
	lignes := os.Args[1:]
	new_ligne := ""
	new_lignes := []string{}

 	for i := 0; i < len(lignes) ; i++ {
		
		cellules := []string{"1","2","3","4","5","6","7","8","9"}
		for j := 0; j < len(lignes[i]); j++{
			
			if lignes[i][j] >= '1' && lignes[i][j] <= '9'{
				value := string(lignes[i][j])

				//Supprimer ce nombre  de slice cellules a fin de la ligne ne contient pas le meme nombre 
				for k, r := range cellules {
					if value == r {
						cellules = append(cellules[:k] , cellules[k+1:]...)
						break
					}
				}
				
				
			}
			
		}
		new_ligne= Add_Numbers(string(lignes[i]) , cellules , lignes)		
		new_lignes = append(new_lignes, new_ligne)
	}

    for i := 0; i < len(new_lignes) ; i++ {
		for l := 0; l < len(new_lignes[i]); l++ {
			fmt.Print(string(new_lignes[i][l]) + "  ")
		}
		fmt.Println()
	}	


}

func Add_Numbers(ligne string , numbers , lignes [] string) string {
	n := ""
	index := 0
	condition1 := false
	condition2 := false

	runes := []rune(ligne)
	for i := 0; i < 9; i++ {
		for x, r := range runes {
			if r == '.' {
				n = numbers[i]
				index = x
				for k := 0; k < len(runes); k++{
					if !(runes[k] == rune(n[0])) {
                        condition1 = true
                    }
                }
				for k:=0; k < len(lignes); k++{
					if !(lignes[k][index] == n[0]) {
						condition2 = true
					}
                }

                if condition1 && condition2 {
					runes[index] = rune(n[0])
				}
			}
		}
		
	}
	return  string(runes)
}

func main(){
	Suduko()
}