// Assertive| Negative
package utils

import (
	"errors"
	"fmt"
	"math"
)

// assertive, negative es ir a los corner case que no es nada mas que los casos contrarios

func VerificarEdad(edad int){
	if edad<35 {
		fmt.Printf("Eres menor de edad: %d \n", edad)
		return
	}
	fmt.Printf("Eres mayor de edad: %d \n", edad)
}

func Suma(x, y int) int  {
	return x+y
}

func Div(x, y float64)(float64, float64, error){
	if y == 0{
		return 0, 0, errors.New("no se puede dividir por cero")
	}
	cociente := x/y
	resto:= math.Mod(x,y)
	return cociente, resto, nil
}