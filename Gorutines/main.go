package main

import "fmt"

// 1. Encuentra el número más grande
func encontrarMaximo(numeros []int, ch chan int) {
	max := numeros[0]
	for _, n := range numeros {
		if n > max {
			max = n
		}
	}
	ch <- max // Enviamos el resultado al canal
}

// 2. Calcula el producto de todos los elementos
func calcularProducto(numeros []int, ch chan int) {
	producto := 1
	for _, n := range numeros {
		producto *= n
	}
	ch <- producto
}

// 3. Cuenta cuántos números pares hay
func contarPares(numeros []int, ch chan int) {
	pares := 0
	for _, n := range numeros {
		if n%2 == 0 {
			pares++
		}
	}
	ch <- pares
}

func main() {
	// Lista de números de entrada
	numeros := []int{3, 8, 2, 5, 4}

	// Creamos un canal para cada operación
	chMax := make(chan int)
	chProd := make(chan int)
	chPares := make(chan int)

	// Lanzamos las 3 goroutines en paralelo
	go encontrarMaximo(numeros, chMax)
	go calcularProducto(numeros, chProd)
	go contarPares(numeros, chPares)

	// Recibimos los resultados desde los canales
	// (Esto también hace que main espere a que las 3 terminen)
	maximo := <-chMax
	producto := <-chProd
	pares := <-chPares

	// Mostramos los resultados
	fmt.Println("Lista:", numeros)
	fmt.Println("Máximo:", maximo)
	fmt.Println("Producto:", producto)
	fmt.Println("Cantidad de pares:", pares)
}