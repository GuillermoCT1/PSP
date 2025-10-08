package main

import ("os/exec"
	"fmt"
)

func  main(){
	lsCmd := exec.Command("ls", "-l")
	fmt.Println("lsCmd:", lsCmd)
	fmt.Println("lsCmd.Path: ",lsCmd.Path)

	output, err :=lsCmd.Output()
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Fin del proceso main.")
}

