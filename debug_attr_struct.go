package main

import (
	"fmt"
	"reflect"

	"github.com/phin1x/go-ipp"
)

func main() {
	var a ipp.Attribute
	t := reflect.TypeOf(a)
	fmt.Printf("ipp.Attribute struct fields:\n")
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("- %s: %v\n", field.Name, field.Type)
	}
}
