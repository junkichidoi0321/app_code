package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使い方: ./app greet Jun")
		return
	}

	command := os.Args[1]

	if command == "greet" {
		if len(os.Args) < 3 {
			fmt.Println("名前を指定してください")
			return
		}

		name := os.Args[2]
		Greet(name)
		return
	}

	fmt.Println("不明なコマンドです:", command)
}
