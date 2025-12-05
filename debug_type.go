package main

import (
	"fmt"

	"github.com/phin1x/go-ipp"
)

func main() {
	var resp ipp.Response
	fmt.Printf("PrinterAttributes Type: %T\n", resp.PrinterAttributes)
}