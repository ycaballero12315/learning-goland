package main

// importacion de modulos
import (
	"fmt"
	"learn_goland/utils"
)

func main() {
	// Muy buena tecnica para trabajos con 
	// I/O cuando queremos que se ejecute al final para que nada se quede abierto
    defer fmt.Println("End")

	// solo existe bucle for en goland, te muestro una simulacion de while
	n:=0
	for n<10{
		fmt.Printf("Sucecion de numeros: %d\n", n)
		n++
	}
    m:=0
	for {
		m++
		if m==5{
			continue
		}
		fmt.Printf("Los numeros son: %d\n ", m)
		if m>=8{
			break
		}
		
	}

	// Alternativa de switch
		
	valor := 3
	switch valor {
	case 2:
		fmt.Printf("Valor es 2 \n")
	case 3:
		fmt.Printf("Valor es 3 \n")
	}

	// // declaracion de variables
	// total := 0
	// count := 1

	// for count <= 10 {
	// 	total += count
	// 	count += 1
	// }
	// // otra forma de declarar variables
	// var int_num int = 23
	// var float_num float64 = 3.4
	// fmt.Printf("%d\n", int_num+int(float_num))

	// // Mas declaraciones de variables
	// text1 := "Mi first test"
	// text2 := "Second test"
	// enMayuscula := strings.ToUpper(text1)

	// numArrays := []int{3, 5, 6, 7}
	// // agregar elementos en un array
	// numArrays = append(numArrays, 8)
	// // recorrer el arreglo
	// for _, num := range numArrays {
	// 	fmt.Printf("Los elementos del array son: %d\n", num)
	// }
	// //inprimir el elemento por el indice
	// for i := range numArrays {
	// 	fmt.Printf("Los elementos son %d: %d\n", i, numArrays[i])
	// }

	// //imprimir lista invertida
	// for i := len(numArrays) - 1; i >= 0; i-- {
	// 	fmt.Printf("Numeros de la lista multiplicados por 2: %d\n", numArrays[i]*2)
	// }
	// // Array mas eficiente porque preasigna capacidad
	// array_num := make([]int, 0, 1000)
	// for i := 0; i < 1000; i++ {
	// 	if i%2 == 0 {
	// 		array_num = append(array_num, i)
	// 	}
	// }
	// array_num = append(array_num, 99999)
	// fmt.Println(array_num)

	// fmt.Printf("Es par: %v \n", array_num)
	// // Creacion de diccionarios aca es Map
	// mapas := map[string]int{
	// 	"valor1": 1,
	// 	"valor2": 2,
	// }

	// type Persona struct {
	// 	Name string
	// 	age  int
	// }
	// fmt.Printf("El mapa es %v \n", mapas)
	// persona1 := Persona{Name: "Yoe", age: 41}
	// fmt.Printf("La persona es: %+v\n", persona1)
	// // print por consola, similar a C
	// fmt.Println(enMayuscula)
	// fmt.Println(text1 + " " + text2)
	// fmt.Println("Resultado here.")
	// fmt.Printf("El total es: %d\n", total)
    age := 41
	utils.VerificarEdad(age)
	fmt.Printf("La suma de los elem es: %d\n", utils.Suma(45,67))

	cociente, resto, err := utils.Div(45, 0)

	if err != nil{
		fmt.Printf("Error: %s\n", err)
	}else{
		fmt.Printf("Cociente: %.2f Resto: %.2f \n", cociente, resto)
	}
	
}
