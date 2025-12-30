package main

import "fmt"

func cabecalho() {
	fmt.Println("=== TEMPERATURA GO ===")
}

func programa() {
	fmt.Println("digite uma temperatura em graus Celsius")
	var temperatura float64
	fmt.Scanln(&temperatura)

	

	if temperatura < 18 {
		fmt.Println("temperatura baixa")
	} else if temperatura >= 18 && temperatura < 25 {
		fmt.Println("temperatura agradavel")
	} else if temperatura > 25 {
		fmt.Println("temperatura alta")
	}

}

func separador() {
	fmt.Println("========================")
}

func main() {

	for {
		cabecalho()
		programa()
		separador()

		fmt.Println("deseja calcular outra temperatura?[s/n]")
		var opcao string
		fmt.Scanln(&opcao)

		if opcao == "n" || opcao == "N" {
			return
		}

	}
}
