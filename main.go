package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	expr := flag.String("expr", "-1+2", "expression to evaluate")
	help := flag.Bool("help", false, "show help")
	flag.Parse()

	if help != nil && *help {
		fmt.Printf("Usage of %v:\n", os.Args[0])
		flag.PrintDefaults()

		os.Exit(0)
	}

	if expr == nil || *expr == "" {
		fmt.Println("No expression provided")
		fmt.Printf("Usage of %v:\n", os.Args[0])
		flag.PrintDefaults()

		os.Exit(1)
	}

	result, err := evaluate(*expr)
	if err != nil {
		fmt.Println(err)

		os.Exit(1)
	}

	fmt.Printf("%v = %v\n", *expr, result)
}
