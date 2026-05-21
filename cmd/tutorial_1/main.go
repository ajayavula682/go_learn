package main

import (
	"fmt"
	"unicode/utf8"
	//"printMe"
)

func main() {
	fmt.Println("Hello, World!")

	var intNum int = 32767
	intNum = intNum + 1
	fmt.Println("intNum:", intNum)

	var floatNum float64 = 12345678.9
	fmt.Printf("floatNum: %f\n", floatNum)

	var floatNum32 float32 = 10.1
	var intNum32 int32 = 2
	var result float32 = floatNum32 / float32(intNum32)
	fmt.Printf("result: %f\n", result)

	var intNum1 int = 3
	var intNum2 int = 5
	fmt.Println(intNum1 / intNum2)
	fmt.Println(intNum1 % intNum2)

	var myString string = "Hello" + " " + "Go"
	fmt.Println(myString)

	fmt.Printf("%d\n", utf8.RuneCountInString("Y"))

	var myrune rune = 'A'
	fmt.Println(myrune)

	var myBool bool = true
	fmt.Println(myBool)

	//creation and assgin var

	myVAr := "GoLang"
	fmt.Println(myVAr)

	var1, var2 := 10, 20
	fmt.Println(var1, var2)

	va2 := 30
	fmt.Println(va2)

	const myConst string = "Constant Value"
	fmt.Println(myConst)
	// myConst:= "New Value" we cannot do this as for the constant defined value cannot be changed

	const pi float32 = 3.1415
	var p float32 = 3.415
	fmt.Println(pi * p)

	//printMe()

}
