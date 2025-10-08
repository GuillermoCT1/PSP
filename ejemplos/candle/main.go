package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	//ejemplo usando variables y no punteros
	var userName, birthDate string
	flag.StringVar(&userName, "name", "User", "Your name")
	flag.StringVar(&birthDate, "birth", "0", "Your birth year in seconds")

	flag.Parse()

	birthTime, _ := time.Parse("02/01/2006", birthDate)
	fmt.Println("You were born on", birthTime)
	fmt.Println("Hello", userName, "!")
}

//if len(os.Args) !=5 {
//	fmt.Println("Uso: go run main.go -edad <edad en segundos>")
//	} else {
//	//name := os.Args[2]
//  birthStr := os.Args[4]
// birthDate, _ := strconv.Atoi(birthStr)
// binario := strconv.FormatInt(int64(birthDate), 2)
// fmt.Println(binario)
//	}
//}
