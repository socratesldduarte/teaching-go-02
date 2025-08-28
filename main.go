package main

import "fmt"

func main() {
	/*
			Esse exemplo será executado (solicitando o número de valores, depois cada valor individualmente e, finalmente,
			  calculando e exibindo a média.
			Observe que se o número de valores for informado como ZERO, o programa vai indicar que não é possível calcular
		      a média, Se não houvesse esse teste, o programa causará um erro de cálculo (ao tentar dividir sum / n (divisão por 0).
			Experimente comentar o trecho que contém o if, para entender o que acontece.
	*/
	// MENSAGEM INICIAL
	fmt.Println("*** MÉDIA ENTRE NÚMEROS INTEIROS ***")

	// LENDO A QUANTIDADE DE NUMEROS
	fmt.Println("Indique quantos números você vai informar")
	var n int
	fmt.Scan(&n)

	if n == 0 {
		fmt.Println("Não é possível calcular a média para ZERO números")
		return
	}

	sum := 0
	// ESTRUTURA PARA LER OS "N" NÚMEROS INTEIROS E ACUMULAR A SOMA DO NÚMEROS JÁ LIDOS
	for i := 1; i <= n; i++ {
		fmt.Printf("Informe o %dº número\n", i)
		var num int
		fmt.Scan(&num)

		// Essa linha abaix eauivale a sum = sum + num
		sum += num
	}

	// CALCULO DA MEDIA
	media := float64(sum) / float64(n)

	// EXIBIÇÃO DOS RESULTADOS
	fmt.Printf("A média dos %d números é %.2f\n", n, media)
}
