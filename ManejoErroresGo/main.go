package main

import (
	"fmt"
	"log"
	"os"
)

/*func divide(dividendo, divisor int) (int, error) {
	if divisor == 0 {
		return 0, fmt.Errorf("No se puede dividir por cero.")
		//return 0, errors.New("No se puede dividir por cero.")
	}
	return dividendo / divisor, nil
}
*/

func divide(dividendo, divisor int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()
	validateZero(divisor)
	fmt.Println(dividendo / divisor)
}

func validateZero(divisor int) {
	if divisor == 0 {
		panic("No puedes dividir por cero.")
	}
}

func main() {
	log.SetPrefix("main():")
	file, err := os.OpenFile("info.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	log.SetOutput(file)
	log.Print("¡Oye, soy un log!")

	/*log.SetPrefix("main():")
	log.Print("¡Oye, soy un log!")
	log.Fatal("¡Oye, soy un registro de errores!")



	//log.Panic("¡Oye, soy un registro de errores!")
	//log.Print("¿Puedes verme?")
	//log.Fatal("¡Oye, soy un registro de errores!")
	//log.Print("Este es un mensaje de registro.")
	//log.Println("Este es otro mensaje de registro.")

	/*divide(100, 10)
	divide(200, 25)
	divide(34, 0)
	divide(100, 4)

	file, err := os.Create("hola.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	_, err = file.Write([]byte("Hola, Alex Roel"))
	if err != nil {
		fmt.Println(err)
		//file.Close()
		return
	}
	//file.Close()

	defer fmt.Println(3)
	defer fmt.Println(1)
	defer fmt.Println(2)

	resultado, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Resultado: ", resultado)

	str := "123f"
	num, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Número: ", num)
	*/
}
