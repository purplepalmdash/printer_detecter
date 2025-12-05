package main

import (
	"fmt"
	"reflect"

	"github.com/phin1x/go-ipp"
)

func main() {
	// 只是为了获取类型信息，不需要真正连接打印机
	var attr ipp.Attributes
	fmt.Printf("ipp.Attributes Type: %T\n", attr)
	fmt.Printf("ipp.Attributes Kind: %v\n", reflect.TypeOf(attr).Kind())

    // 如果是 map，打印 key 和 value 的类型
    if reflect.TypeOf(attr).Kind() == reflect.Map {
        fmt.Printf("Key Type: %v\n", reflect.TypeOf(attr).Key())
        fmt.Printf("Value Type: %v\n", reflect.TypeOf(attr).Elem())
    }
}

